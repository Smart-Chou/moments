package middleware

import (
	"errors"
	"strings"

	"github.com/golang-jwt/jwt/v5"
	model "github.com/kingwrcy/moments/db"
	"github.com/kingwrcy/moments/handler"
	"github.com/kingwrcy/moments/vo"
	"github.com/labstack/echo/v4"
	"github.com/samber/do/v2"
	"gorm.io/gorm"
)

func Auth(injector do.Injector) echo.MiddlewareFunc {
	cfg := do.MustInvoke[*vo.AppConfig](injector)
	db := do.MustInvoke[*gorm.DB](injector)
	//zlog := do.MustInvoke[zerolog.Logger](injector)
	ignores := []string{
		"/api/user/reg",
		"/api/user/login",
		"/api/user/sendRegCode",
		"/api/user/sendResetCode",
		"/api/user/resetPassword",
		"/api/memo/list",
		"/api/user/profile",
		"/api/user/profileById/",
		"/api/sysConfig/get",
		"/api/comment/add",
		"/api/comment/pageList",
		"/api/memo/get",
		"/api/memo/view",
		"/api/friend/list",
		"/api/project/list",
		"/api/like/add",
		"/api/like/get",
		"/api/like/setGuestId",
		"/api/page/get",
		"/api/page/list",
		"/api/memo/musicList",
	}

	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c echo.Context) error {
			if !strings.HasPrefix(c.Request().URL.Path, "/api") {
				return next(c)
			}
			tokenStr := c.Request().Header.Get("x-api-token")
			cc := handler.CustomContext{Context: c}
			//zlog.Info().Msgf("token :%s", tokenStr)
			if tokenStr != "" {
				token, err := jwt.Parse(tokenStr, func(token *jwt.Token) (any, error) {
					// 校验签名算法，防止算法混淆攻击
					if token.Method.Alg() != jwt.SigningMethodHS256.Alg() {
						return nil, errors.New("无效的签名算法")
					}
					return []byte(cfg.JwtKey), nil
				})

				if err != nil || !token.Valid {
					return handler.FailResp(c, handler.TokenInvalid)
				}

				claims := token.Claims.(jwt.MapClaims)
				//zlog.Info().Msgf("user id :%v", claims["userId"])

				var user model.User
				if err := db.Select("username", "nickname", "slogan", "id", "avatarUrl", "coverUrl", "email").First(&user, claims["userId"]).Error; err != nil {
					// Token 签名合法但用户已不存在（注销/被删），拒绝以幽灵身份通过
					return handler.FailResp(c, handler.TokenInvalid)
				}
				cc.SetUser(&user)
				return next(cc)
			} else {
				path := c.Request().URL.Path
				for _, url := range ignores {
					if path == url {
						return next(cc)
					}
				}
			if strings.HasPrefix(path, "/upload") || strings.HasPrefix(path, "/api/user/profile/") || strings.HasPrefix(path, "/api/user/profileById/") {
				return next(cc)
			}
				return handler.FailResp(c, handler.TokenMissing)
			}
		}
	}
}
