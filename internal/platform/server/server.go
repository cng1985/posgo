package server

import (
	"context"
	"errors"
	"github.com/cng1985/posgo/internal/platform/config"
	"github.com/cng1985/posgo/internal/platform/middleware"
	"github.com/gin-gonic/gin"
	"go.uber.org/fx"
	"gorm.io/gorm"
	"log/slog"
	"net"
	"net/http"
	"strconv"
	"sync/atomic"
	"time"
)

func Engine(c *config.Config) (*gin.Engine, error) {
	g := gin.New()
	g.HandleMethodNotAllowed = true
	if err := g.SetTrustedProxies(c.Server.Proxies); err != nil {
		return nil, err
	}
	g.Use(middleware.Security(c))
	return g, nil
}
func Start(lc fx.Lifecycle, shutdown fx.Shutdowner, g *gin.Engine, db *gorm.DB, c *config.Config) error {
	cfg := c.Server
	sql, e := db.DB()
	if e != nil {
		return e
	}
	var ready atomic.Bool
	check := func(g *gin.Context) {
		ctx, cancel := context.WithTimeout(g.Request.Context(), time.Second)
		defer cancel()
		if !ready.Load() || sql.PingContext(ctx) != nil {
			g.Status(503)
			return
		}
		g.String(200, "ok")
	}
	g.GET("/health", check)
	g.GET("/health/ready", check)
	g.GET("/health/live", func(c *gin.Context) { c.String(200, "ok") })
	Fallback(g)
	srv := &http.Server{Addr: net.JoinHostPort(cfg.Host, strconv.Itoa(cfg.Port)), Handler: g, ReadHeaderTimeout: cfg.Header, ReadTimeout: cfg.Timeout, WriteTimeout: cfg.Timeout + time.Second, IdleTimeout: cfg.Idle, MaxHeaderBytes: cfg.HeadMax}
	lc.Append(fx.Hook{OnStart: func(context.Context) error {
		ln, e := net.Listen("tcp", srv.Addr)
		if e != nil {
			return e
		}
		ready.Store(true)
		go func() {
			if e := srv.Serve(ln); e != nil && !errors.Is(e, http.ErrServerClosed) {
				ready.Store(false)
				slog.Error("HTTP server terminated")
				shutdown.Shutdown(fx.ExitCode(1))
			}
		}()
		return nil
	}, OnStop: func(ctx context.Context) error {
		ready.Store(false)
		if err := srv.Shutdown(ctx); err != nil {
			srv.Close()
			return err
		}
		return nil
	}})
	return nil
}
