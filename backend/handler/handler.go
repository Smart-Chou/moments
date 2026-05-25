package handler

import (
	"time"

	"github.com/kingwrcy/moments/db"
	"github.com/kingwrcy/moments/vo"
	"github.com/labstack/echo/v4"
	"github.com/rs/zerolog"
	"github.com/samber/do/v2"
	"gorm.io/gorm"
)

type BizError = int
type h = map[string]any

const (
	SUCCESS      BizError = 0
	Fail         BizError = 1
	ParamError   BizError = 2
	TokenInvalid BizError = 3
	TokenMissing BizError = 4
	NotFound     BizError = 5
	NoPermission BizError = 6
	InternalErr  BizError = 7
)

var errorMessageMap = map[BizError]string{
	SUCCESS:      "成功",
	Fail:         "失败",
	ParamError:   "参数错误",
	TokenInvalid: "Token无效",
	TokenMissing: "Token缺失",
	NotFound:     "资源不存在",
	NoPermission: "无权限访问",
	InternalErr:  "服务器内部错误",
}

type BaseHandler struct {
	injector do.Injector
	cfg      *vo.AppConfig
	db       *gorm.DB
	log      zerolog.Logger
}

func NewBaseHandler(injector do.Injector) (BaseHandler, error) {
	return BaseHandler{
		injector: injector,
		cfg:      do.MustInvoke[*vo.AppConfig](injector),
		db:       do.MustInvoke[*gorm.DB](injector),
		log:      do.MustInvoke[zerolog.Logger](injector),
	}, nil
}

type Resp[T any] struct {
	Code    BizError `json:"code"`
	Message string   `json:"message,omitempty"`
	Data    T        `json:"data,omitempty"`
}

func SuccessResp[T any](c echo.Context, data T) error {
	resp := Resp[T]{
		Code:    SUCCESS,
		Message: "",
		Data:    data,
	}
	return c.JSON(200, resp)
}

func FailResp(c echo.Context, code BizError) error {
	resp := Resp[any]{
		Code:    code,
		Message: errorMessageMap[code],
		Data:    nil,
	}
	return c.JSON(200, resp)
}

func FailRespWithMsg(c echo.Context, code BizError, message string) error {
	resp := Resp[any]{
		Code:    code,
		Message: message,
		Data:    nil,
	}
	return c.JSON(200, resp)
}

type CustomContext struct {
	echo.Context
	current *db.User
}

func (c *CustomContext) SetUser(user *db.User) {
	c.current = user
}
func (c *CustomContext) CurrentUser() *db.User {
	return c.current
}

func (bh BaseHandler) LogAction(c echo.Context, user *db.User, action, module, description, status string) {
	ip := c.RealIP()
	userAgent := c.Request().Header.Get("User-Agent")
	now := time.Now()

	logEntry := db.Log{
		Ip:          ip,
		UserAgent:   userAgent,
		Action:      action,
		Module:      module,
		Description: description,
		Status:      status,
		CreatedAt:   &now,
	}

	if user != nil {
		logEntry.UserId = user.Id
		logEntry.Username = user.Username
		logEntry.AvatarUrl = user.AvatarUrl
	} else {
		logEntry.Username = "anonymous"
	}

	bh.db.Create(&logEntry)
}
