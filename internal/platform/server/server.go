package server

import (
	"context"
	"errors"
	"examgo/internal/platform/config"
	"examgo/internal/platform/middleware"
	"github.com/gin-gonic/gin"
	"go.uber.org/fx"
	"gorm.io/gorm"
	"log/slog"
	"net"
	"net/http"
	"sync/atomic"
	"time"
)

func Engine(cfg config.Config) (*gin.Engine, error) {
	gin.SetMode(gin.ReleaseMode)
	g := gin.New()
	if e := g.SetTrustedProxies(cfg.Server.Trusted); e != nil {
		return nil, e
	}
	g.Use(middleware.Headers)
	return g, nil
}
func Listen(l fx.Lifecycle, stop fx.Shutdowner, g *gin.Engine, db *gorm.DB, cfg config.Config) error {
	var ready atomic.Bool
	pool, e := db.DB()
	if e != nil {
		return e
	}
	g.GET("/health/live", func(c *gin.Context) { c.Status(200) })
	g.GET("/health/ready", func(c *gin.Context) {
		ctx, cancel := context.WithTimeout(c.Request.Context(), time.Second)
		defer cancel()
		if !ready.Load() || pool.PingContext(ctx) != nil {
			c.Status(503)
			return
		}
		c.Status(200)
	})
	s := http.Server{Handler: g, ReadHeaderTimeout: cfg.Server.ReadHeader, MaxHeaderBytes: cfg.Server.MaxHeader, ReadTimeout: cfg.Server.Timeout, WriteTimeout: cfg.Server.Timeout + time.Second, IdleTimeout: cfg.Server.Idle}
	l.Append(fx.Hook{OnStart: func(context.Context) error {
		ln, e := net.Listen("tcp", cfg.Server.Addr)
		if e != nil {
			return e
		}
		go func() {
			if err := s.Serve(ln); err != nil && !errors.Is(err, http.ErrServerClosed) {
				ready.Store(false)
				slog.Error("HTTP listener failed")
				stop.Shutdown(fx.ExitCode(1))
			}
		}()
		ready.Store(true)
		return nil
	}, OnStop: func(ctx context.Context) error { ready.Store(false); return s.Shutdown(ctx) }})
	return nil
}
