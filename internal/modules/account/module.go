package account

import "go.uber.org/fx"

var Module = fx.Module("account", fx.Provide(NewRepository, NewResource), fx.Invoke(RegisterRoutes))
