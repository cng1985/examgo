package portal

import (
	"context"
	fault "examgo/internal/platform/errors"
	"examgo/internal/platform/response"
	"examgo/internal/platform/routing"
	"github.com/gin-gonic/gin"
)

func registerAdmin(g *routing.Groups, r *Resource) {
	g.Admin.POST("/paper/search", search(r.repo.Papers))
	g.Admin.POST("/question/search", search(r.repo.Questions))
	g.Admin.POST("/user/search", search(r.repo.Students))
	g.Admin.POST("/mark/search", search(r.repo.Grades))
}
func search[T any](fn func(context.Context, *AdminSearch) (response.PageResponse[T], error)) gin.HandlerFunc {
	return func(c *gin.Context) {
		var x AdminSearch
		if c.ShouldBindJSON(&x) != nil {
			response.HandleError(c, fault.Invalid("分页参数错误"))
			return
		}
		page, e := fn(c.Request.Context(), &x)
		if e != nil {
			response.HandleError(c, e)
			return
		}
		response.SuccessPage(c, page)
	}
}
