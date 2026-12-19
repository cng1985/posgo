package identity

import (
	"context"
	"crypto/rand"
	"errors"
	"github.com/cng1985/posgo/internal/platform/domain"
	fault "github.com/cng1985/posgo/internal/platform/errors"
	"github.com/cng1985/posgo/internal/platform/middleware"
	"github.com/cng1985/posgo/internal/platform/response"
	"github.com/cng1985/posgo/internal/platform/routing"
	"github.com/gin-gonic/gin"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
	"net/http"
	"strings"
	"time"
)

type SessionRequest struct {
	Name, Password   string
	Token, Operation string `json:"-"`
	AdminSite        bool   `json:"-"`
}
type SessionStatus struct{ Demo, Signed bool }
type SessionResponse struct {
	User
	Token string `json:"-"`
}

func cookie(admin bool) string {
	if admin {
		return "posgoAdmin"
	}
	return "posgo"
}
func (r *Repository) lookup(ctx context.Context, token string) (User, error) {
	var u User
	if token == "" {
		return u, gorm.ErrRecordNotFound
	}
	e := r.store.DB.WithContext(ctx).Joins("JOIN sessions ON sessions.user_id = users.id").Where("token = ? AND expires > ? AND disabled = ?", token, time.Now().UTC(), false).First(&u).Error
	return u, e
}
func Routes(g *gin.Engine, r *Repository) routing.Routes {
	return routing.Routes{Business: g.Group("/api"), Admin: g.Group("/api/admin"), Guard: func(admin bool, p string) gin.HandlerFunc {
		return func(c *gin.Context) {
			ctx := c.Request.Context()
			s := domain.From(ctx)
			s.AdminSite = admin
			s.Permission = p
			tok, _ := c.Cookie(cookie(admin))
			u, e := r.lookup(ctx, tok)
			if e != nil {
				if !errors.Is(e, gorm.ErrRecordNotFound) {
					response.Internal(c)
					return
				}
				r.store.Rejected(s, "route", "denied", "unauthenticated")
				c.AbortWithStatusJSON(401, response.Response[any]{Code: 401, Msg: "请登录", Data: gin.H{"Demo": r.store.Config.Demo}})
				return
			}
			s.ActorID = u.ID
			s.Actor = u.Name
			s.Role = u.Role()
			if !s.Allows(p) {
				r.store.Rejected(s, "route", "denied", "permission")
				response.HandleError(c, fault.Denied())
				return
			}
			c.Request = c.Request.WithContext(domain.With(ctx, s))
			c.Next()
		}
	}}
}
func (r *Repository) session(ctx context.Context, x *SessionRequest) (response.Response[SessionResponse], error) {
	var zero response.Response[SessionResponse]
	db := r.store.DB.WithContext(ctx)
	if x.Operation == "logout" {
		if e := db.Where("token = ?", x.Token).Delete(&Session{}).Error; e != nil {
			return zero, e
		}
		return response.OK(SessionResponse{}), nil
	}
	var u User
	e := db.Where("name = ? AND disabled = ?", x.Name, false).First(&u).Error
	if e != nil && !errors.Is(e, gorm.ErrRecordNotFound) {
		return zero, e
	}
	if e != nil || x.Operation != "demo" && bcrypt.CompareHashAndPassword([]byte(u.Hash), []byte(x.Password)) != nil {
		return zero, fault.New(401, "账号或密码错误，或账号已停用")
	}
	if x.AdminSite && !u.Admin {
		return zero, fault.Denied()
	}
	token := rand.Text()
	e = db.Transaction(func(t *gorm.DB) error {
		if err := t.Create(&Session{Token: token, UserID: u.ID, Expires: time.Now().UTC().Add(r.store.Config.Auth.TTL)}).Error; err != nil {
			return err
		}
		return t.Where("token = ? OR expires < ?", x.Token, time.Now().UTC()).Delete(&Session{}).Error
	})
	if e != nil {
		return zero, e
	}
	return response.OK(SessionResponse{u, token}), nil
}
func (r *Resource) session(ctx context.Context, x *SessionRequest) (response.Response[SessionResponse], error) {
	x.Name = strings.TrimSpace(x.Name)
	if x.Operation == "demo" {
		if !r.repo.store.Config.Demo {
			return response.Response[SessionResponse]{}, fault.New(401, "请登录")
		}
		x.Name = "小林"
		if x.AdminSite {
			x.Name = "admin"
		}
	}
	return r.repo.session(ctx, x)
}
func (r *Resource) status(ctx context.Context, x *SessionRequest) (response.Response[SessionStatus], error) {
	_, e := r.repo.lookup(ctx, x.Token)
	if e != nil && !errors.Is(e, gorm.ErrRecordNotFound) {
		return response.Response[SessionStatus]{}, e
	}
	return response.OK(SessionStatus{r.repo.store.Config.Demo, e == nil}), nil
}
func (c *Controller) sessions(routes routing.Routes) {
	limit := middleware.LoginLimit()
	for admin, group := range map[bool]*gin.RouterGroup{false: routes.Business, true: routes.Admin} {
		for _, op := range []string{"session", "login", "demo", "logout"} {
			handler := func(g *gin.Context) {
				var x SessionRequest
				if !routing.Bind(g, &x) {
					return
				}
				cfg := c.resource.repo.store.Config
				ctx := g.Request.Context()
				x.Token, _ = g.Cookie(cookie(admin))
				x.Operation = op
				x.AdminSite = admin
				if op == "session" {
					status, e := c.resource.status(ctx, &x)
					if e != nil && !errors.Is(e, gorm.ErrRecordNotFound) {
						response.Internal(g)
						return
					}
					response.SuccessResponse(g, status)
					return
				}
				v, e := c.resource.session(ctx, &x)
				if e != nil {
					response.HandleError(g, e)
					return
				}
				age := int(cfg.Auth.TTL.Seconds())
				if op == "logout" {
					age = -1
				}
				g.SetSameSite(http.SameSiteStrictMode)
				g.SetCookie(cookie(admin), v.Data.Token, age, "/", "", cfg.Auth.Secure || g.Request.TLS != nil, true)
				if op == "logout" {
					response.SuccessResponse(g, response.OK[any](nil))
					return
				}
				response.SuccessResponse(g, response.OK(v.Data.User))
			}
			if op == "login" || op == "demo" {
				group.POST(op, limit, handler)
			} else {
				group.POST(op, handler)
			}
		}
	}
}
