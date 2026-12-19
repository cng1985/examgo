package bank

import "go.uber.org/fx"

var Module = fx.Module("bank", fx.Provide(NewRepository, NewResource), fx.Invoke(RegisterRoutes))
