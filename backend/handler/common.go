package handler

import (
	"encoding/json"
	"strconv"

	"github.com/kingwrcy/moments/db"
	"github.com/kingwrcy/moments/pkg/util"
	"github.com/kingwrcy/moments/vo"
	"gorm.io/gorm"
)

// loadSysConfigVO 加载系统配置并反序列化，查询/反序列化失败时返回零值（与既有调用点的容错行为一致）
func loadSysConfigVO(gdb *gorm.DB) vo.FullSysConfigVO {
	var sysConfig db.SysConfig
	gdb.First(&sysConfig)
	var configVO vo.FullSysConfigVO
	_ = json.Unmarshal([]byte(sysConfig.Content), &configVO)
	return configVO
}

// fillCommentAvatars 为评论列表填充头像：注册用户取其头像，否则回退 Gravatar
func fillCommentAvatars(comments []db.Comment, gdb *gorm.DB, sysConfigVO *vo.FullSysConfigVO, uploadDir string) {
	// 收集作者ID用于查询注册用户头像
	authorIDs := make([]int, 0)
	for _, comment := range comments {
		if comment.Author != "" {
			authorID, _ := strconv.Atoi(comment.Author)
			if authorID > 0 {
				authorIDs = append(authorIDs, authorID)
			}
		}
	}
	userMap := make(map[int]db.User)
	if len(authorIDs) > 0 {
		var users []db.User
		if err := gdb.Where("id IN ?", authorIDs).Find(&users).Error; err == nil {
			for _, user := range users {
				userMap[int(user.Id)] = user
			}
		}
	}

	// 填充头像
	for i := range comments {
		if comments[i].Author != "" {
			authorID, _ := strconv.Atoi(comments[i].Author)
			if user, ok := userMap[authorID]; ok {
				comments[i].AvatarUrl = user.AvatarUrl
			}
		}
		if comments[i].AvatarUrl == "" && comments[i].Email != "" {
			comments[i].AvatarUrl = util.CacheGravatar(comments[i].Email, 64, sysConfigVO.AvatarSource, uploadDir)
			if comments[i].AvatarUrl == "" {
				comments[i].AvatarUrl = util.GetGravatarURL(comments[i].Email, 64, sysConfigVO.AvatarSource)
			}
		}
	}
}
