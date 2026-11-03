package handler

import (
	_ "embed"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/kingwrcy/moments/db"
	"github.com/kingwrcy/moments/vo"
	"github.com/labstack/echo/v4"
	"github.com/samber/do/v2"
	"gorm.io/gorm"

	"github.com/gomarkdown/markdown"
	"github.com/gomarkdown/markdown/parser"
	"github.com/gorilla/feeds"
	"github.com/microcosm-cc/bluemonday"
)

//go:embed feed.xsl
var feedXSL []byte

type FeedHandler struct {
	base BaseHandler
}

func NewFeedHandler(injector do.Injector) *FeedHandler {
	return &FeedHandler{
		base: do.MustInvoke[BaseHandler](injector),
	}
}

// GetFeed 恒输出 RSS XML；浏览器访问时由 /feed.xsl 渲染成可视化订阅页，RSS 阅读器忽略样式表
func (r FeedHandler) GetFeed(c echo.Context) error {
	frontendHost := fmt.Sprintf("%s://%s", c.Scheme(), c.Request().Host)
	feed, err := r.generateFeed(frontendHost)
	if err != nil {
		return FailRespWithMsg(c, Fail, "Feed生成失败")
	}

	// 必须用 application/xml：Chrome 对 application/rss+xml 不套用 xml-stylesheet，页面无法渲染（litebbs 同为 application/xml）
	c.Response().Header().Set(echo.HeaderContentType, "application/xml; charset=utf-8")

	return c.String(http.StatusOK, injectRssStylesheet(feed))
}

// GetFeedXSL 下发 RSS 可视化样式表
func (r FeedHandler) GetFeedXSL(c echo.Context) error {
	return c.Blob(http.StatusOK, "text/xsl; charset=utf-8", feedXSL)
}

// injectRssStylesheet 在 XML 声明后插入 xsl 样式表处理指令（查看源码仍是原始 RSS XML）
func injectRssStylesheet(feed string) string {
	const pi = `<?xml-stylesheet type="text/xsl" href="/feed.xsl"?>`
	if idx := strings.Index(feed, "?>"); idx != -1 {
		return feed[:idx+2] + "\n" + pi + feed[idx+2:]
	}
	return pi + "\n" + feed
}

func (r FeedHandler) generateFeed(host string) (string, error) {
	var (
		memos []db.Memo
		user  db.User
	)

	// 获取系统设置
	sysConfigVO := loadSysConfigVO(r.base.db)

	// 获取管理员信息
	if err := r.base.db.First(&user, 1).Error; err != nil {
		r.base.db.First(&user, "Username = ?", "admin")
	}

	// 查询动态
	limit := sysConfigVO.FeedMaxItems
	if limit <= 0 {
		limit = 15
	}
	tx := r.base.db.Preload("User", func(x *gorm.DB) *gorm.DB {
		return x.Select("username", "nickname", "id", "email")
	}).Where("showType = 1")
	tx.Order("createdAt desc").Limit(limit).Find(&memos)

	for i := range memos {
		if *memos[i].Pinned {
			memos[i].Content = "**【置顶】**\n" + memos[i].Content
		}
	}

	generatedFeed := generateFeedItems(memos, &sysConfigVO, &user, host)

	return generatedFeed.ToRss()
}

func generateFeedItems(memos []db.Memo, sysConfigVO *vo.FullSysConfigVO, user *db.User, host string) *feeds.Feed {
	now := time.Now()
	feed := &feeds.Feed{
		Title:       sysConfigVO.Title,
		Link:        &feeds.Link{Href: fmt.Sprintf("%s/feed", host)},
		Description: user.Slogan,
		Author:      &feeds.Author{Name: user.Nickname, Email: user.Email},
		Created:     now,
		// 站点头像（管理员头像），可视化订阅页与支持 <image> 的阅读器使用
		Image: &feeds.Image{Url: user.AvatarUrl, Title: sysConfigVO.Title, Link: host},
	}

	feed.Items = []*feeds.Item{}
	// 定义标题截取的长度
	const maxTitleLength = 20
	for _, memo := range memos {
		memoLink := fmt.Sprintf("%s/memo/%d", host, memo.Id)
		title := ""
		// 优先使用动态的标题
		if memo.Title != "" {
			title = memo.Title
		} else if memo.Content != "" {
			// 按换行符分割内容，取第一行
			lines := strings.Split(memo.Content, "\n")
			if len(lines) > 0 {
				title = lines[0]
				runeTitle := []rune(title)
				if len(runeTitle) > maxTitleLength {
					title = string(runeTitle[:maxTitleLength]) + "..."
				}
			}
		} else {
			// 若内容为空，使用默认标题格式
			title = fmt.Sprintf("Memo #%d", memo.Id)
		}

		if memo.Tags != nil && *memo.Tags != "" {
			// 获取并格式化标签
			tagStr := ""
			tags := strings.Split(strings.TrimSuffix(*memo.Tags, ","), ",")
			for _, tag := range tags {
				tagStr = tagStr + fmt.Sprintf("[%s]", tag)
			}

			// 将标签添加到标题前面
			title = tagStr + title
		}

		feed.Items = append(feed.Items, &feeds.Item{
			Id:          memoLink,
			Title:       title,
			Link:        &feeds.Link{Href: memoLink},
			Description: parseMarkdownToHtml(getContentWithExt(memo, host)),
			Author:      &feeds.Author{Name: memo.User.Nickname, Email: memo.User.Email},
			Created:     *memo.CreatedAt,
			Updated:     *memo.UpdatedAt,
		})
	}
	return feed
}

func parseMarkdownToHtml(md string) string {
	// 启用扩展
	extensions := parser.NoIntraEmphasis | // 忽略单词内部的强调标记
		parser.Tables | // 解析表格语法
		parser.FencedCode | // 解析围栏代码块
		parser.Strikethrough | // 支持删除线语法
		parser.HardLineBreak | // 将换行符（\n）转换为 <br> 标签
		parser.Footnotes | // 支持脚注语法
		parser.MathJax | // 支持 MathJax 数学公式语法
		parser.SuperSubscript | // 支持上标和下标语法
		parser.EmptyLinesBreakList // 允许两个空行中断列表
	p := parser.NewWithExtensions(extensions)

	// 将 Markdown 解析为 HTML
	html := markdown.ToHTML([]byte(md), p, nil)

	// 清理 HTML（防止 XSS 攻击）
	cleanHTML := bluemonday.UGCPolicy().SanitizeBytes(html)

	return string(cleanHTML)
}

func getContentWithExt(memo db.Memo, host string) string {
	content := memo.Content

	// 处理链接
	if memo.ExternalUrl != "" {
		content += fmt.Sprintf("\n\n[%s](%s)", memo.ExternalTitle, memo.ExternalUrl)
	}

	// 处理图片
	if memo.Imgs != "" {
		imgs := strings.Split(memo.Imgs, ",")
		for _, img := range imgs {
			if img == "" {
				continue
			}

			if strings.HasPrefix(img, "/upload/") {
				img = host + img
			}

			content += fmt.Sprintf("\n\n![%s](%s)", img, img)
		}
	}

	var ext vo.MemoExt
	err := json.Unmarshal([]byte(memo.Ext), &ext)
	if err != nil {
		ext = vo.MemoExt{
			Music: vo.Music{},
			Video: vo.Video{},
		}
	}

	// 处理音乐
	if ext.Music.Server != "" {
		var title, url string
		switch ext.Music.Server {
		// 网易云音乐
		case "netease":
			title = "网易云音乐"
			switch ext.Music.Type {
			case "search":
				ext.Music.ID = "/m/?s=" + ext.Music.ID
			default:
				ext.Music.ID = "?id=" + ext.Music.ID
			}
			url = fmt.Sprintf("https://music.163.com/#/%s%s",
				ext.Music.Type, ext.Music.ID)
		// QQ音乐
		case "tencent":
			title = "QQ音乐"
			switch ext.Music.Type {
			case "song":
				url = fmt.Sprintf("https://y.qq.com/n/ryqq/songDetail/%s", ext.Music.ID)
			case "playlist":
				url = fmt.Sprintf("https://y.qq.com/n/ryqq/playlist/%s", ext.Music.ID)
			case "album":
				url = fmt.Sprintf("https://y.qq.com/n/ryqq/albumDetail/%s", ext.Music.ID)
			case "search":
				url = fmt.Sprintf("https://y.qq.com/n/ryqq/search?w=%s&t=song", ext.Music.ID)
			case "artist":
				url = fmt.Sprintf("https://y.qq.com/n/ryqq/singer/%s", ext.Music.ID)
			default:
			}
		// 酷狗音乐
		case "kugou":
			title = "酷狗音乐"
			switch ext.Music.Type {
			case "song":
				url = fmt.Sprintf("https://www.kugou.com/mixsong/%s.html", ext.Music.ID)
			case "playlist":
				url = fmt.Sprintf("https://www.kugou.com/songlist/%s/", ext.Music.ID)
			case "album":
				url = fmt.Sprintf("https://www.kugou.com/album/info/%s/", ext.Music.ID)
			case "search":
				url = fmt.Sprintf("https://www.kugou.com/yy/html/search.html#searchType=song&searchKeyWord=%s", ext.Music.ID)
			case "artist":
				url = fmt.Sprintf("https://www.kugou.com/singer/info/%s/", ext.Music.ID)
			default:
			}
		// 虾米音乐 已停止服务
		case "xiami":
		// 百度音乐 不可用
		case "baidu":
		default:
		}

		if url != "" {
			content += fmt.Sprintf("\n\n[%s](%s)", title, url)
		}
	}

	// 处理视频
	if ext.Video.Type != "" {
		var title, url string
		switch ext.Video.Type {
		case "online":
			title = "在线视频"
		case "bilibili":
			title = "Bilibili视频"
		}
		url = ext.Video.Value
		if ext.Video.Type == "online" && strings.HasPrefix(url, "/upload") {
			url = host + url
		}
		content += fmt.Sprintf("\n\n[%s](%s)", title, url)
	}

	return content
}
