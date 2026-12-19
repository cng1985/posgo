package shared

import (
	"context"
	"github.com/cng1985/posgo/internal/platform/config"
	"github.com/cng1985/posgo/internal/platform/domain"
	fault "github.com/cng1985/posgo/internal/platform/errors"
	"github.com/cng1985/posgo/internal/platform/response"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
	"log/slog"
	"strconv"
	"time"
)

type Store struct {
	DB     *gorm.DB
	Config *config.Config
}

func (u User) Role() string {
	if u.Admin {
		return "admin"
	}
	return "cashier"
}
func event(scope domain.Scope, target string) Log {
	return Log{At: time.Now().UTC(), ActorID: scope.ActorID, Staff: scope.Actor, Permission: scope.Permission, RequestID: scope.RequestID, Target: target}
}
func Audit(t *gorm.DB, u User, action, detail string) error {
	s := domain.From(t.Statement.Context)
	l := event(s, detail)
	l.Action = action
	l.Detail = detail
	l.Result = "success"
	return t.Create(&l).Error
}
func (s *Store) Rejected(scope domain.Scope, target, result, reason string) {
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	l := event(scope, target)
	l.Action = scope.Permission
	l.Result = result
	l.Reason = reason
	if e := s.DB.WithContext(ctx).Create(&l).Error; e != nil {
		slog.Error("audit persistence failed", "request_id", scope.RequestID, "result", result)
	}
}

// Write rechecks effective rights inside the same transaction as the mutation.
func (s *Store) Write(ctx context.Context, target int, op func(*gorm.DB, User, *int) error) (response.Response[int], error) {
	var id int
	scope := domain.From(ctx)
	committed := false
	e := s.DB.WithContext(ctx).Transaction(func(t *gorm.DB) error {
		var u User
		if !scope.Allows(scope.Permission) {
			return fault.Denied()
		}
		if err := t.Clauses(clause.Locking{Strength: "UPDATE"}).First(&u, scope.ActorID).Error; err != nil {
			return err
		}
		if u.Disabled || u.Role() != scope.Role || u.Name != scope.Actor {
			return fault.Denied()
		}
		if err := op(t, u, &id); err != nil {
			return err
		}
		committed = true
		return nil
	})
	if e != nil {
		result := "rollback"
		if committed {
			result = "unknown"
		}
		s.Rejected(scope, strconv.Itoa(target), result, "write_failed")
		return response.Response[int]{}, e
	}
	return response.OK(id), nil
}
