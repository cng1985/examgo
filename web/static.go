package web

import (
	"examgo/internal/platform/server"
	"github.com/gin-gonic/gin"
)

func RegisterStatic(g *gin.Engine) error {
	return server.Static(g, Dist, "/", []string{"", "practice", "scores", "exams"})
}
