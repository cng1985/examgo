package routing

import (
	"context"
	"examgo/internal/platform/auth"
	"examgo/internal/platform/config"
	fault "examgo/internal/platform/errors"
	"examgo/internal/platform/middleware"
	"examgo/internal/platform/response"
	"github.com/gin-gonic/gin"
)

type Groups struct{ Public, PublicAdmin, Student, Admin *gin.RouterGroup }

func New(g *gin.Engine, s *auth.Store, cfg config.Config) *Groups {
	public := g.Group("/api", middleware.JSON(cfg))
	admin := public.Group("/admin")
	return &Groups{public, admin, public.Group("", middleware.Require(s, false)), admin.Group("", middleware.Require(s, true))}
}
func Handle[X, Y any](fn func(context.Context, *X) (response.Response[Y], error)) gin.HandlerFunc {
	return func(c *gin.Context) {
		var x X
		if c.ShouldBindJSON(&x) != nil {
			response.HandleError(c, fault.Invalid("参数错误"))
			return
		}
		out, e := fn(c.Request.Context(), &x)
		if e != nil {
			response.HandleError(c, e)
			return
		}
		response.SuccessResponse(c, out)
	}
}
