package portal

import "examgo/internal/platform/routing"

func RegisterRoutes(g *routing.Groups, r *Resource) {
	g.Student.POST("/state", routing.Handle(r.State))
	g.Admin.POST("/state", routing.Handle(r.State))
	registerAdmin(g, r)
}
