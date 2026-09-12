package handler

import (
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"net/http"
	"net/url"
	"path"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/kingwrcy/moments/db"
	"github.com/kingwrcy/moments/pkg/util"
	fs_util "github.com/kingwrcy/moments/util"
	"github.com/kingwrcy/moments/vo"
	"github.com/labstack/echo/v4"
	"github.com/samber/do/v2"
	"golang.org/x/net/html"
	"gorm.io/gorm"
)

type MemoHandler struct {
	base BaseHandler
}

func NewMemoHandler(injector do.Injector) *MemoHandler {
	return &MemoHandler{
		base: do.MustInvoke[BaseHandler](injector),
	}
}

type memoListResp struct {
	List    []db.Memo `json:"list,omitempty"`    //memo列表
	HasNext bool      `json:"hasNext,omitempty"` //是否有下一页
	Total   int64     `json:"total,omitempty"`   //总数
}

/*
这里通过 memo.Imgs 生成 ImgConfigs，ImgConfig 包含图片的原始 Url 和 ThumbUrl
正常情况下这里应该是在上传图片的时候来保存 ImgConfig，而不是在获取 memo 时计算
但是由于历史实现的 memo 模型结构不支持保存额外的图片信息，所以这里先临时实现一个版本，有精力再重构
*/
func (m MemoHandler) handleImgConfigs(sysConfigVO *vo.FullSysConfigVO, memo *db.Memo) {
	var imgConfigs []*vo.ImgConfig

	imgs := strings.Split(memo.Imgs, ",")
	for _, img := range imgs {
		if img == "" {
			continue
		}

		imgConfig := &vo.ImgConfig{
			Url:      &img,
			ThumbUrl: &img,
		}

		if strings.HasPrefix(img, "/upload/") {
			thumb_filename := img + "_thumb"
			thumb_filepath := path.Join(m.base.cfg.UploadDir, path.Base(thumb_filename))
			if fs_util.Exists(thumb_filepath) {
				imgConfig.ThumbUrl = &thumb_filename
			}
		} else if sysConfigVO.S3.ThumbnailSuffix != "" && strings.HasPrefix(img, sysConfigVO.S3.Domain) {
			thumbnailSuffix := sysConfigVO.S3.ThumbnailSuffix
			if !strings.HasPrefix(thumbnailSuffix, "?") {
				thumbnailSuffix = "?" + thumbnailSuffix
			}

			newThumbUrl := img + thumbnailSuffix
			imgConfig.ThumbUrl = &newThumbUrl
		}

		imgConfigs = append(imgConfigs, imgConfig)
	}

	memo.ImgConfigs = &imgConfigs
}

// ListMemos godoc
//
//	@Tags		Memo
//	@Summary	查询memos列表
//	@Accept		json
//	@Produce	json
//	@Param		object	body		vo.ListMemoReq	true	"查询memos列表"
//	@Success	200		{object}	memoListResp
//	@Router		/api/memo/list [post]
func (m MemoHandler) ListMemos(c echo.Context) error {
	var (
		req   vo.ListMemoReq
		list  []db.Memo
		total int64
	)

	ctx := c.(CustomContext)
	currentUser := ctx.CurrentUser()
	err := c.Bind(&req)
	if err != nil {
		return FailResp(c, ParamError)
	}

	if req.Page <= 0 {
		req.Page = 1
	}
	if req.Size <= 0 {
		req.Size = 10
	}

	sysConfigVO := loadSysConfigVO(m.base.db)
	offset := (req.Page - 1) * req.Size

	tx := m.base.db.Model(&db.Memo{}).Preload("User", func(x *gorm.DB) *gorm.DB {
		return x.Select("username", "nickname", "slogan", "id", "avatarUrl", "coverUrl")
	})

	if req.Start != nil {
		tx = tx.Where("createdAt >= ?", req.Start)
	}
	if req.End != nil {
		tx = tx.Where("createdAt <= ?", req.End)
	}
	if req.ContentContains != "" {
		tx = tx.Where("content like ?", "%"+req.ContentContains+"%")
	}
	if req.ShowType != nil && *req.ShowType >= 0 {
		tx = tx.Where("showType=?", req.ShowType)
	}
	if req.OnThisDay != nil && *req.OnThisDay {
		tx = tx.Where("strftime('%m-%d', createdAt) = ?", time.Now().Format("01-02"))
	}
	if currentUser == nil {
		tx = tx.Where("showType = 1")
		tx = tx.Where("createdAt <= ?", time.Now())
	} else {
		tx = tx.Where("userId = ? or (userId <> ? and showType = 1)", currentUser.Id, currentUser.Id)
		tx = tx.Where("userId = ? or createdAt <= ?", currentUser.Id, time.Now())
	}
	if req.Tag != "" {
		if strings.Contains(req.Tag, ",") {
			tags := strings.Split(req.Tag, ",")
			for _, tag := range tags {
				tx = tx.Where("tags like ?", fmt.Sprintf("%%%s,%%", tag))
			}
		} else {
			tx = tx.Where("tags like ?", fmt.Sprintf("%%%s,%%", req.Tag))
		}
	}
	if req.Username != "" {
		var target db.User
		if err := m.base.db.Where("username = ?", req.Username).First(&target).Error; errors.Is(err, gorm.ErrRecordNotFound) {
			return FailRespWithMsg(c, Fail, "不存在的用户")
		}
		tx = tx.Where("userId = ?", target.Id)
	}
	if req.UserId != nil {
		tx = tx.Where("userId = ?", req.UserId)
	}
	tx.Session(&gorm.Session{}).Order("pinned desc, createdAt desc").Limit(req.Size).Offset(offset).Find(&list)
	tx.Session(&gorm.Session{}).Count(&total)

	for i, memo := range list {
		var comments []db.Comment
		m.base.db.Where("memoId = ?", memo.Id).Order(fmt.Sprintf("createdAt %s", sysConfigVO.CommentOrder)).Limit(5).Find(&comments)
		for j := range comments {
		if comments[j].AvatarUrl == "" && comments[j].Email != "" {
			comments[j].AvatarUrl = util.CacheGravatar(comments[j].Email, 64, sysConfigVO.AvatarSource, m.base.cfg.UploadDir)
			if comments[j].AvatarUrl == "" {
				comments[j].AvatarUrl = util.GetGravatarURL(comments[j].Email, 64, sysConfigVO.AvatarSource)
			}
		}
		}
		// 非管理员请求脱敏评论者邮箱（头像已填充完成）
		if currentUser == nil || currentUser.Id != 1 {
			for j := range comments {
				comments[j].Email = ""
			}
		}
		list[i].Comments = comments
	}

	for i := range list {
		m.handleImgConfigs(&sysConfigVO, &list[i])
	}

	return SuccessResp(c, memoListResp{
		List:    list,
		Total:   total,
		HasNext: int64(req.Page*req.Size) < total,
	})
}

// RemoveMemo godoc
//
//	@Tags		Memo
//	@Summary	删除memos
//	@Accept		json
//	@Produce	json
//	@Param		id			query	int		true	"memoID"
//	@Param		x-api-token	header	string	true	"登录TOKEN"
//	@Success	200
//	@Router		/api/memo/remove [post]
func (m MemoHandler) RemoveMemo(c echo.Context) error {
	ctx := c.(CustomContext)
	currentUser := ctx.CurrentUser()
	id, err := strconv.Atoi(c.QueryParam("id"))
	if err != nil {
		return FailResp(c, ParamError)
	}
	var (
		memo db.Memo
	)
	if err = m.base.db.First(&memo, id).Error; errors.Is(err, gorm.ErrRecordNotFound) {
		m.base.LogAction(c, currentUser, "DELETE_MEMO", "MEMO", "删除备忘录失败: 不存在", "failed")
		return FailResp(c, ParamError)
	}

	if currentUser.Id != memo.UserId && currentUser.Id != 1 {
		m.base.LogAction(c, currentUser, "DELETE_MEMO", "MEMO", "删除备忘录失败: 无权限", "failed")
		return FailRespWithMsg(c, Fail, "没有权限")
	}
	if m.base.db.Delete(&memo).RowsAffected != 1 {
		m.base.LogAction(c, currentUser, "DELETE_MEMO", "MEMO", "删除备忘录失败", "failed")
		return FailRespWithMsg(c, Fail, "删除失败")
	}

	m.base.LogAction(c, currentUser, "DELETE_MEMO", "MEMO", "删除备忘录成功: ID="+strconv.Itoa(id), "success")
	return SuccessResp(c, h{})
}

// FindAndReplaceTags 处理 markdown 文本
func FindAndReplaceTags(content string) (string, []string) {
	// 定义正则表达式来匹配标签
	tagRegex := regexp.MustCompile(`#[^\s#,]+`)
	headingRegex := regexp.MustCompile(`^#{1,6}\s+.+`)

	// 使用正则表达式找到所有标签
	tags := tagRegex.FindAllString(content, -1)

	// 去掉重复的标签，并移除 # 号
	tagMap := make(map[string]bool)
	var uniqueTags []string
	for _, tag := range tags {
		trimmedTag := strings.Trim(tag, "#")
		if trimmedTag != "" && !tagMap[trimmedTag] {
			tagMap[trimmedTag] = true
			uniqueTags = append(uniqueTags, trimmedTag)
		}
	}

	// 替换标签为空，并清理多余的逗号和空格，但不影响标题
	replacedContent := strings.Split(content, "\n")
	for i, line := range replacedContent {
		if !headingRegex.MatchString(line) {
			// 替换标签为空
			line = tagRegex.ReplaceAllString(line, "")
			// 清理多余的逗号和空格
			line = strings.TrimSpace(line)
			line = strings.ReplaceAll(line, ",", "")
			replacedContent[i] = line
		}
	}

	return strings.Join(replacedContent, "\n"), uniqueTags
}

// SaveMemo godoc
//
//	@Tags		Memo
//	@Summary	保存memos
//	@Accept		json
//	@Produce	json
//	@Param		x-api-token	header	string			true	"登录TOKEN"
//	@Param		object		body	vo.SaveMemoReq	true	"保存memos"
//	@Success	200
//	@Router		/api/memo/save [post]
func (m MemoHandler) SaveMemo(c echo.Context) error {
	var (
		req     vo.SaveMemoReq
		extJson string
	)
	err := c.Bind(&req)
	if err != nil {
		m.base.log.Error().Msgf("保存memo时参数校验失败,原因:%s", err)
		return FailResp(c, ParamError)
	}

	var memo db.Memo
	var now = time.Now()
	ctx := c.(CustomContext)
	currentUser := ctx.CurrentUser()

	action := "CREATE_MEMO"
	description := "创建备忘录成功"

	if req.ID > 0 {
		action = "UPDATE_MEMO"
		description = "更新备忘录成功: ID=" + strconv.Itoa(req.ID)
		if err = m.base.db.First(&memo, req.ID).Error; errors.Is(err, gorm.ErrRecordNotFound) {
			m.base.LogAction(c, currentUser, action, "MEMO", "更新备忘录失败: 不存在", "failed")
			return FailResp(c, ParamError)
		}
		if memo.UserId != currentUser.Id && currentUser.Id != 1 {
			m.base.LogAction(c, currentUser, action, "MEMO", "更新备忘录失败: 无权限", "failed")
			return FailResp(c, ParamError)
		}
		memo.UpdatedAt = &now
	} else {
		memo.CreatedAt = &now
		memo.UserId = currentUser.Id
		memo.CommentCount = 0
	}

	//content, tags := FindAndReplaceTags(req.Content)
	//m.base.log.Info().Msgf("tags is %+v,content is %s", tags, content)
	if len(req.Tags) == 0 {
		memo.Tags = nil
	} else {
		memoTags := strings.Join(req.Tags, ",")
		if memoTags != "" {
			memoTags = fmt.Sprintf("%s,", memoTags)
			memo.Tags = &memoTags
		}
	}
	memo.Title = strings.TrimSpace(req.Title)
	memo.Content = strings.TrimSpace(req.Content)

	bytes, _ := json.Marshal(req.Ext)
	extJson = string(bytes)

	memo.Imgs = strings.Join(req.Imgs, ",")
	memo.Location = req.Location
	memo.ExternalUrl = req.ExternalUrl
	memo.ExternalTitle = req.ExternalTitle
	memo.ExternalFavicon = req.ExternalFavicon
	// 置顶仅管理员可设置（或走 /memo/setPinned）；普通用户更新时保留数据库原值，创建时强制为 false
	if currentUser.Id == 1 {
		memo.Pinned = req.Pinned
	} else if req.ID == 0 {
		f := false
		memo.Pinned = &f
	}
	memo.Ext = extJson
	memo.ShowType = req.ShowType

	// 处理自定义时间
	if req.CreatedAt != nil {
		*memo.CreatedAt = req.CreatedAt.Local()
	}

	m.base.db.Save(&memo)
	m.base.LogAction(c, currentUser, action, "MEMO", description, "success")

	return SuccessResp(c, h{})
}

// GetMemo godoc
//
//	@Tags		Memo
//	@Summary	获取单个memo详情
//	@Accept		json
//	@Produce	json
//	@Param		id	query		int	true	"memoID"
//	@Success	200	{object}	db.Memo
//	@Router		/api/memo/get [post]
func (m MemoHandler) GetMemo(c echo.Context) error {
	var (
		memo db.Memo
	)

	ctx := c.(CustomContext)
	currentUser := ctx.CurrentUser()

	sysConfigVO := loadSysConfigVO(m.base.db)

	id, err := strconv.Atoi(c.QueryParam("id"))
	if err != nil {
		return FailResp(c, ParamError)
	}

	latest := c.QueryParam("latest")

	if err = m.base.db.Preload("User", func(x *gorm.DB) *gorm.DB {
		return x.Select("username", "nickname", "slogan", "id", "avatarUrl", "coverUrl")
	}).First(&memo, id).Error; errors.Is(err, gorm.ErrRecordNotFound) {
		return FailResp(c, ParamError)
	}

	if *memo.ShowType != 1 && (currentUser == nil || currentUser.Id != memo.UserId) {
		return FailRespWithMsg(c, Fail, "暂无权限查看")
	}

	var comments []db.Comment
	tx := m.base.db.Where("memoId = ?", memo.Id).Order("createdAt DESC")
	if latest != "" {
		tx.Limit(5)
	}
	tx.Find(&comments)

	// 填充评论作者头像
	fillCommentAvatars(comments, m.base.db, &sysConfigVO, m.base.cfg.UploadDir)

		// 非管理员请求脱敏评论者邮箱（头像已填充完成）
		if currentUser == nil || currentUser.Id != 1 {
			for i := range comments {
				comments[i].Email = ""
			}
		}

		memo.Comments = comments

	m.handleImgConfigs(&sysConfigVO, &memo)

	return SuccessResp(c, memo)
}

// SetPinned godoc
//
//	@Tags		Memo
//	@Summary	置顶单个memo
//	@Accept		json
//	@Produce	json
//	@Param		id			query	int		true	"memoID"
//	@Param		x-api-token	header	string	true	"登录TOKEN"
//	@Success	200
//	@Router		/api/memo/setPinned [post]
func (m MemoHandler) SetPinned(c echo.Context) error {
	ctx := c.(CustomContext)
	currentUser := ctx.CurrentUser()
	id, err := strconv.Atoi(c.QueryParam("id"))
	if err != nil {
		return FailResp(c, ParamError)
	}
	var (
		memo db.Memo
	)
	if err = m.base.db.First(&memo, id).Error; errors.Is(err, gorm.ErrRecordNotFound) {
		return FailResp(c, ParamError)
	}

	if currentUser.Id != 1 {
		return FailRespWithMsg(c, Fail, "没有权限")
	}

	m.base.db.Table("Memo").Where("pinned = true").Update("pinned", false)
	pinned := *memo.Pinned
	if err = m.base.db.Table("Memo").Where("id=?", id).Update("pinned", !pinned).Error; err != nil {
		return FailRespWithMsg(c, Fail, err.Error())
	}
	return SuccessResp(c, h{})
}

type externalWebsite struct {
	Favicon string `json:"favicon,omitempty"` //favicon
	Title   string `json:"title,omitempty"`   //标题
}

// ViewMemo godoc
//
//	@Tags		Memo
//	@Summary	增加memo访问量
//	@Accept		json
//	@Produce	json
//	@Param		id	query		int	true	"memoID"
//	@Success	200
//	@Router		/api/memo/view [post]
func (m MemoHandler) ViewMemo(c echo.Context) error {
	id, err := strconv.Atoi(c.QueryParam("id"))
	if err != nil {
		return FailResp(c, ParamError)
	}

	var memo db.Memo
	if err = m.base.db.First(&memo, id).Error; errors.Is(err, gorm.ErrRecordNotFound) {
		return FailResp(c, ParamError)
	}

	// 增加访问量
	if err = m.base.db.Model(&memo).Update("viewCount", gorm.Expr("viewCount + ?", 1)).Error; err != nil {
		m.base.log.Error().Msgf("增加访问量失败: %s", err)
	}

	// 增加每日访问统计
	today := time.Now().Format("2006-01-02")
	var stat db.Stat
	err = m.base.db.Where("date = ?", today).First(&stat).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		stat = db.Stat{Date: today, ViewCount: 1}
		if err = m.base.db.Create(&stat).Error; err != nil {
			m.base.log.Error().Msgf("创建每日访问统计失败: %s", err)
		}
	} else if err == nil {
		if err = m.base.db.Model(&stat).Update("viewCount", gorm.Expr("viewCount + ?", 1)).Error; err != nil {
			m.base.log.Error().Msgf("更新每日访问统计失败: %s", err)
		}
	}

	return SuccessResp(c, h{})
}

// GetFaviconAndTitle godoc
//
//	@Tags		Memo
//	@Summary	获取外部链接的相关信息
//	@Accept		json
//	@Produce	json
//	@Param		url			query		string	true	"memoID"
//	@Param		x-api-token	header		string	true	"登录TOKEN"
//	@Success	200			{object}	externalWebsite
//	@Router		/api/memo/getFaviconAndTitle [post]
func (m MemoHandler) GetFaviconAndTitle(c echo.Context) error {
	websiteURL := c.QueryParam("url")
	favicon, title, err := getFaviconAndTitle(websiteURL)
	if err != nil {
		return FailResp(c, ParamError)
	}
	return SuccessResp(c, externalWebsite{
		Favicon: favicon,
		Title:   title,
	})
}

type totalViewsResp struct {
	TotalViews int64 `json:"totalViews"`
}

// GetTotalViews godoc
//
//	@Tags		Memo
//	@Summary	获取站点总访问量
//	@Description	获取 Stat 表中记录的所有访问量总和
//	@Accept		json
//	@Produce	json
//	@Success	200	{object}	totalViewsResp
//	@Router		/api/memo/totalViews [get]
func (m MemoHandler) GetTotalViews(c echo.Context) error {
	var totalViews int64
	if err := m.base.db.Model(&db.Stat{}).Select("COALESCE(SUM(viewCount), 0)").Scan(&totalViews).Error; err != nil {
		return FailRespWithMsg(c, Fail, "获取访问量失败")
	}
	return SuccessResp(c, totalViewsResp{
		TotalViews: totalViews,
	})
}

type viewsTrendResp struct {
	Labels []string `json:"labels"`
	Data   []int64  `json:"data"`
}

// GetViewsTrend godoc
//
//	@Tags		Memo
//	@Summary	获取访问量趋势
//	@Description	获取最近7天的访问量趋势（基于访问日期统计）
//	@Accept		json
//	@Produce	json
//	@Success	200	{object}	viewsTrendResp
//	@Router		/api/memo/viewsTrend [get]
func (m MemoHandler) GetViewsTrend(c echo.Context) error {
	var stats []db.Stat
	now := time.Now()
	sevenDaysAgo := now.AddDate(0, 0, -6)
	sevenDaysStr := sevenDaysAgo.Format("2006-01-02")

	m.base.log.Info().Msgf("查询访问趋势: now=%s, sevenDaysAgo=%s, queryDate>=%s", now.Format("2006-01-02"), sevenDaysAgo.Format("2006-01-02"), sevenDaysStr)

	if err := m.base.db.Model(&db.Stat{}).
		Where("date >= ?", sevenDaysStr).
		Order("date ASC").
		Find(&stats).Error; err != nil {
		m.base.log.Error().Msgf("查询访问趋势失败: %s", err)
		return FailRespWithMsg(c, Fail, "获取访问趋势失败")
	}

	m.base.log.Info().Msgf("查询到的记录数: %d", len(stats))
	for _, s := range stats {
		m.base.log.Info().Msgf("  - date=%s, viewCount=%d", s.Date, s.ViewCount)
	}

	dateMap := make(map[string]int64)
	for _, s := range stats {
		dateMap[s.Date] = s.ViewCount
	}

	labels := make([]string, 7)
	data := make([]int64, 7)
	for i := 0; i < 7; i++ {
		date := sevenDaysAgo.AddDate(0, 0, i)
		dateStr := date.Format("2006-01-02")
		labels[i] = date.Format("01-02")
		if v, ok := dateMap[dateStr]; ok {
			data[i] = v
		} else {
			data[i] = 0
		}
	}

	return SuccessResp(c, viewsTrendResp{
		Labels: labels,
		Data:   data,
	})
}

// extLinkHTTPClient 抓取外部链接（favicon/标题）专用客户端：限时 + 重定向逐跳校验公网地址，防 SSRF
var extLinkHTTPClient = &http.Client{
	Timeout: 5 * time.Second,
	CheckRedirect: func(req *http.Request, via []*http.Request) error {
		if len(via) >= 3 {
			return errors.New("重定向次数过多")
		}
		return validatePublicURL(req.URL)
	},
}

// validatePublicURL 校验目标地址为公网 http(s)，拒绝内网/回环/链路本地地址
func validatePublicURL(u *url.URL) error {
	if u.Scheme != "http" && u.Scheme != "https" {
		return errors.New("仅支持 http/https 协议")
	}
	host := u.Hostname()
	if host == "" {
		return errors.New("无效的主机名")
	}
	if ip := net.ParseIP(host); ip != nil {
		return assertPublicIP(ip)
	}
	ips, err := net.LookupIP(host)
	if err != nil {
		return err
	}
	for _, ip := range ips {
		if err := assertPublicIP(ip); err != nil {
			return err
		}
	}
	return nil
}

func assertPublicIP(ip net.IP) error {
	if ip.IsLoopback() || ip.IsPrivate() || ip.IsLinkLocalUnicast() || ip.IsLinkLocalMulticast() || ip.IsUnspecified() {
		return errors.New("不允许访问内网地址")
	}
	return nil
}

// getFaviconAndTitle tries to get the favicon URL and title from the given website URL.
func getFaviconAndTitle(websiteURL string) (string, string, error) {
	// Parse the provided URL to extract the domain
	parsedURL, err := url.Parse(websiteURL)
	if err != nil {
		return "", "", err
	}

	// SSRF 防护：仅允许公网 http(s) 地址
	if err := validatePublicURL(parsedURL); err != nil {
		return "", "", err
	}

	// Construct the base URL
	baseURL := fmt.Sprintf("%s://%s", parsedURL.Scheme, parsedURL.Host)

	// Parse the HTML to find <link rel="icon"> or <link rel="shortcut icon"> and the <title>
	resp, err := extLinkHTTPClient.Get(websiteURL)
	if err != nil {
		return "", "", err
	}
	defer resp.Body.Close()

	doc, err := html.Parse(resp.Body)
	if err != nil {
		return "", "", err
	}

	var favicon, title string
	var parseHTML func(*html.Node)
	parseHTML = func(n *html.Node) {
		if n.Type == html.ElementNode {
			if n.Data == "link" {
				isIcon := false
				href := ""
				for _, attr := range n.Attr {
					if attr.Key == "rel" && (attr.Val == "icon" || attr.Val == "shortcut icon") {
						isIcon = true
					}
					if attr.Key == "href" {
						href = attr.Val
					}
				}
				if isIcon && href != "" {
					favicon = href
				}
			} else if n.Data == "title" && n.FirstChild != nil {
				title = n.FirstChild.Data
			}
		}
		for c := n.FirstChild; c != nil; c = c.NextSibling {
			parseHTML(c)
		}
	}
	parseHTML(doc)

	// If favicon is found, resolve it to an absolute URL
	if favicon != "" {
		faviconURL, err := url.Parse(favicon)
		if err != nil {
			return "", "", err
		}
		faviconURL = parsedURL.ResolveReference(faviconURL)
		favicon = faviconURL.String()
	} else {
		// Try to get the favicon from /favicon.ico
		faviconURL := baseURL + "/favicon.ico"
		resp, err := extLinkHTTPClient.Get(faviconURL)
		if err == nil && resp.StatusCode == http.StatusOK {
			favicon = faviconURL
			resp.Body.Close()
		} else if resp != nil {
			resp.Body.Close()
		}
	}

	return favicon, title, nil
}

// downloadImage downloads an image from the given URL and saves it to the local upload directory.
