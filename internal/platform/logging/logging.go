package logging

import (
	"examgo/internal/platform/config"
	"log/slog"
	"os"
)

func Init(c config.Config) {
	var level slog.Level
	level.UnmarshalText([]byte(c.Logging.Level))
	opts := &slog.HandlerOptions{Level: level}
	var h slog.Handler = slog.NewJSONHandler(os.Stderr, opts)
	if c.Logging.Format == "text" {
		h = slog.NewTextHandler(os.Stderr, opts)
	}
	slog.SetDefault(slog.New(h).With("app", c.App.Name))
	slog.Info("starting examgo", "profile", c.Profile, "driver", c.Database.Driver, "data_dir", c.DataDir)
}
