package main

import (
	"context"
	"github.com/cng1985/posgo/internal/retail"
	"go.uber.org/fx"
	"net"
	"net/http"
	"os"
	"time"
)

func open() (*retail.Repository, error) {
	demo := os.Getenv("POS_DEMO") == "1"
	path := "posgo.db"
	if demo {
		path = "demo.db"
	}
	return retail.Open(path, os.Getenv("POS_ADMIN_PASSWORD"), demo)
}
func run(l fx.Lifecycle, r *retail.Repository) {
	addr := os.Getenv("POS_ADDR")
	if addr == "" {
		addr = "127.0.0.1:8080"
	}
	srv := &http.Server{Addr: addr, Handler: r.Router(), ReadHeaderTimeout: 5 * time.Second, ReadTimeout: 20 * time.Second, WriteTimeout: 30 * time.Second}
	l.Append(fx.Hook{OnStart: func(context.Context) error {
		ln, e := net.Listen("tcp", addr)
		if e != nil {
			return e
		}
		go srv.Serve(ln)
		return nil
	}, OnStop: func(ctx context.Context) error { return srv.Shutdown(ctx) }})
}
func main() { fx.New(fx.Provide(open), fx.Invoke(run)).Run() }
