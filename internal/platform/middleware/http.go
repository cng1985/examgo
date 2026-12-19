package middleware

import (
	"context"
	"errors"
	"examgo/internal/platform/auth"
	"examgo/internal/platform/config"
	"examgo/internal/platform/domain"
	fault "examgo/internal/platform/errors"
	"examgo/internal/platform/response"
	"github.com/gin-gonic/gin"
	"net/http"
	"sync"
	"time"
)

func Headers(c *gin.Context) {
	id := auth.Token()
	c.Header("X-Request-ID", id)
	c.Header("X-Content-Type-Options", "nosniff")
	c.Header("X-Frame-Options", "DENY")
	c.Request = c.Request.WithContext(domain.With(c.Request.Context(), domain.Scope{RequestID: id}))
	defer func() {
		if recover() != nil {
			response.HandleError(c, errors.New("request panic"))
		}
	}()
	c.Next()
}
func JSON(cfg config.Config) gin.HandlerFunc {
	return func(c *gin.Context) {
		ctx, cancel := context.WithTimeout(c.Request.Context(), cfg.Server.Timeout)
		defer cancel()
		c.Request = c.Request.WithContext(ctx)
		if c.ContentType() != "application/json" || c.GetHeader("Sec-Fetch-Site") == "cross-site" {
			response.HandleError(c, fault.Invalid("请求格式错误"))
			return
		}
		c.Header("Cache-Control", "no-store")
		c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, cfg.Server.MaxBody)
		c.Next()
	}
}
func Cookie(admin bool) string {
	if admin {
		return "exam_admin"
	}
	return "exam"
}
func Require(s *auth.Store, admin bool) gin.HandlerFunc {
	return func(c *gin.Context) {
		k, _ := c.Cookie(Cookie(admin))
		uid := s.Lookup(k, admin)
		if uid == 0 {
			response.HandleError(c, fault.Unauthorized)
			return
		}
		ctx := c.Request.Context()
		scope := domain.Current(ctx)
		scope.ActorID = uid
		scope.Admin = admin
		c.Request = c.Request.WithContext(domain.With(ctx, scope))
		c.Next()
	}
}
func LoginLimit() gin.HandlerFunc {
	var mu sync.Mutex
	hits := map[string]int{}
	until := time.Now().Add(time.Minute)
	return func(c *gin.Context) {
		mu.Lock()
		if time.Now().After(until) {
			clear(hits)
			until = time.Now().Add(time.Minute)
		}
		ip := c.ClientIP()
		if len(hits) >= 4096 {
			ip = "overflow"
		}
		hits[ip]++
		n := hits[ip]
		mu.Unlock()
		if n > 30 {
			response.HandleError(c, &fault.Public{Code: 429, Msg: "登录过于频繁"})
			return
		}
		c.Next()
	}
}
