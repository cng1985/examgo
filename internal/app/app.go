package app

import (
	"examgo/internal/platform/config"
	"examgo/internal/platform/logging"
	"fmt"
	"go.uber.org/fx"
	"log/slog"
	"os"
)

var Version = "dev"
var Commit = "unknown"
var Built = "unknown"

func Run() {
	if len(os.Args) == 2 && os.Args[1] == "--version" {
		fmt.Println("examgo", Version, Commit, Built)
		return
	}
	cfg, e := config.Load(os.Args[1:])
	if e != nil {
		slog.Error("configuration failed", "error", e)
		os.Exit(1)
	}
	logging.Init(cfg)
	fx.New(fx.Supply(cfg), fx.StopTimeout(cfg.Server.Shutdown), Module).Run()
}
