package app

import (
	"bytes"
	"encoding/json"
	"fmt"
	"github.com/cng1985/posgo/internal/modules/shared"
	"github.com/cng1985/posgo/internal/platform/config"
	"github.com/cng1985/posgo/internal/platform/database"
	"github.com/cng1985/posgo/internal/platform/response"
	"github.com/cng1985/posgo/internal/platform/server"
	"github.com/gin-gonic/gin"
	"go.uber.org/fx"
	"gorm.io/gorm"
	"net/http/httptest"
	"time"
)

type User = shared.User
type Movement = shared.Movement
type Line = shared.Line
type Request struct {
	ID, Opening, Actual, Delta, MemberID, Discount, Paid, Total int
	Name, Phone, Password, Method, Ticket, Note                 string
	Items                                                       []Line
}
type Repository struct {
	DB     *gorm.DB
	engine *gin.Engine
}

func (r *Repository) Router() *gin.Engine { return r.engine }
func Open(path, password string, demo bool) (*Repository, error) {
	cfg := &config.Config{Demo: demo}
	cfg.Database.Driver = "sqlite"
	cfg.Database.SQLite.Path = path
	return harness(cfg, password, demo)
}
func harness(cfg *config.Config, password string, demo bool) (*Repository, error) {
	cfg.Auth.TTL = time.Hour
	cfg.Server.Max = 1 << 20
	cfg.Server.Timeout = 10 * time.Second
	db, e := database.Open(cfg.Database)
	if e != nil {
		return nil, e
	}
	if e = bootstrap(db, password, demo); e != nil {
		return nil, e
	}
	g, e := server.Engine(cfg)
	if e != nil {
		return nil, e
	}
	if err := fx.New(fx.NopLogger, fx.Supply(g, &shared.Store{DB: db, Config: cfg}), business).Err(); err != nil {
		return nil, err
	}
	if demo {
		var users []User
		if err := db.Find(&users).Error; err != nil {
			return nil, err
		}
		for _, u := range users {
			if err := db.Create(&shared.Session{Token: fmt.Sprint(u.ID), UserID: u.ID, Expires: time.Now().Add(time.Hour)}).Error; err != nil {
				return nil, err
			}
		}
	}
	return &Repository{db, g}, nil
}
func (r *Repository) call(u User, op string, x any, out any) error {
	data, e := json.Marshal(x)
	if e != nil {
		return e
	}
	prefix, cookie := "/api/", "posgo"
	if op == "payments/save" || op == "payments/settings" || op == "stock" || op == "product" || op == "toggle" || op == "history" || op == "promotions/save" || op == "promotions/search" {
		prefix += "admin/"
		cookie += "Admin"
	}
	req := httptest.NewRequest("POST", prefix+op, bytes.NewReader(data))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Cookie", fmt.Sprintf("%s=%d", cookie, u.ID))
	w := httptest.NewRecorder()
	r.engine.ServeHTTP(w, req)
	if w.Code != 200 {
		return fmt.Errorf("%d: %s", w.Code, w.Body.String())
	}
	return json.Unmarshal(w.Body.Bytes(), out)
}
func (r *Repository) write(u User, op string, x Request) (int, error) {
	var v response.Response[int]
	e := r.call(u, op, x, &v)
	return v.Data, e
}
func (r *Repository) state(u User) (shared.State, error) {
	var v response.Response[shared.State]
	e := r.call(u, "state", struct{}{}, &v)
	return v.Data, e
}
