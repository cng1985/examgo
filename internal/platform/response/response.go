package response

import (
	"errors"
	fault "examgo/internal/platform/errors"
	"github.com/gin-gonic/gin"
	"log/slog"
)

type Response[T any] struct {
	Code int    `json:"code"`
	Msg  string `json:"msg"`
	Data T      `json:"data,omitempty"`
}
type PageResponse[T any] struct {
	Code     int    `json:"code"`
	Msg      string `json:"msg"`
	Data     []T    `json:"data"`
	Total    int64  `json:"total"`
	Page     int    `json:"page"`
	PageSize int    `json:"page_size"`
}

func OK[T any](v T) Response[T]                            { return Response[T]{200, "success", v} }
func SuccessResponse[T any](c *gin.Context, v Response[T]) { c.JSON(200, v) }
func SuccessPage[T any](c *gin.Context, v PageResponse[T]) {
	if v.Data == nil {
		v.Data = []T{}
	}
	c.JSON(200, v)
}
func HandleError(c *gin.Context, err error) {
	var p *fault.Public
	if !errors.As(err, &p) {
		slog.Error("request failed", "path", c.FullPath(), "request", c.Writer.Header().Get("X-Request-ID"))
		p = &fault.Public{Code: 500, Msg: "服务异常，请稍后重试"}
	}
	c.AbortWithStatusJSON(200, Response[any]{Code: p.Code, Msg: p.Msg})
}
