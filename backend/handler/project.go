package handler

import (
	"strconv"

	"github.com/kingwrcy/moments/db"
	"github.com/labstack/echo/v4"
	"github.com/samber/do/v2"
)

type ProjectHandler struct {
	base BaseHandler
}

func NewProjectHandler(injector do.Injector) *ProjectHandler {
	return &ProjectHandler{do.MustInvoke[BaseHandler](injector)}
}

type getProjectListResp struct {
	List []db.Project `json:"list,omitempty"`
}

// 获取项目列表
// @Router /api/project/list [post]
func (p ProjectHandler) ListProjects(c echo.Context) error {
	var projects []db.Project
	if err := p.base.db.Order("sortOrder ASC, id DESC").Find(&projects).Error; err != nil {
		p.base.log.Error().Msgf("获取项目列表失败, %v", err)
		return FailRespWithMsg(c, Fail, "获取项目列表失败")
	}

	return SuccessResp(c, getProjectListResp{
		List: projects,
	})
}

// 保存项目
// @Router /api/project/save [post]
func (p ProjectHandler) SaveProject(c echo.Context) error {
	context := c.(CustomContext)
	currentUser := context.CurrentUser()
	if currentUser == nil || currentUser.Id != 1 {
		return FailRespWithMsg(c, Fail, "你没有权限保存项目")
	}

	var project db.Project
	if err := c.Bind(&project); err != nil {
		return FailResp(c, ParamError)
	}

	if project.Name == "" {
		return FailRespWithMsg(c, Fail, "请输入项目名称")
	}

	if project.Id > 0 {
		var existing db.Project
		if err := p.base.db.First(&existing, project.Id).Error; err != nil {
			return FailRespWithMsg(c, NotFound, "项目不存在")
		}

		existing.Name = project.Name
		existing.Url = project.Url
		existing.CoverUrl = project.CoverUrl
		existing.Description = project.Description
		existing.SortOrder = project.SortOrder

		if err := p.base.db.Save(&existing).Error; err != nil {
			p.base.log.Error().Msgf("更新项目失败, %v", err)
			return FailRespWithMsg(c, Fail, "更新项目失败")
		}
		return SuccessResp(c, existing)
	}

	if err := p.base.db.Create(&project).Error; err != nil {
		p.base.log.Error().Msgf("创建项目失败, %v", err)
		return FailRespWithMsg(c, Fail, "创建项目失败")
	}

	return SuccessResp(c, project)
}

// 删除项目
// @Router /api/project/delete [post]
func (p ProjectHandler) DeleteProject(c echo.Context) error {
	context := c.(CustomContext)
	currentUser := context.CurrentUser()
	if currentUser == nil || currentUser.Id != 1 {
		return FailRespWithMsg(c, Fail, "你没有权限删除项目")
	}

	id, err := strconv.Atoi(c.QueryParam("id"))
	if err != nil {
		return FailResp(c, ParamError)
	}

	if err := p.base.db.Delete(&db.Project{}, id).Error; err != nil {
		p.base.log.Error().Msgf("删除项目失败, %v", err)
		return FailRespWithMsg(c, Fail, "删除项目失败")
	}

	return SuccessResp(c, h{})
}
