package handler

import (
	"context"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/chromedp/chromedp"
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

type screenshotReq struct {
	Url string `json:"url"`
}

type screenshotResp struct {
	Url string `json:"url"`
}

// Screenshot 使用本地 Chrome/Chromium 无头浏览器截取网址首页，保存到本地上传目录
// @Router /api/project/screenshot [post]
func (p ProjectHandler) Screenshot(c echo.Context) error {
	var req screenshotReq
	if err := c.Bind(&req); err != nil {
		return FailResp(c, ParamError)
	}

	req.Url = strings.TrimSpace(req.Url)
	if req.Url == "" {
		return FailRespWithMsg(c, ParamError, "请输入网址")
	}

	if !strings.HasPrefix(req.Url, "http://") && !strings.HasPrefix(req.Url, "https://") {
		req.Url = "https://" + req.Url
	}

	if _, err := url.Parse(req.Url); err != nil {
		return FailRespWithMsg(c, ParamError, "网址格式错误")
	}

	imgData, err := captureScreenshot(c.Request().Context(), req.Url)
	if err != nil {
		p.base.log.Error().Msgf("截图失败, %v", err)
		if strings.Contains(err.Error(), "exec: \"google-chrome\"") || strings.Contains(err.Error(), "exec: \"chromium\"") || strings.Contains(err.Error(), "could not find executable") {
			return FailRespWithMsg(c, Fail, "未找到 Chrome/Chromium，请安装浏览器后重试，或手动上传封面")
		}
		return FailRespWithMsg(c, Fail, "截图失败，请手动上传封面")
	}

	if len(imgData) == 0 {
		return FailRespWithMsg(c, Fail, "截图内容为空")
	}

	coverUrl, err := SaveUploadFile(p.base.cfg.UploadDir, imgData, ".png")
	if err != nil {
		p.base.log.Error().Msgf("保存截图失败, %v", err)
		return FailRespWithMsg(c, Fail, "保存截图失败")
	}

	return SuccessResp(c, screenshotResp{Url: coverUrl})
}

func captureScreenshot(ctx context.Context, targetURL string) ([]byte, error) {
	// 使用 headless 无头模式，并附加窗口位置到屏幕外，避免 Windows 上弹出可见窗口
	opts := []chromedp.ExecAllocatorOption{
		chromedp.NoFirstRun,
		chromedp.NoDefaultBrowserCheck,
		chromedp.Flag("headless", true),
		chromedp.Flag("window-position", "-32000,-32000"),
		chromedp.Flag("disable-gpu", true),
		chromedp.Flag("no-sandbox", true),
		chromedp.Flag("disable-dev-shm-usage", true),
		chromedp.Flag("disable-setuid-sandbox", true),
		chromedp.Flag("disable-background-networking", true),
		chromedp.Flag("disable-background-timer-throttling", true),
		chromedp.Flag("disable-breakpad", true),
		chromedp.Flag("disable-default-apps", true),
		chromedp.Flag("disable-extensions", true),
		chromedp.Flag("disable-features", "TranslateUI"),
		chromedp.Flag("disable-hang-monitor", true),
		chromedp.Flag("disable-prompt-on-repost", true),
		chromedp.Flag("disable-renderer-backgrounding", true),
		chromedp.Flag("force-color-profile", "srgb"),
		chromedp.Flag("metrics-recording-only", true),
		chromedp.Flag("safebrowsing-disable-auto-update", true),
		chromedp.Flag("enable-automation", true),
		chromedp.Flag("password-store", "basic"),
		chromedp.Flag("use-mock-keychain", true),
		chromedp.WindowSize(1280, 720),
	}

	allocCtx, cancel := chromedp.NewExecAllocator(ctx, opts...)
	defer cancel()

	taskCtx, cancel := chromedp.NewContext(allocCtx, chromedp.WithLogf(func(format string, args ...any) {}))
	defer cancel()

	taskCtx, cancel = context.WithTimeout(taskCtx, 30*time.Second)
	defer cancel()

	var buf []byte
	err := chromedp.Run(taskCtx,
		chromedp.Navigate(targetURL),
		chromedp.Sleep(3*time.Second),
		chromedp.CaptureScreenshot(&buf),
	)
	if err != nil {
		return nil, err
	}

	return buf, nil
}
