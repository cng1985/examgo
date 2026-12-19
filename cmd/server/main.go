package main

import (
	"context"
	"examgo/internal/exam"
	"go.uber.org/fx"
	"log"
	"net"
	"net/http"
	"os"
	"time"
)

func main() {
	fx.New(fx.Provide(exam.Open), fx.Invoke(func(l fx.Lifecycle, a *exam.App) {
		addr := os.Getenv("ADDR")
		if addr == "" {
			addr = ":8080"
		}
		s := &http.Server{Handler: a.Router(), ReadHeaderTimeout: 5 * time.Second, ReadTimeout: 15 * time.Second, Addr: addr}
		ctx, cancel := context.WithCancel(context.Background())
		l.Append(fx.Hook{OnStart: func(context.Context) error {
			ln, e := net.Listen("tcp", addr)
			if e != nil {
				return e
			}
			go a.Tick(ctx)
			go func() {
				if err := s.Serve(ln); err != nil && err != http.ErrServerClosed {
					log.Fatal(err)
				}
			}()
			return nil
		}, OnStop: func(c context.Context) error { cancel(); return s.Shutdown(c) }})
	})).Run()
}
