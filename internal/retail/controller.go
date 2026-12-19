package retail

import (
	"crypto/rand"
	"errors"
	"github.com/gin-gonic/gin"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
	"net/http"
	"strings"
	"time"
)

type Response struct {
	Code int    `json:"code"`
	Msg  string `json:"msg"`
	Data any    `json:"data,omitempty"`
}

func (r *Repository) Router() *gin.Engine {
	g := gin.New()
	g.Use(gin.Recovery())
	g.GET("/health", func(c *gin.Context) {
		sql, _ := r.DB.DB()
		if sql.Ping() != nil {
			c.Status(503)
			return
		}
		c.String(200, "ok")
	})
	g.StaticFile("/", "web/dist/index.html")
	g.Static("/assets", "web/dist/assets")
	g.StaticFile("/catalog.png", "web/dist/catalog.png")
	g.Static("/admin", "web-admin/dist")
	g.POST("/api/:action", r.handle)
	g.POST("/api/admin/:action", r.handle)
	return g
}
func (r *Repository) handle(c *gin.Context) {
	c.Header("Cache-Control", "no-store")
	fail := func(code int, msg string) { c.JSON(code, Response{code, msg, nil}) }
	ok := func(data any) { c.JSON(200, Response{200, "success", data}) }
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, 256<<10)
	var x Request
	if c.ContentType() != "application/json" || c.ShouldBindJSON(&x) != nil {
		fail(400, "请求格式错误")
		return
	}
	x.Name = strings.TrimSpace(x.Name)
	x.Note = strings.TrimSpace(x.Note)
	op := c.Param("action")
	adminPath := strings.HasPrefix(c.Request.URL.Path, "/api/admin/")
	cookie := "posgo"
	if adminPath {
		cookie += "Admin"
	}
	token, _ := c.Cookie(cookie)
	if op == "session" {
		var n int64
		r.DB.Model(&Session{}).Where("token = ? AND expires > ?", token, time.Now()).Count(&n)
		ok(gin.H{"Demo": r.Demo, "Signed": n > 0})
		return
	}
	c.SetSameSite(http.SameSiteStrictMode)
	var u User
	if op == "login" || op == "demo" && r.Demo {
		if op == "demo" {
			x.Name = "小林"
			if adminPath {
				x.Name = "admin"
			}
			x.Password = "demo-shop"
		}
		if r.DB.Where("name = ? AND disabled = ?", x.Name, false).First(&u).Error != nil || bcrypt.CompareHashAndPassword([]byte(u.Hash), []byte(x.Password)) != nil {
			fail(401, "账号或密码错误，或账号已停用")
			return
		}
		if adminPath && !u.Admin {
			fail(403, "请用管理员账号登录")
			return
		}
		s := Session{rand.Text(), u.ID, time.Now().Add(12 * time.Hour)}
		if r.DB.Create(&s).Error != nil {
			fail(500, "会话建立失败")
			return
		}
		r.DB.Where("token = ? OR expires < ?", token, time.Now()).Delete(&Session{})
		c.SetCookie(cookie, s.Token, 43200, "/", "", c.Request.TLS != nil, true)
		ok(u)
		return
	}
	if op == "logout" {
		r.DB.Where("token = ?", token).Delete(&Session{})
		c.SetCookie(cookie, "", -1, "/", "", false, true)
		ok(nil)
		return
	}
	if token == "" || r.DB.Joins("JOIN sessions ON sessions.user_id = users.id").Where("token = ? AND expires > ? AND disabled = ?", token, time.Now(), false).First(&u).Error != nil {
		c.JSON(401, Response{401, "请登录", gin.H{"Demo": r.Demo}})
		return
	}

	if adminPath && !u.Admin {
		fail(403, "请用管理员账号登录")
		return
	}
	if op == "history" && adminPath {
		var rows []Movement
		if err := r.DB.Where("sku = ?", x.ID).Order("id desc").Limit(500).Find(&rows).Error; err != nil {
			fail(500, "读取库存流水失败")
			return
		}
		ok(rows)
		return
	}
	if op == "state" {
		s, err := r.state(u)
		if err != nil {
			fail(500, "读取失败")
			return
		}
		ok(s)
		return
	}
	if !adminPath && (op == "product" || op == "stock" || op == "toggle" || op == "user") {
		fail(403, "仅管理端可操作")
		return
	}
	id, err := r.write(u, op, x)
	if errors.Is(err, gorm.ErrDuplicatedKey) {
		fail(409, "条码、商品规格、手机号或用户名已存在")
		return
	}
	if err != nil {
		fail(400, err.Error())
		return
	}
	ok(id)
}
