package server

import (
	"github.com/cng1985/posgo/internal/platform/response"
	"github.com/gin-gonic/gin"
	"io/fs"
	"net/http"
	"path"
	"strings"
)

func Mount(g *gin.Engine, dist fs.FS, prefix string) error {
	root, e := fs.Sub(dist, "dist")
	if e != nil {
		return e
	}
	index, e := fs.ReadFile(root, "index.html")
	if e != nil {
		return e
	}
	landing := func(c *gin.Context) { c.Data(200, "text/html; charset=utf-8", index) }
	g.GET(prefix, landing)
	g.HEAD(prefix, landing)
	if prefix == "/admin/" {
		g.GET("/admin", func(c *gin.Context) { c.Redirect(308, "/admin/") })
	}
	return fs.WalkDir(root, ".", func(name string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if entry.IsDir() || name == "index.html" || strings.HasPrefix(name, ".") {
			return nil
		}
		g.StaticFileFS(prefix+name, name, http.FS(root))
		return nil
	})
}
func Fallback(g *gin.Engine) {
	g.NoRoute(func(c *gin.Context) {
		p := c.Request.URL.Path
		if p == "/api" || strings.HasPrefix(p, "/api/") {
			response.Fail(c, 404, "接口不存在")
			return
		}
		if c.Request.Method != "GET" || !strings.Contains(c.GetHeader("Accept"), "text/html") || path.Ext(p) != "" || strings.HasPrefix(p, "/health") || strings.HasPrefix(p, "/assets/") || strings.HasPrefix(p, "/admin/assets/") || strings.HasPrefix(p, "/download") {
			c.Status(404)
			return
		}
		if strings.HasPrefix(p, "/admin/") {
			c.Request.URL.Path = "/admin/"
		} else {
			c.Request.URL.Path = "/"
		}
		g.HandleContext(c)
	})
	g.NoMethod(func(c *gin.Context) { response.Fail(c, 405, "方法不允许") })
}
