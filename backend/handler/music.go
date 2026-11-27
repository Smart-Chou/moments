package handler

import (
	"encoding/json"
	"time"

	"github.com/kingwrcy/moments/db"
	"github.com/kingwrcy/moments/vo"
	"github.com/labstack/echo/v4"
	"github.com/samber/do/v2"
)

type MusicHandler struct {
	base BaseHandler
}

func NewMusicHandler(injector do.Injector) *MusicHandler {
	return &MusicHandler{
		base: do.MustInvoke[BaseHandler](injector),
	}
}

type MusicItemVO struct {
	MemoId    int32      `json:"memoId"`              //来源动态ID
	Id        string     `json:"id"`                  //音频文件地址
	Title     string     `json:"title,omitempty"`     //歌名
	Artist    string     `json:"artist,omitempty"`    //歌手
	Lyrics    string     `json:"lyrics,omitempty"`    //LRC格式歌词
	Cover     string     `json:"cover,omitempty"`     //封面地址
	Username  string     `json:"username,omitempty"`  //分享者用户名
	Nickname  string     `json:"nickname,omitempty"`  //分享者昵称
	CreatedAt *time.Time `json:"createdAt,omitempty"` //分享时间
}

// GetMusicList 聚合所有公开动态中本地上传的音乐（ext.music.server=local），供音乐模板独立页播放器使用
func (h MusicHandler) GetMusicList(c echo.Context) error {
	var memos []db.Memo
	// ext 默认为 '{}'，json_extract 返回 NULL 时条件不成立，天然过滤无音乐动态
	if err := h.base.db.Model(&db.Memo{}).
		Select("Id, UserId, Ext, createdAt").
		Where("showType = 1").
		Where("ext->>'music.server' = 'local'").
		Where("ext->>'music.id' != ''").
		Order("createdAt DESC").
		Find(&memos).Error; err != nil {
		return FailRespWithMsg(c, Fail, "获取音乐列表失败")
	}

	usernames := map[int32]string{}
	nicknames := map[int32]string{}
	if len(memos) > 0 {
		ids := make([]int32, 0, len(memos))
		seen := map[int32]bool{}
		for _, m := range memos {
			if !seen[m.UserId] {
				seen[m.UserId] = true
				ids = append(ids, m.UserId)
			}
		}
		var users []db.User
		if err := h.base.db.Select("Id, username, nickname").Where("id IN ?", ids).Find(&users).Error; err == nil {
			for _, u := range users {
				usernames[u.Id] = u.Username
				nicknames[u.Id] = u.Nickname
			}
		}
	}

	list := make([]MusicItemVO, 0)
	for _, m := range memos {
		var ext vo.MemoExt
		if err := json.Unmarshal([]byte(m.Ext), &ext); err != nil {
			continue
		}
		if ext.Music.ID == "" {
			continue
		}
		list = append(list, MusicItemVO{
			MemoId:    m.Id,
			Id:        ext.Music.ID,
			Title:     ext.Music.Title,
			Artist:    ext.Music.Artist,
			Lyrics:    ext.Music.Lyrics,
			Cover:     ext.Music.Cover,
			Username:  usernames[m.UserId],
			Nickname:  nicknames[m.UserId],
			CreatedAt: m.CreatedAt,
		})
	}
	return SuccessResp(c, list)
}
