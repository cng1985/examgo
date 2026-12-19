package portal

import "go.uber.org/fx"

var Module = fx.Module("portal", fx.Provide(NewRepository, NewResource), fx.Invoke(RegisterRoutes))
