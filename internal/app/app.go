package app

import (
	"fmt"
	"github.com/cng1985/posgo/internal/platform/config"
	"github.com/gin-gonic/gin"
	"go.uber.org/fx"
	"log/slog"
	"os"
	"time"
)

var Version = "dev"
var Commit = "unknown"
var Built = "unknown"

func Run() {
	args := os.Args[1:]
	if len(args) == 1 && args[0] == "--version" {
		fmt.Println("posgo", Version, Commit, Built)
		return
	}
	change := len(args) > 0 && args[0] == "--reset-admin"
	if change {
		args = args[1:]
	}
	cfg, e := config.Load(args)
	if e != nil {
		slog.Error("configuration", "error", e)
		os.Exit(1)
	}
	var level slog.Level
	_ = level.UnmarshalText([]byte(cfg.Logging.Level))
	opts := &slog.HandlerOptions{Level: level}
	var h slog.Handler = slog.NewJSONHandler(os.Stderr, opts)
	if cfg.Logging.Format == "text" {
		h = slog.NewTextHandler(os.Stderr, opts)
	}
	slog.SetDefault(slog.New(h))
	if change {
		if reset(cfg) != nil {
			slog.Error("administrator reset failed")
			os.Exit(1)
		}
		return
	}
	gin.SetMode(gin.ReleaseMode)
	fx.New(fx.Supply(cfg), Module, fx.StartTimeout(125*time.Second), fx.StopTimeout(cfg.Server.Shutdown)).Run()
}
