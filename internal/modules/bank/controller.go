package bank

import "examgo/internal/platform/routing"

func RegisterRoutes(g *routing.Groups, r *Resource) {
	g.Admin.POST("/question", routing.Handle(r.Question))
	g.Admin.POST("/paper", routing.Handle(r.Paper))
	g.Admin.POST("/deleteQuestion", routing.Handle(r.DeleteQuestion))
	g.Admin.POST("/deletePaper", routing.Handle(r.DeletePaper))
}
