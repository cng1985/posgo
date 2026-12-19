package app

import (
	"context"
	"errors"
	"github.com/cng1985/posgo/internal/modules/shared"
	"github.com/cng1985/posgo/internal/platform/config"
	"github.com/cng1985/posgo/internal/platform/database"
	"github.com/cng1985/posgo/migrations"
	"go.uber.org/fx"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
	"log/slog"
	"os"
	"time"
)

func bootstrap(db *gorm.DB, password string, demo bool) error {
	if err := migrations.Apply(db); err != nil {
		return err
	}
	return shared.Seed(db, password, demo)
}
func provideStore(c *config.Config, lc fx.Lifecycle) (*shared.Store, error) {
	if err := os.MkdirAll(c.App.Data, 0700); err != nil {
		return nil, err
	}
	db, err := database.Open(c.Database)
	if err != nil {
		return nil, err
	}
	sql, err := db.DB()
	if err != nil {
		return nil, err
	}
	lc.Append(fx.Hook{OnStart: func(ctx context.Context) error {
		start, cancel := context.WithTimeout(ctx, 2*time.Minute)
		defer cancel()
		slog.Info("initializing database", "driver", c.Database.Driver, "data_dir", c.App.Data)
		if err := bootstrap(db.WithContext(start), os.Getenv("POS_ADMIN_PASSWORD"), c.Demo); err != nil {
			sql.Close()
			return err
		}
		return nil
	}, OnStop: func(context.Context) error { return sql.Close() }})
	return &shared.Store{DB: db, Config: c}, nil
}
func reset(c *config.Config) error {
	pass := os.Getenv("POS_ADMIN_PASSWORD")
	if len(pass) < 8 || len(pass) > 72 || c.Demo {
		return errors.New("invalid reset credentials or demo profile")
	}
	h, e := bcrypt.GenerateFromPassword([]byte(pass), bcrypt.DefaultCost)
	if e != nil {
		return e
	}
	db, e := database.Open(c.Database)
	if e != nil {
		return e
	}
	pool, _ := db.DB()
	defer pool.Close()
	return db.Transaction(func(t *gorm.DB) error {
		var u shared.User
		if e := t.Where("name = ? AND admin = ?", "admin", true).First(&u).Error; e != nil {
			return e
		}
		if e := t.Model(&u).Update("hash", string(h)).Error; e != nil {
			return e
		}
		if e := t.Where("user_id = ?", u.ID).Delete(&shared.Session{}).Error; e != nil {
			return e
		}
		return t.Create(&shared.Log{At: time.Now().UTC(), Staff: "system", Action: "管理密码重置", Permission: "admin:reset", Result: "success", Target: "admin", RequestID: time.Now().UTC().Format(time.RFC3339Nano)}).Error
	})
}
