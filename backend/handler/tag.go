package handler

import (
	"sort"
	"strconv"
	"strings"

	"github.com/kingwrcy/moments/db"
	"github.com/labstack/echo/v4"
	"github.com/samber/do/v2"
)

type TagHandler struct {
	base BaseHandler
}

func NewTagHandler(injector do.Injector) *TagHandler {
	return &TagHandler{do.MustInvoke[BaseHandler](injector)}
}

// TagItem 标签项（含名称和出现次数）
type TagItem struct {
	Name     string `json:"name"`
	Count    int    `json:"count"`
	UserId   int32  `json:"userId,omitempty"`
	Username string `json:"username,omitempty"`
}

type tagListReq struct {
	Scope string `json:"scope"`
}

type tagListResp struct {
	Tags []TagItem `json:"tags,omitempty"` //标签列表（按使用次数降序）
}

type renameTagReq struct {
	OldName string `json:"oldName"`
	NewName string `json:"newName"`
	UserId  int32  `json:"userId"`
}

type deleteTagReq struct {
	Name   string `json:"name"`
	UserId int32  `json:"userId"`
}

// List godoc
//
//	@Tags		Tag
//	@Summary	标签列表
//	@Accept		json
//	@Produce	json
//	@Param		x-api-token	header		string		true	"登录TOKEN"
//	@Param		scope		body		string		false	"查询范围：all 表示全部用户，其他表示当前用户"
//	@Success	200			{object}	tagListResp
//	@Router		/api/tag/list [post]
func (t TagHandler) List(c echo.Context) error {
	context := c.(CustomContext)
	currentUser := context.CurrentUser()

	var req tagListReq
	_ = c.Bind(&req)

	type tagRow struct {
		UserId int32   `gorm:"column:userId"`
		Tags   *string `gorm:"column:tags"`
	}

	var rows []tagRow
	query := t.base.db.Table("Memo").Select("userId", "tags")
	if req.Scope != "all" || currentUser.Id != 1 {
		query = query.Where("userId = ?", currentUser.Id)
	}
	query.Find(&rows)

	type tagKey struct {
		UserId int32
		Name   string
	}

	tagMap := make(map[tagKey]int)
	userIDs := make(map[int32]bool)
	for _, row := range rows {
		if row.Tags == nil || *row.Tags == "" {
			continue
		}
		for _, tag := range strings.Split(*row.Tags, ",") {
			tag = strings.TrimSpace(tag)
			if tag == "" {
				continue
			}
			key := tagKey{UserId: row.UserId, Name: tag}
			tagMap[key]++
			userIDs[row.UserId] = true
		}
	}

	userMap := make(map[int32]string)
	if len(userIDs) > 0 {
		ids := make([]int32, 0, len(userIDs))
		for id := range userIDs {
			ids = append(ids, id)
		}
		var users []db.User
		if err := t.base.db.Select("id, username").Where("id IN ?", ids).Find(&users).Error; err == nil {
			for _, user := range users {
				userMap[user.Id] = user.Username
			}
		}
	}

	items := make([]TagItem, 0, len(tagMap))
	for key, count := range tagMap {
		username := userMap[key.UserId]
		if username == "" {
			username = strconv.Itoa(int(key.UserId))
		}
		items = append(items, TagItem{
			Name:     key.Name,
			Count:    count,
			UserId:   key.UserId,
			Username: username,
		})
	}

	// 按使用次数降序排列
	sort.Slice(items, func(i, j int) bool {
		return items[i].Count > items[j].Count
	})

	return SuccessResp(c, tagListResp{
		Tags: items,
	})
}

// RenameTag 重命名标签
func (t TagHandler) RenameTag(c echo.Context) error {
	context := c.(CustomContext)
	currentUser := context.CurrentUser()

	var req renameTagReq
	if err := c.Bind(&req); err != nil {
		return FailResp(c, ParamError)
	}

	oldName := strings.TrimSpace(req.OldName)
	newName := strings.TrimSpace(req.NewName)
	if oldName == "" || newName == "" || strings.Contains(newName, ",") {
		return FailRespWithMsg(c, ParamError, "标签名不能为空且不能包含逗号")
	}
	if oldName == newName {
		return SuccessResp(c, h{})
	}

	targetUserId := req.UserId
	if targetUserId == 0 {
		targetUserId = currentUser.Id
	}
	if currentUser.Id != targetUserId && currentUser.Id != 1 {
		return FailRespWithMsg(c, Fail, "没有权限")
	}

	var memos []db.Memo
	t.base.db.Where("userId = ? AND tags IS NOT NULL AND tags != ?", targetUserId, "").Find(&memos)

	for i := range memos {
		tags := parseTags(*memos[i].Tags)
		idx := -1
		newExists := false
		for j, tag := range tags {
			if tag == oldName {
				idx = j
			}
			if tag == newName {
				newExists = true
			}
		}
		if idx < 0 {
			continue
		}
		if newExists {
			tags = append(tags[:idx], tags[idx+1:]...)
		} else {
			tags[idx] = newName
		}
		memos[i].Tags = joinTags(tags)
		if err := t.base.db.Save(&memos[i]).Error; err != nil {
			t.base.log.Error().Err(err).Msgf("重命名标签失败, memoId=%d", memos[i].Id)
			return FailRespWithMsg(c, Fail, "重命名失败")
		}
	}

	return SuccessResp(c, h{})
}

// DeleteTag 删除标签
func (t TagHandler) DeleteTag(c echo.Context) error {
	context := c.(CustomContext)
	currentUser := context.CurrentUser()

	var req deleteTagReq
	if err := c.Bind(&req); err != nil {
		return FailResp(c, ParamError)
	}

	name := strings.TrimSpace(req.Name)
	if name == "" {
		return FailRespWithMsg(c, ParamError, "标签名不能为空")
	}

	targetUserId := req.UserId
	if targetUserId == 0 {
		targetUserId = currentUser.Id
	}
	if currentUser.Id != targetUserId && currentUser.Id != 1 {
		return FailRespWithMsg(c, Fail, "没有权限")
	}

	var memos []db.Memo
	t.base.db.Where("userId = ? AND tags IS NOT NULL AND tags != ?", targetUserId, "").Find(&memos)

	for i := range memos {
		tags := parseTags(*memos[i].Tags)
		idx := -1
		for j, tag := range tags {
			if tag == name {
				idx = j
				break
			}
		}
		if idx < 0 {
			continue
		}
		tags = append(tags[:idx], tags[idx+1:]...)
		memos[i].Tags = joinTags(tags)
		if err := t.base.db.Save(&memos[i]).Error; err != nil {
			t.base.log.Error().Err(err).Msgf("删除标签失败, memoId=%d", memos[i].Id)
			return FailRespWithMsg(c, Fail, "删除失败")
		}
	}

	return SuccessResp(c, h{})
}

func parseTags(s string) []string {
	var tags []string
	for _, tag := range strings.Split(s, ",") {
		tag = strings.TrimSpace(tag)
		if tag != "" {
			tags = append(tags, tag)
		}
	}
	return tags
}

func joinTags(tags []string) *string {
	if len(tags) == 0 {
		return nil
	}
	s := strings.Join(tags, ",") + ","
	return &s
}
