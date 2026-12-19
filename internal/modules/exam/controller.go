package exam

import "examgo/internal/platform/routing"

func RegisterRoutes(g *routing.Groups, r *Resource) {
	g.Student.POST("/start", routing.Handle(r.Start))
	g.Student.POST("/save", routing.Handle(r.Save))
	g.Student.POST("/submit", routing.Handle(r.Submit))
	g.Student.POST("/practice", routing.Handle(r.Practice))
	registerAdmin(g, r)
}
