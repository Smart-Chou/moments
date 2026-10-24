package main

import (
	"github.com/kingwrcy/moments/handler"
	"github.com/kingwrcy/moments/vo"
	"github.com/labstack/echo/v4"
	"github.com/labstack/echo/v4/middleware"
	"github.com/samber/do/v2"
	echoSwagger "github.com/swaggo/echo-swagger"
)

func setupRouter(injector do.Injector) {
	userHandler := handler.NewUserHandler(injector)
	memoHandler := handler.NewMemoHandler(injector)
	commentHandler := handler.NewCommentHandler(injector)
	likeHandler := handler.NewLikeHandler(injector)
	sycConfigHandler := handler.NewSysConfigHandler(injector)
	fileHandler := handler.NewFileHandler(injector)
	tagHandler := handler.NewTagHandler(injector)
	feedHandler := handler.NewFeedHandler(injector)
	musicHandler := handler.NewMusicHandler(injector)
	messageHandler := handler.NewMessageHandler(injector)
	pageHandler := handler.NewPageHandler(injector)
	e := do.MustInvoke[*echo.Echo](injector)
	cfg := do.MustInvoke[*vo.AppConfig](injector)

	apiGroup := e.Group("/api")
	apiGroup.Use(func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c echo.Context) error {
			c.Response().Header().Set("Cache-Control", "no-store, no-cache, must-revalidate, proxy-revalidate")
			c.Response().Header().Set("Pragma", "no-cache")
			c.Response().Header().Set("Expires", "0")
			return next(c)
		}
	})
	apiGroup.Use(middleware.BodyLimit("200M"))

	userGroup := apiGroup.Group("/user")
	userGroup.POST("/login", userHandler.Login)
	userGroup.POST("/reg", userHandler.Reg)
	userGroup.POST("/sendRegCode", userHandler.SendRegCode)
	userGroup.POST("/sendResetCode", userHandler.SendResetCode)
	userGroup.POST("/resetPassword", userHandler.ResetPassword)
	userGroup.POST("/profile", userHandler.Profile)
	userGroup.POST("/profile/:username", userHandler.ProfileForUser)
	userGroup.POST("/profileById/:id", userHandler.ProfileById)
	userGroup.POST("/saveProfile", userHandler.SaveProfile)

	userGroup.POST("/list", userHandler.UserList)
	userGroup.POST("/loginLog/list", userHandler.LoginLogList)
	userGroup.POST("/loginLog/clear", userHandler.ClearLoginLog)
	userGroup.POST("/update", userHandler.UpdateUser)
	userGroup.POST("/:id", userHandler.DeleteUser)

	memoGroup := apiGroup.Group("/memo")
	memoGroup.POST("/list", memoHandler.ListMemos)
	memoGroup.POST("/save", memoHandler.SaveMemo)
	memoGroup.POST("/remove", memoHandler.RemoveMemo)
	memoGroup.POST("/get", memoHandler.GetMemo)
	memoGroup.POST("/setPinned", memoHandler.SetPinned)
	memoGroup.POST("/getFaviconAndTitle", memoHandler.GetFaviconAndTitle)
	memoGroup.POST("/view", memoHandler.ViewMemo)
	memoGroup.GET("/totalViews", memoHandler.GetTotalViews)
	memoGroup.GET("/viewsTrend", memoHandler.GetViewsTrend)
	memoGroup.GET("/musicList", musicHandler.GetMusicList)

	commentGroup := apiGroup.Group("/comment")
	commentGroup.POST("/add", commentHandler.AddComment)
	commentGroup.POST("/remove", commentHandler.RemoveComment)
	commentGroup.POST("/list", commentHandler.ListComments)
	commentGroup.POST("/pageList", commentHandler.ListPageComments)
	commentGroup.POST("/feature", commentHandler.FeatureComment)
	commentGroup.POST("/update", commentHandler.UpdateComment)

	likeGroup := apiGroup.Group("/like")
	likeGroup.POST("/add", likeHandler.AddLike)
	likeGroup.POST("/remove", likeHandler.RemoveLike)
	likeGroup.POST("/get", likeHandler.GetLike)
	likeGroup.POST("/setGuestId", likeHandler.SetGuestId)

	sycConfigGroup := apiGroup.Group("/sysConfig")
	sycConfigGroup.POST("/save", sycConfigHandler.SaveConfig)
	sycConfigGroup.POST("/get", sycConfigHandler.GetConfig)
	sycConfigGroup.POST("/getFull", sycConfigHandler.GetFullConfig)

	tagGroup := apiGroup.Group("/tag")
	tagGroup.POST("/list", tagHandler.List)
	tagGroup.POST("/rename", tagHandler.RenameTag)
	tagGroup.POST("/delete", tagHandler.DeleteTag)

	fileGroup := apiGroup.Group("/file")
	fileGroup.POST("/exist", fileHandler.Exist)
	fileGroup.POST("/upload", fileHandler.Upload)
	fileGroup.POST("/clean", fileHandler.Clean)
	fileGroup.POST("/s3PreSigned", fileHandler.S3PreSigned)
	fileGroup.POST("/list", fileHandler.List)
	fileGroup.POST("/delete", fileHandler.Delete)
	fileGroup.POST("/recycle/list", fileHandler.RecycleList)
	fileGroup.POST("/recycle/restore", fileHandler.RecycleRestore)
	fileGroup.POST("/recycle/clear", fileHandler.RecycleClear)

	uploadGroup := e.Group("/upload")
	uploadGroup.Use(middleware.StaticWithConfig(middleware.StaticConfig{
		Root:       cfg.UploadDir,
		HTML5:      false,
		IgnoreBase: true,
		Browse:     false,
	}))

	feedGroup := e.Group("/feed")
	feedGroup.GET("", feedHandler.GetFeed)
	feedGroup.GET("/", feedHandler.GetFeed)
	e.GET("/feed.html", feedHandler.GetFeed)
	e.GET("/feed.xml", feedHandler.GetFeed)
	// RSS 可视化样式表（浏览器渲染 /feed 用，阅读器忽略）
	e.GET("/feed.xsl", feedHandler.GetFeedXSL)

	commitHandler, err := handler.NewCommitHandler(injector)
	if err == nil {
		commitGroup := apiGroup.Group("/commit")
		commitGroup.POST("/list", commitHandler.ListCommits)
	}

	friendHandler := handler.NewFriendHandler(injector)
	friendGroup := apiGroup.Group("/friend")
	friendGroup.POST("/list", friendHandler.GetFriendList)
	friendGroup.POST("/add", friendHandler.AddFriend)
	friendGroup.POST("/update", friendHandler.UpdateFriend)
	friendGroup.POST("/delete", friendHandler.DeleteFriend)

	messageGroup := apiGroup.Group("/message")
	messageGroup.GET("/unread", messageHandler.GetUnreadMessages)
	messageGroup.GET("/all", messageHandler.GetAllMessages)
	messageGroup.POST("/read", messageHandler.MarkMessageAsRead)
	messageGroup.POST("/read-all", messageHandler.MarkAllMessagesAsRead)
	messageGroup.DELETE("/delete", messageHandler.DeleteMessage)
	messageGroup.DELETE("/delete-all", messageHandler.DeleteAllMessages)

	pageGroup := apiGroup.Group("/page")
	pageGroup.POST("/list", pageHandler.ListPublicPages)
	pageGroup.POST("/adminList", pageHandler.ListPages)
	pageGroup.POST("/get", pageHandler.GetPage)
	pageGroup.POST("/getDetail", pageHandler.GetPageDetail)
	pageGroup.POST("/save", pageHandler.SavePage)
	pageGroup.POST("/delete", pageHandler.DeletePage)

	projectHandler := handler.NewProjectHandler(injector)
	projectGroup := apiGroup.Group("/project")
	projectGroup.POST("/list", projectHandler.ListProjects)
	projectGroup.POST("/save", projectHandler.SaveProject)
	projectGroup.POST("/delete", projectHandler.DeleteProject)

	if cfg.EnableSwagger {
		e.GET("/swagger/*", echoSwagger.WrapHandler)
	}

}
