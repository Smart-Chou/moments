package handler

import (
	"database/sql"
	"github.com/labstack/echo/v4"
	"github.com/samber/do/v2"
	"sort"
	"strings"
)

type TagHandler struct {
	base BaseHandler
}

func NewTagHandler(injector do.Injector) *TagHandler {
	return &TagHandler{do.MustInvoke[BaseHandler](injector)}
}

// TagItem 标签项（含名称和出现次数）
type TagItem struct {
	Name  string `json:"name"`
	Count int    `json:"count"`
}

type tagListResp struct {
	Tags []TagItem `json:"tags,omitempty"` //标签列表（按使用次数降序）
}

// List godoc
//
//	@Tags		Tag
//	@Summary	标签列表
//	@Accept		json
//	@Produce	json
//	@Param		x-api-token	header		string	true	"登录TOKEN"
//	@Success	200			{object}	tagListResp
//	@Router		/api/file/s3PreSigned [post]
func (t TagHandler) List(c echo.Context) error {
	context := c.(CustomContext)
	currentUser := context.CurrentUser()

	var tags []sql.NullString
	t.base.db.Table("Memo").Select("tags").Where("userId = ?", currentUser.Id).Find(&tags)

	tagMap := make(map[string]int, len(tags))
	for _, tagLine := range tags {
		if !tagLine.Valid {
			continue
		}
		for _, tag := range strings.Split(tagLine.String, ",") {
			tag = strings.TrimSpace(tag)
			if tag != "" {
				tagMap[tag]++
			}
		}
	}

	items := make([]TagItem, 0, len(tagMap))
	for name, count := range tagMap {
		items = append(items, TagItem{Name: name, Count: count})
	}

	// 按使用次数降序排列
	sort.Slice(items, func(i, j int) bool {
		return items[i].Count > items[j].Count
	})

	return SuccessResp(c, tagListResp{
		Tags: items,
	})
}
