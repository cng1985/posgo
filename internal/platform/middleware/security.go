package middleware

import (
	"context"
	"crypto/rand"
	"github.com/cng1985/posgo/internal/platform/config"
	"github.com/cng1985/posgo/internal/platform/domain"
	"github.com/cng1985/posgo/internal/platform/response"
	"github.com/gin-gonic/gin"
	"net/http"
	"sync"
	"time"
)

func Security(cfg *config.Config) gin.HandlerFunc {
	return func(c *gin.Context) {
		id := rand.Text()
		c.Header("X-Request-ID", id)
		c.Header("X-Content-Type-Options", "nosniff")
		c.Header("X-Frame-Options", "DENY")
		c.Header("Referrer-Policy", "same-origin")
		defer func() {
			if recover() != nil && !c.Writer.Written() {
				response.Internal(c)
			}
		}()
		if c.Request.Method == "OPTIONS" {
			c.AbortWithStatus(204)
			return
		}
		ctx, cancel := context.WithTimeout(domain.With(c.Request.Context(), domain.Scope{RequestID: id}), cfg.Server.Timeout)
		defer cancel()
		c.Request = c.Request.WithContext(ctx)
		if c.Request.Method == "POST" {
			c.Header("Cache-Control", "no-store")
			if c.GetHeader("Sec-Fetch-Site") == "cross-site" {
				response.Fail(c, 403, "禁止跨站提交")
				return
			}
			c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, cfg.Server.Max)
			if c.Request.ContentLength > cfg.Server.Max {
				response.Fail(c, 413, "请求过大")
				return
			}
		}
		c.Next()
	}
}
func LoginLimit() gin.HandlerFunc {
	var mu sync.Mutex
	counts := map[string]int{}
	next := time.Now().Add(time.Minute)
	return func(c *gin.Context) {
		mu.Lock()
		if time.Now().After(next) {
			clear(counts)
			next = time.Now().Add(time.Minute)
		}
		ip := c.ClientIP()
		if len(counts) >= 4096 && counts[ip] == 0 {
			ip = "overflow"
		}
		counts[ip]++
		n := counts[ip]
		mu.Unlock()
		if n > 20 {
			response.Fail(c, 429, "登录请求过多")
			return
		}
		c.Next()
	}
}
