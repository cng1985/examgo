package exam

import "examgo/internal/platform/routing"

func registerAdmin(g *routing.Groups, r *Resource) {
	g.Admin.POST("/mark", routing.Handle(r.Mark))
	g.Admin.POST("/ai", routing.Handle(r.Review))
	g.Admin.POST("/config", routing.Handle(r.Configure))
}
