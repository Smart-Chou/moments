package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"regexp"
	"strings"
	"time"

	"github.com/go-gormigrate/gormigrate/v2"
	"github.com/kingwrcy/moments/db"
	"github.com/kingwrcy/moments/handler"
	"github.com/kingwrcy/moments/vo"
	"github.com/rs/zerolog"
	"gorm.io/gorm"
)

func getMigrations(log zerolog.Logger) []*gormigrate.Migration {
	return []*gormigrate.Migration{
		{
			ID: "20240101",
			Migrate: func(tx *gorm.DB) error {
				return migrateInitDefaults(tx, log)
			},
		},
		{
			ID: "20240102",
			Migrate: func(tx *gorm.DB) error {
				return migrateFixTimestamps(tx)
			},
		},
		{
			ID: "20240201",
			Migrate: func(tx *gorm.DB) error {
				return migrateIframeVideoUrl(tx, log)
			},
		},
		{
			ID: "20240301",
			Migrate: func(tx *gorm.DB) error {
				return migrateFriendLink(tx, log)
			},
		},
		{
			ID: "20240401",
			Migrate: func(tx *gorm.DB) error {
				return migrateRemoveOIDC(tx, log)
			},
		},
		{
			ID: "20250401",
			Migrate: func(tx *gorm.DB) error {
				return migrateRemoveAI(tx, log)
			},
		},
		{
			ID: "20250518",
			Migrate: func(tx *gorm.DB) error {
				return migrateInitStatFromMemo(tx, log)
			},
		},
		{
			ID: "20250707",
			Migrate: func(tx *gorm.DB) error {
				return migrateProjectsToOwnTable(tx, log)
			},
		},
		{
			ID: "20250715",
			Migrate: func(tx *gorm.DB) error {
				return migrateMessageFromEmail(tx, log)
			},
		},
	}
}

func migrateInitDefaults(tx *gorm.DB, log zerolog.Logger) error {
	var count int64
	tx.Table("SysConfig").Count(&count)
	if count > 0 {
		return nil
	}

	log.Info().Msg("初始化默认配置...")
	var (
		admin db.User
		item  vo.FullSysConfigVO
	)
	if err := tx.First(&admin).Error; errors.Is(err, gorm.ErrRecordNotFound) {
		admin.Username = "admin"
		admin.Password = "$2a$12$Ruw0XIDW3IuHmD3WXsRTnOUt/0sfqgKWP3wbsqx5sGcCuebWa6X.i"
		admin.Title = "极简朋友圈"
		admin.Slogan = "修道者，逆天而行，注定要一生孤独。"
		admin.Nickname = "admin"
		admin.EnableS3 = "0"
		admin.Favicon = "/favicon.png"
		admin.CoverUrl = "/cover.webp"
		admin.AvatarUrl = "/avatar.webp"
		if err := tx.Save(&admin).Error; err != nil {
			log.Info().Msgf("用户不存在,初始化[admin/a123456]用户... 失败:%s", err)
		} else {
			log.Info().Msg("用户不存在,初始化[admin/a123456]用户... 成功!")

			// 创建默认欢迎动态
			var memoCount int64
			tx.Table("Memo").Count(&memoCount)
			if memoCount == 0 {
				now := time.Now()
				defaultMemo := db.Memo{
					Content: `
						嗨~您好！
						欢迎使用 Moments 极简朋友圈开源项目。
                        这是一个基于 Golang + Nuxt.js 开发的轻量级朋友圈系统，支持多用户、图文发布、社交互动等功能，可快速部署为个人或小团队的社交平台。
						✨ 主要功能：
						• 支持Markdown语法记录生活
						• 图片上传与缩略图生成
						• 音乐视频嵌入(网易云/B站)
						• 点赞评论互动
						• 标签分类管理
						• 暗黑模式适配
						• 完美移动端体验
						• 支持邮件通知、企业微信Webhook URL通知
						• 支持用户注册与管理
						• 支持数据备份，S3存储
						• 支持友情链接（增删改）
						• 支持全局搜索（私密内容除外）
						• 支持动态预发布、置顶、编辑和删除
						• 支持Google Recaptcha，自定义CSS、JS、备案号、Favicon等
						• 更多功能正在开发中，敬请期待！
						🚀 快速开始
						通过导航栏 "我" ，默认账户（admin/a123456） 登录后台，修改个人信息及站点配置，即可开始记录和分享您的生活点滴。

						#极简 #朋友圈`,
					UserId:    admin.Id,
					Pinned:    func() *bool { b := true; return &b }(),      // 设置为置顶
					ShowType:  func() *int32 { i := int32(1); return &i }(), // 公开显示
					CreatedAt: &now,
					UpdatedAt: &now,
					Ext:       "{}", // 空的扩展字段
				}

				if err := tx.Save(&defaultMemo).Error; err != nil {
					log.Error().Msgf("创建默认欢迎动态失败: %s", err)
				} else {
					log.Info().Msg("创建默认欢迎动态成功!")

					// 创建默认评论
					defaultComment := db.Comment{
						Content:   "哎哟~不错哦！期待后续更多功能 🎉",
						MemoId:    defaultMemo.Id,
						Username:  admin.Nickname,
						Author:    fmt.Sprintf("%d", admin.Id),
						CreatedAt: &now,
						UpdatedAt: &now,
					}

					if err := tx.Save(&defaultComment).Error; err != nil {
						log.Error().Msgf("创建默认评论失败: %s", err)
					} else {
						log.Info().Msg("创建默认评论成功!")
					}

					// 创建默认点赞
					adminId := int(admin.Id)
					defaultLike := db.Like{
						MemoID:    int(defaultMemo.Id),
						UserID:    &adminId,
						CreatedAt: &now,
					}

					if err := tx.Save(&defaultLike).Error; err != nil {
						log.Error().Msgf("创建默认点赞失败: %s", err)
					} else {
						log.Info().Msg("创建默认点赞成功!")
					}
				}
			}
		}
	}
	item.AdminUserName = admin.Username
	item.Css = admin.Css
	item.Js = admin.Js
	item.BeiAnNo = admin.BeianNo
	item.Favicon = admin.Favicon
	item.Title = admin.Title
	if admin.EnableS3 == "0" {
		item.EnableS3 = false
	} else {
		item.EnableS3 = true
		item.S3 = vo.S3VO{
			Domain:          admin.Domain,
			Bucket:          admin.Bucket,
			Region:          admin.Region,
			AccessKey:       admin.AccessKey,
			SecretKey:       admin.SecretKey,
			Endpoint:        admin.Endpoint,
			ThumbnailSuffix: admin.ThumbnailSuffix,
		}
	}
	item.EnableGoogleRecaptcha = false
	item.EnableComment = true
	item.EnableMusicPlayer = true
	item.MaxCommentLength = 300
	item.CommentOrder = "desc"
	item.TimeFormat = "timeAgo"
	var sysConfig db.SysConfig

	content, err := json.Marshal(&item)
	if err != nil {
		log.Error().Msgf("初始化默认配置执行异常:%s", err)
		return err
	}
	sysConfig.Content = string(content)
	if err := tx.Save(&sysConfig).Error; err != nil {
		log.Error().Msgf("初始化默认配置执行异常:%s", err)
		return err
	}
	log.Info().Msg("初始化默认配置执行成功")

	var memos []db.Memo
	tx.Find(&memos)
	for _, memo := range memos {
		log.Info().Msgf("开始迁移memo id:%d", memo.Id)
		var extMap = map[string]any{}
		var ext vo.MemoExt
		err := json.Unmarshal([]byte(memo.Ext), &extMap)
		if err != nil {
			log.Warn().Msgf("memo id:%d ext属性不是标准的json格式 => %s,忽略..", memo.Id, memo.Ext)
			continue
		}
		if value, exist := extMap["videoUrl"]; exist && value != "" {
			ext.Video.Type = "online"
			ext.Video.Value = value.(string)
		}
		if value, exist := extMap["localVideoUrl"]; exist && value != "" {
			ext.Video.Type = "online"
			ext.Video.Value = value.(string)
		}
		if memo.BilibiliUrl != "" {
			ext.Video.Type = "bilibili"
			ext.Video.Value = fmt.Sprintf("<iframe src=\"%s\" scrolling=\"no\" border=\"0\" frameborder=\"no\" framespacing=\"0\" allowfullscreen=\"true\"></iframe>", memo.BilibiliUrl)
		}

		extContent, _ := json.Marshal(ext)
		memo.Ext = string(extContent)
		newTags := ""

		memoContent, tags := handler.FindAndReplaceTags(memo.Content)
		if len(tags) > 0 {
			memo.Content = memoContent
			newTags = strings.Join(tags, ",")
			if newTags != "" {
				newTags = newTags + ","
			}
			memo.Tags = &newTags
		}

		if err = tx.Save(&memo).Error; err != nil {
			log.Error().Msgf("迁移memo id:%d 失败, 原因：%v", memo.Id, err)
		} else {
			log.Info().Msgf("迁移memo id:%d 成功", memo.Id)
		}
	}

	return nil
}

func migrateFixTimestamps(tx *gorm.DB) error {
	if err := tx.Exec(`UPDATE memo
SET 
    createdAt = datetime(createdAt / 1000, 'unixepoch'),
    updatedAt = datetime(updatedAt / 1000, 'unixepoch')
WHERE 
    ((createdAt NOT LIKE '%-%' AND length(createdAt) = 13) OR 
    (updatedAt NOT LIKE '%-%' AND length(updatedAt) = 13))`).Error; err != nil {
		return err
	}

	if err := tx.Exec(`UPDATE comment
SET 
    createdAt = datetime(createdAt / 1000, 'unixepoch'),
    updatedAt = datetime(updatedAt / 1000, 'unixepoch')
WHERE 
    ((createdAt NOT LIKE '%-%' AND length(createdAt) = 13) OR 
    (updatedAt NOT LIKE '%-%' AND length(updatedAt) = 13))`).Error; err != nil {
		return err
	}

	if err := tx.Exec(`UPDATE user
SET 
    createdAt = datetime(createdAt / 1000, 'unixepoch'),
    updatedAt = datetime(updatedAt / 1000, 'unixepoch')
WHERE 
    ((createdAt NOT LIKE '%-%' AND length(createdAt) = 13) OR 
    (updatedAt NOT LIKE '%-%' AND length(updatedAt) = 13))`).Error; err != nil {
		return err
	}

	return nil
}

func migrateIframeVideoUrl(tx *gorm.DB, log zerolog.Logger) error {
	var memos []db.Memo
	tx.Find(&memos)

	bilibiliUrlReg := regexp.MustCompile(`src=['"](?:https?:)?(?:\/)*([^'"]+)['"]`)

	for _, memo := range memos {
		var ext vo.MemoExt
		err := json.Unmarshal([]byte(memo.Ext), &ext)
		if err != nil {
			log.Warn().Msgf("memo id: %d 的 ext 不是标准的 json 格式 => %s", memo.Id, memo.Ext)
			continue
		}

		if ext.Video.Value == "" ||
			strings.HasPrefix(ext.Video.Value, "https://player.bilibili.com/player.html") {
			continue
		}

		log.Info().Msgf("开始迁移 memo id: %d 的 %s url: %s", memo.Id, ext.Video.Type, ext.Video.Value)

		if strings.HasPrefix(ext.Video.Value, "//") {
			ext.Video.Value = fmt.Sprintf("https:%s", ext.Video.Value)
		} else if ext.Video.Type == "bilibili" {
			matchResult := bilibiliUrlReg.FindStringSubmatch(ext.Video.Value)
			if matchResult == nil {
				continue
			}

			ext.Video.Value = fmt.Sprintf(`https://%s`, matchResult[1])
		} else {
			log.Info().Msgf("视频地址无需迁移")
			continue
		}

		log.Info().Msgf("迁移后的 url: %s", ext.Video.Value)
		extContent, _ := json.Marshal(ext)
		memo.Ext = string(extContent)
		if err = tx.Save(&memo).Error; err == nil {
			log.Info().Msgf("迁移 memo id: %d 成功", memo.Id)
		} else {
			log.Error().Msgf("迁移 memo id: %d 失败, 原因：%v", memo.Id, err)
		}
	}

	return nil
}

func migrateFriendLink(tx *gorm.DB, log zerolog.Logger) error {
	var sysConfig string
	tx.Raw("SELECT content FROM SysConfig").Scan(&sysConfig)

	var config map[string]any
	err := json.Unmarshal([]byte(sysConfig), &config)
	if err != nil {
		log.Error().Msgf("反序列化原配置出错, err: %v", err)
		return err
	}

	friendLinks, ok := config["friendLinks"].(string)
	if !ok {
		return nil
	}

	log.Info().Msgf("开始迁移友情链接, friendLinks: %s", friendLinks)

	for _, friendLink := range strings.Split(friendLinks, "\n") {
		if friendLink == "" {
			continue
		}

		itemList := strings.Split(friendLink, "|")
		if len(itemList) != 3 {
			continue
		}

		now := time.Now()
		name := itemList[0]
		url := itemList[1]
		icon := itemList[2]
		log.Info().Msgf("创建友情链接, name: %s, url: %s, icon: %s", name, url, icon)
		tx.Exec("INSERT INTO Friend(name, url, icon, createdAt, updatedAt) VALUES(?, ?, ?, ?, ?)", name, url, icon, now, now)
	}

	log.Info().Msgf("迁移友情链接完成")

	config["friendLinks"] = nil
	content, err := json.Marshal(config)
	if err != nil {
		log.Error().Msgf("序列化新配置失败, err: %v", err)
		return err
	}

	tx.Exec("UPDATE SysConfig SET content = ?", string(content))
	return nil
}

func migrateRemoveOIDC(tx *gorm.DB, log zerolog.Logger) error {
	// 删除 User 表的 oidcSub 列（如果存在）
	if tx.Migrator().HasColumn(&db.User{}, "oidcSub") {
		log.Info().Msg("开始移除 User 表的 oidcSub 列...")
		if err := tx.Migrator().DropColumn(&db.User{}, "oidcSub"); err != nil {
			log.Error().Msgf("删除 oidcSub 列失败: %v", err)
			return err
		}
		log.Info().Msg("成功移除 User 表的 oidcSub 列")
	}

	// 清理 SysConfig Content JSON 中的 OIDC 字段
	var sysConfig db.SysConfig
	if err := tx.First(&sysConfig).Error; err != nil {
		return nil
	}

	var content map[string]any
	if err := json.Unmarshal([]byte(sysConfig.Content), &content); err != nil {
		log.Warn().Msgf("清理 SysConfig 中的 OIDC 字段失败，无法解析 JSON: %v", err)
		return nil
	}

	deletedKeys := []string{
		"enableOIDC", "oidcIssuer", "oidcClientId",
		"oidcClientSecret", "oidcRedirectUri", "oidcScopes",
	}
	modified := false
	for _, key := range deletedKeys {
		if _, exists := content[key]; exists {
			delete(content, key)
			modified = true
		}
	}

	if modified {
		newContent, err := json.Marshal(content)
		if err != nil {
			log.Error().Msgf("重新序列化 SysConfig 失败: %v", err)
			return err
		}
		sysConfig.Content = string(newContent)
		if err := tx.Save(&sysConfig).Error; err != nil {
			log.Error().Msgf("保存清理后的 SysConfig 失败: %v", err)
			return err
		}
		log.Info().Msg("成功清理 SysConfig 中的 OIDC 字段")
	}

	return nil
}

func migrateRemoveAI(tx *gorm.DB, log zerolog.Logger) error {
	// 清理 SysConfig Content JSON 中的 AI 字段
	var sysConfig db.SysConfig
	if err := tx.First(&sysConfig).Error; err != nil {
		return nil
	}

	var content map[string]any
	if err := json.Unmarshal([]byte(sysConfig.Content), &content); err != nil {
		log.Warn().Msgf("清理 SysConfig 中的 AI 字段失败，无法解析 JSON: %v", err)
		return nil
	}

	deletedKeys := []string{
		"enableAI", "aiApiKey", "aiApiUrl", "aiModel",
	}
	modified := false
	for _, key := range deletedKeys {
		if _, exists := content[key]; exists {
			delete(content, key)
			modified = true
		}
	}

	if modified {
		newContent, err := json.Marshal(content)
		if err != nil {
			log.Error().Msgf("重新序列化 SysConfig 失败: %v", err)
			return err
		}
		sysConfig.Content = string(newContent)
		if err := tx.Save(&sysConfig).Error; err != nil {
			log.Error().Msgf("保存清理后的 SysConfig 失败: %v", err)
			return err
		}
		log.Info().Msg("成功清理 SysConfig 中的 AI 字段")
	}

	return nil
}

func migrateInitStatFromMemo(tx *gorm.DB, log zerolog.Logger) error {
	log.Info().Msg("开始迁移 Memo 表的 viewCount 到 Stat 表...")

	// 首先检查是否已经有 Stat 数据了
	var statCount int64
	tx.Model(&db.Stat{}).Count(&statCount)
	if statCount > 0 {
		log.Info().Msgf("Stat 表中已有 %d 条数据，跳过初始化", statCount)
		return nil
	}

	// 按日期分组查询 Memo 表的 viewCount 总和
	type DailyViewCount struct {
		Date  string
		Count int64
	}
	var dailyCounts []DailyViewCount

	if err := tx.Model(&db.Memo{}).
		Select("DATE(createdAt) as date, COALESCE(SUM(viewCount), 0) as count").
		Group("DATE(createdAt)").
		Order("date ASC").
		Scan(&dailyCounts).Error; err != nil {
		log.Error().Msgf("查询 Memo 表按日期统计的 viewCount 失败: %v", err)
		return err
	}

	log.Info().Msgf("查询到 %d 天的数据需要迁移", len(dailyCounts))

	// 批量插入到 Stat 表
	now := time.Now()
	successCount := 0
	for _, dc := range dailyCounts {
		if dc.Date == "" || dc.Count <= 0 {
			continue
		}

		stat := db.Stat{
			Date:      dc.Date,
			ViewCount: dc.Count,
			CreatedAt: &now,
			UpdatedAt: &now,
		}

		if err := tx.Save(&stat).Error; err != nil {
			log.Error().Msgf("插入 Stat 表日期 %s 失败: %v", dc.Date, err)
		} else {
			log.Info().Msgf("成功迁移日期 %s 的 %d 次访问量", dc.Date, dc.Count)
			successCount++
		}
	}

	log.Info().Msgf("迁移 Memo 表的 viewCount 到 Stat 表完成，成功迁移 %d 天的数据", successCount)
	return nil
}

func migrateProjectsToOwnTable(tx *gorm.DB, log zerolog.Logger) error {
	var count int64
	tx.Model(&db.Project{}).Count(&count)
	if count > 0 {
		log.Info().Msg("Project 表已有数据，跳过项目迁移")
		return nil
	}

	var pages []db.Page
	if err := tx.Where("ext != ''").Find(&pages).Error; err != nil {
		log.Error().Msgf("查询页面失败: %v", err)
		return err
	}

	migrated := 0
	for _, page := range pages {
		if page.Ext == "" {
			continue
		}
		var ext map[string]any
		if err := json.Unmarshal([]byte(page.Ext), &ext); err != nil {
			log.Warn().Msgf("页面 id:%d ext 不是标准 JSON: %s", page.Id, page.Ext)
			continue
		}
		projects, ok := ext["projects"].([]any)
		if !ok || len(projects) == 0 {
			continue
		}

		for i, p := range projects {
			projectMap, ok := p.(map[string]any)
			if !ok {
				continue
			}
			name, _ := projectMap["name"].(string)
			if name == "" {
				continue
			}
			url, _ := projectMap["url"].(string)
			coverUrl, _ := projectMap["coverUrl"].(string)
			description, _ := projectMap["description"].(string)
			now := time.Now()
			project := db.Project{
				Name:        name,
				Url:         url,
				CoverUrl:    coverUrl,
				Description: description,
				SortOrder:   int32(i),
				CreatedAt:   &now,
				UpdatedAt:   &now,
			}
			if err := tx.Create(&project).Error; err != nil {
				log.Error().Msgf("迁移项目失败: %v", err)
				continue
			}
			migrated++
		}

		ext["projects"] = []any{}
		newExt, _ := json.Marshal(ext)
		page.Ext = string(newExt)
		if err := tx.Save(&page).Error; err != nil {
			log.Error().Msgf("清空页面 projects 失败: %v", err)
		}
	}

	log.Info().Msgf("项目迁移完成，共迁移 %d 条", migrated)
	return nil
}

func migrateMessageFromEmail(tx *gorm.DB, log zerolog.Logger) error {
	// 添加 from_email 列（如果不存在）
	if !tx.Migrator().HasColumn(&db.Message{}, "from_email") {
		log.Info().Msg("开始为 Message 表添加 from_email 列...")
		if err := tx.Migrator().AddColumn(&db.Message{}, "from_email"); err != nil {
			log.Error().Msgf("添加 from_email 列失败: %v", err)
			return err
		}
		log.Info().Msg("成功为 Message 表添加 from_email 列")
	}

	// 从已有的评论记录中回填访客邮箱
	var messages []db.Message
	if err := tx.Where("from_guest_id != '' AND (from_email IS NULL OR from_email = '')").Find(&messages).Error; err != nil {
		log.Error().Msgf("查询需要回填邮箱的消息失败: %v", err)
		return err
	}

	for _, msg := range messages {
		var comment db.Comment
		if err := tx.Where("guestId = ? AND email != ''", msg.FromGuestId).Order("createdAt DESC").First(&comment).Error; err != nil {
			continue
		}
		if err := tx.Model(&db.Message{}).Where("id = ?", msg.Id).Update("from_email", comment.Email).Error; err != nil {
			log.Error().Msgf("回填消息 %d 的邮箱失败: %v", msg.Id, err)
		}
	}

	log.Info().Msg("消息邮箱回填完成")
	return nil
}
