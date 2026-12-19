package app

import (
	"examgo/internal/modules"
	"examgo/internal/platform/auth"
	"examgo/internal/platform/database"
	"examgo/internal/platform/routing"
	"examgo/internal/platform/server"
	"examgo/web"
	webadmin "examgo/web-admin"
	"go.uber.org/fx"
)

var Module = fx.Options(fx.Provide(database.Provide, server.Engine, auth.New, routing.New), fx.Invoke(Bootstrap), modules.Module, web.Module, webadmin.Module, fx.Invoke(server.Listen))
