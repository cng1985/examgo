package bank

import "examgo/internal/platform/routing"

func RegisterRoutes(g *routing.Groups, r *Resource) {
	g.Admin.POST("/subject", routing.Handle(r.Subject))
	g.Admin.POST("/deleteSubject", routing.Handle(r.DeleteSubject))
	g.Admin.POST("/question/generate", routing.Handle(r.Generate))
	g.Admin.POST("/question/import", routing.Handle(r.Import))
	g.Admin.POST("/question", routing.Handle(r.Question))
	g.Admin.POST("/paper", routing.Handle(r.Paper))
	g.Admin.POST("/deleteQuestion", routing.Handle(r.DeleteQuestion))
	g.Admin.POST("/deletePaper", routing.Handle(r.DeletePaper))
}
