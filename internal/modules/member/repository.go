package member

import (
	"context"
	"fmt"
	"github.com/cng1985/posgo/internal/modules/shared"
	fault "github.com/cng1985/posgo/internal/platform/errors"
	"github.com/cng1985/posgo/internal/platform/response"
	"gorm.io/gorm"
	"regexp"
)

type Repository struct{ store *shared.Store }

func NewRepository(s *shared.Store) *Repository { return &Repository{s} }
func (r *Repository) Register(ctx context.Context, x *MemberRegisterRequest) (response.Response[int], error) {
	return r.store.Write(ctx, 0, func(t *gorm.DB, u shared.User, id *int) error {

		if x.Name == "" || !regexp.MustCompile(`^1[0-9]{10}$`).MatchString(x.Phone) {
			return fault.Invalid("请填写姓名和正确的手机号")
		}
		m := Member{Name: x.Name, Phone: x.Phone}
		if err := t.Create(&m).Error; err != nil {
			return err
		}
		*id = m.ID
		return shared.Audit(t, u, "新增会员", fmt.Sprint(*id))
	})
}
