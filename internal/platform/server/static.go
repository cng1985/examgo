package server

import (
	"github.com/gin-gonic/gin"
	"io/fs"
	"net/http"
	"strings"
)

func Static(g *gin.Engine, files fs.FS, base string, pages []string) error {
	index, e := fs.ReadFile(files, "dist/index.html")
	if e != nil {
		return e
	}
	assets, e := fs.Sub(files, "dist/assets")
	if e != nil {
		return e
	}
	g.StaticFS(base+"assets", http.FS(assets))
	for _, p := range pages {
		g.GET(base+p, func(c *gin.Context) {
			c.Header("Cache-Control", "no-cache")
			c.Data(200, "text/html; charset=utf-8", index)
		})
	}
	if base == "/" {
		g.StaticFileFS("/books.png", "dist/books.png", http.FS(files))
	} else {
		for _, alias := range []string{strings.TrimSuffix(base, "/"), "/web-admin", "/web-admin/"} {
			g.GET(alias, func(c *gin.Context) { c.Redirect(302, base) })
		}
	}
	return nil
}
