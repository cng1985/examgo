package account

import (
	"examgo/internal/platform/config"
	fault "examgo/internal/platform/errors"
	"examgo/internal/platform/middleware"
	"examgo/internal/platform/response"
	"examgo/internal/platform/routing"
	"github.com/gin-gonic/gin"
	"net/http"
)

func RegisterRoutes(g *routing.Groups, a *Resource, cfg config.Config) {
	for admin, group := range map[bool]*gin.RouterGroup{false: g.Public, true: g.PublicAdmin} {
		cookie := middleware.Cookie(admin)
		group.POST("/info", func(c *gin.Context) { response.SuccessResponse(c, response.OK(InfoResponse{cfg.Demo})) })
		group.POST("/login", middleware.LoginLimit(), func(c *gin.Context) {
			var x LoginRequest
			if c.ShouldBindJSON(&x) != nil {
				response.HandleError(c, fault.Invalid("登录参数错误"))
				return
			}
			x.Admin = admin
			out, e := a.Login(c.Request.Context(), &x)
			if e != nil {
				response.HandleError(c, e)
				return
			}
			old, _ := c.Cookie(cookie)
			a.s.Remove(old)
			c.SetSameSite(http.SameSiteStrictMode)
			c.SetCookie(cookie, out.Data.Token, int(cfg.Auth.TTL.Seconds()), "/", "", c.Request.TLS != nil || cfg.Profile == "pro", true)
			response.SuccessResponse(c, out)
		})
		group.POST("/logout", func(c *gin.Context) {
			old, _ := c.Cookie(cookie)
			a.s.Remove(old)
			c.SetCookie(cookie, "", -1, "/", "", false, true)
			response.SuccessResponse(c, response.OK(true))
		})
	}
	registerAdmin(g, a)
}
