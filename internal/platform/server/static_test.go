package server

import (
	"github.com/gin-gonic/gin"
	"net/http/httptest"
	"testing"
	"testing/fstest"
)

func TestNavigation(t *testing.T) {
	g := gin.New()
	g.HandleMethodNotAllowed = true
	for _, p := range []string{"/", "/admin/"} {
		if e := Mount(g, fstest.MapFS{"dist/index.html": &fstest.MapFile{Data: []byte(p)}}, p); e != nil {
			t.Fatal(e)
		}
	}
	Fallback(g)
	for _, tc := range []struct {
		method, path string
		code         int
		body         string
	}{{"GET", "/orders", 200, "/"}, {"GET", "/admin/login", 200, "/admin/"}, {"GET", "/administrator", 200, "/"}, {"GET", "/api", 404, ""}, {"GET", "/api/not-found", 404, ""}, {"GET", "/admin/assets/a.js", 404, ""}, {"GET", "/health/no", 404, ""}, {"POST", "/orders", 404, ""}, {"POST", "/", 405, ""}} {
		w := httptest.NewRecorder()
		r := httptest.NewRequest(tc.method, tc.path, nil)
		r.Header.Set("Accept", "text/html")
		g.ServeHTTP(w, r)
		if w.Code != tc.code || tc.body != "" && w.Body.String() != tc.body {
			t.Fatal(tc, w.Code, w.Body.String())
		}
	}
}
