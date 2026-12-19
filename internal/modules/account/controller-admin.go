package account

import "examgo/internal/platform/routing"

func registerAdmin(g *routing.Groups, a *Resource) { g.Admin.POST("/user", routing.Handle(a.Save)) }
