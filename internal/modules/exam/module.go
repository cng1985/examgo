package exam

import "go.uber.org/fx"

var Module = fx.Module("exam", fx.Provide(NewRepository, NewResource), fx.Invoke(RegisterRoutes))
