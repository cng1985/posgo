package webadmin

import (
	"github.com/cng1985/posgo/internal/platform/server"
	"github.com/gin-gonic/gin"
)

func RegisterStatic(engine *gin.Engine) error { return server.Mount(engine, Dist, "/admin/") }
