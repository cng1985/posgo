package identity

import (
	"context"
	"github.com/cng1985/posgo/internal/modules/shared"
	fault "github.com/cng1985/posgo/internal/platform/errors"
	"github.com/cng1985/posgo/internal/platform/response"
	"gorm.io/gorm"
)

type Repository struct{ store *shared.Store }

func NewRepository(s *shared.Store) *Repository { return &Repository{s} }
func (r *Repository) Create(ctx context.Context, x *IdentityCreateRequest) (response.Response[int], error) {
	return r.store.Write(ctx, 0, func(t *gorm.DB, u shared.User, id *int) error {

		if err := shared.CreateUser(t, x.Name, x.Password, x.Admin); err != nil {
			return err
		}
		return shared.Audit(t, u, "新增员工", x.Name)
	})
}
func (r *Repository) Toggle(ctx context.Context, x *IdentityToggleRequest) (response.Response[int], error) {
	return r.store.Write(ctx, x.ID, func(t *gorm.DB, u shared.User, id *int) error {

		var a User
		if x.ID <= 0 || x.ID == u.ID || t.First(&a, x.ID).Error != nil {
			return fault.Invalid("不能操作此账号")
		}
		if err := t.Model(&a).Update("disabled", !a.Disabled).Error; err != nil {
			return err
		}
		if err := t.Where("user_id = ?", a.ID).Delete(&Session{}).Error; err != nil {
			return err
		}
		return shared.Audit(t, u, "切换账号状态", a.Name)
	})
}
