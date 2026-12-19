package dashboard

import (
	"context"
	"fmt"
	"github.com/cng1985/posgo/internal/modules/payment"
	"github.com/cng1985/posgo/internal/modules/shared"
	"github.com/cng1985/posgo/internal/platform/domain"
	"github.com/cng1985/posgo/internal/platform/response"
	"gorm.io/gorm"
)

type Repository struct{ store *shared.Store }

func NewRepository(s *shared.Store) *Repository { return &Repository{s} }
func (r *Repository) Snapshot(ctx context.Context, x *DashboardSearch) (response.Response[shared.State], error) {
	actor := domain.From(ctx)
	s := shared.State{Demo: r.store.Config.Demo}
	e := r.store.DB.WithContext(ctx).Transaction(func(t *gorm.DB) error {
		if err := t.Where("disabled = ?", false).First(&s.Me, actor.ActorID).Error; err != nil {
			return err
		}
		if !s.Demo {
			if err := t.Model(&payment.Channel{}).Where("enabled = ?", true).Pluck("method", &s.PaymentMethods).Error; err != nil {
				return err
			}
		}
		q := t.Order("id desc")
		p := t.Order("id")
		if !s.Me.Admin || actor.Role != "admin" {
			q = q.Where("staff = ?", actor.Actor)
			p = p.Where("hidden = ?", false)
		}
		if err := p.Find(&s.Products).Error; err != nil {
			return err
		}
		if err := t.Order("id desc").Find(&s.Members).Error; err != nil {
			return err
		}
		if err := q.Session(&gorm.Session{}).Find(&s.Orders).Error; err != nil {
			return err
		}
		if err := q.Session(&gorm.Session{}).Find(&s.Shifts).Error; err != nil {
			return err
		}
		if s.Me.Admin && actor.Allows("audit:read") {
			if err := t.Order("id").Find(&s.Users).Error; err != nil {
				return err
			}
			return t.Order("id desc").Limit(500).Find(&s.Logs).Error
		}
		return nil
	})
	if e != nil {
		return response.Response[shared.State]{}, e
	}
	return response.OK(s), nil
}
func (r *Repository) Export(ctx context.Context, x *ReportExportRequest) (response.Response[int], error) {
	return r.store.Write(ctx, 0, func(t *gorm.DB, u shared.User, id *int) error {
		return shared.Audit(t, u, "销售报表导出授权", fmt.Sprintf("近 %d 天", x.Days))
	})
}
