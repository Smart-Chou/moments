package handler

import (
	"strconv"

	"github.com/kingwrcy/moments/db"
	"github.com/labstack/echo/v4"
	"github.com/samber/do/v2"
)

type PageHandler struct {
	base BaseHandler
}

func NewPageHandler(injector do.Injector) *PageHandler {
	return &PageHandler{do.MustInvoke[BaseHandler](injector)}
}

type getPageListResp struct {
	List  []db.Page `json:"list,omitempty"`
	Total int64     `json:"total,omitempty"`
}

// 获取页面列表（管理员）
// @Router /api/page/adminList [post]
func (h PageHandler) ListPages(c echo.Context) error {
	context := c.(CustomContext)
	currentUser := context.CurrentUser()
	if currentUser == nil || currentUser.Id != 1 {
		return FailRespWithMsg(c, Fail, "你没有权限查看页面列表")
	}

	var req struct {
		Page int `json:"page"`
		Size int `json:"size"`
	}
	if err := c.Bind(&req); err != nil {
		return FailResp(c, ParamError)
	}

	if req.Page <= 0 {
		req.Page = 1
	}
	if req.Size <= 0 {
		req.Size = 10
	}

	var pages []db.Page
	var total int64

	query := h.base.db.Model(&db.Page{})
	query.Count(&total)

	if err := query.Order("sortOrder ASC, id DESC").
		Offset((req.Page - 1) * req.Size).
		Limit(req.Size).
		Find(&pages).Error; err != nil {
		h.base.log.Error().Msgf("获取页面列表失败, %v", err)
		return FailRespWithMsg(c, Fail, "获取页面列表失败")
	}

	return SuccessResp(c, getPageListResp{
		List:  pages,
		Total: total,
	})
}

// 获取页面列表（公开）
// @Router /api/page/list [post]
func (h PageHandler) ListPublicPages(c echo.Context) error {
	var pages []db.Page
	var total int64

	if err := h.base.db.Model(&db.Page{}).Where("status = 1").Count(&total).
		Order("sortOrder ASC, id DESC").Find(&pages).Error; err != nil {
		h.base.log.Error().Msgf("获取公开页面列表失败, %v", err)
		return FailRespWithMsg(c, Fail, "获取页面列表失败")
	}

	return SuccessResp(c, getPageListResp{
		List:  pages,
		Total: total,
	})
}

// 获取单个页面（公开）
// @Router /api/page/get [post]
func (h PageHandler) GetPage(c echo.Context) error {
	slug := c.QueryParam("slug")
	idStr := c.QueryParam("id")

	var page db.Page
	var err error

	if slug != "" {
		err = h.base.db.Where("slug = ? AND status = 1", slug).First(&page).Error
	} else if idStr != "" {
		id, parseErr := strconv.Atoi(idStr)
		if parseErr != nil {
			return FailResp(c, ParamError)
		}
		err = h.base.db.Where("id = ? AND status = 1", id).First(&page).Error
	} else {
		return FailResp(c, ParamError)
	}

	if err != nil {
		return FailRespWithMsg(c, NotFound, "页面不存在")
	}

	return SuccessResp(c, page)
}

// 获取单个页面详情（管理员，包含未发布的）
// @Router /api/page/getDetail [post]
func (h PageHandler) GetPageDetail(c echo.Context) error {
	context := c.(CustomContext)
	currentUser := context.CurrentUser()
	if currentUser == nil || currentUser.Id != 1 {
		return FailRespWithMsg(c, Fail, "你没有权限查看页面详情")
	}

	idStr := c.QueryParam("id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		return FailResp(c, ParamError)
	}

	var page db.Page
	if err := h.base.db.First(&page, id).Error; err != nil {
		return FailRespWithMsg(c, NotFound, "页面不存在")
	}

	return SuccessResp(c, page)
}

// 保存页面
// @Router /api/page/save [post]
func (h PageHandler) SavePage(c echo.Context) error {
	context := c.(CustomContext)
	currentUser := context.CurrentUser()
	if currentUser == nil || currentUser.Id != 1 {
		return FailRespWithMsg(c, Fail, "你没有权限保存页面")
	}

	var page db.Page
	if err := c.Bind(&page); err != nil {
		return FailResp(c, ParamError)
	}

	if page.Title == "" {
		return FailRespWithMsg(c, Fail, "请输入页面标题")
	}
	if page.Slug == "" {
		return FailRespWithMsg(c, Fail, "请输入页面路径标识")
	}

	if page.Id > 0 {
		var existing db.Page
		if err := h.base.db.First(&existing, page.Id).Error; err != nil {
			return FailRespWithMsg(c, NotFound, "页面不存在")
		}

		var count int64
		h.base.db.Model(&db.Page{}).Where("slug = ? AND id != ?", page.Slug, page.Id).Count(&count)
		if count > 0 {
			return FailRespWithMsg(c, Fail, "页面路径标识已存在")
		}

		existing.Title = page.Title
		existing.Slug = page.Slug
		existing.Content = page.Content
		existing.CoverUrl = page.CoverUrl
		existing.Description = page.Description
		existing.Status = page.Status
		existing.SortOrder = page.SortOrder
		existing.EnableComment = page.EnableComment
		existing.Template = page.Template
		existing.Ext = page.Ext

		if err := h.base.db.Save(&existing).Error; err != nil {
			h.base.log.Error().Msgf("更新页面失败, %v", err)
			return FailRespWithMsg(c, Fail, "更新页面失败")
		}
	} else {
		var count int64
		h.base.db.Model(&db.Page{}).Where("slug = ?", page.Slug).Count(&count)
		if count > 0 {
			return FailRespWithMsg(c, Fail, "页面路径标识已存在")
		}

		if err := h.base.db.Create(&page).Error; err != nil {
			h.base.log.Error().Msgf("创建页面失败, %v", err)
			return FailRespWithMsg(c, Fail, "创建页面失败")
		}
	}

	return SuccessResp(c, page)
}

// 删除页面
// @Router /api/page/delete [post]
func (h PageHandler) DeletePage(c echo.Context) error {
	context := c.(CustomContext)
	currentUser := context.CurrentUser()
	if currentUser == nil || currentUser.Id != 1 {
		return FailRespWithMsg(c, Fail, "你没有权限删除页面")
	}

	id, err := strconv.Atoi(c.QueryParam("id"))
	if err != nil {
		return FailResp(c, ParamError)
	}

	if err := h.base.db.Delete(&db.Page{}, id).Error; err != nil {
		h.base.log.Error().Msgf("删除页面失败, %v", err)
		return FailRespWithMsg(c, Fail, "删除页面失败")
	}

	return SuccessResp(c, map[string]any{})
}
