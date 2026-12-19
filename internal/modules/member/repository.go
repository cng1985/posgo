package member

import (
	"context"
	"fmt"
	"github.com/cng1985/posgo/internal/modules/shared"
	fault "github.com/cng1985/posgo/internal/platform/errors"
	"github.com/cng1985/posgo/internal/platform/response"
	"gorm.io/gorm"
	"regexp"
	"strings"
	"time"
)

type Repository struct{ store *shared.Store }

func NewRepository(s *shared.Store) *Repository { return &Repository{s} }
func (r *Repository) Register(ctx context.Context, x *MemberRegisterRequest) (response.Response[int], error) {
	return r.store.Write(ctx, 0, func(t *gorm.DB, u shared.User, id *int) error {

		m, e := profile(*x)
		if e != nil {
			return e
		}
		if err := t.Create(&m).Error; err != nil {
			return err
		}
		*id = m.ID
		return shared.Audit(t, u, "新增会员", fmt.Sprint(*id))
	})
}

var mobile = regexp.MustCompile("^1[0-9]{10}$")

func profile(x MemberRegisterRequest) (Member, error) {
	m := Member{Name: strings.TrimSpace(x.Name), Phone: strings.TrimSpace(x.Phone), Birthday: x.Birthday, Remark: strings.TrimSpace(x.Remark)}
	if m.Name == "" || len([]rune(m.Name)) > 50 || !mobile.MatchString(m.Phone) || len([]rune(m.Remark)) > 200 {
		return Member{}, fault.Invalid("请检查姓名、手机号和备注长度")
	}
	if m.Birthday != "" {
		date, e := time.Parse(time.DateOnly, m.Birthday)
		if e != nil || date.Year() < 1900 || m.Birthday > time.Now().UTC().Add(8*time.Hour).Format(time.DateOnly) {
			return Member{}, fault.Invalid("生日无效")
		}
	}
	return m, nil
}
func (r *Repository) Update(ctx context.Context, x *MemberUpdateRequest) (response.Response[int], error) {
	m, e := profile(x.MemberRegisterRequest)
	if e != nil {
		return response.Response[int]{}, e
	}
	return r.store.Write(ctx, x.ID, func(t *gorm.DB, u shared.User, id *int) error {
		res := t.Model(&Member{}).Where("id = ? AND version = ?", x.ID, x.Version).Updates(map[string]any{"name": m.Name, "phone": m.Phone, "birthday": m.Birthday, "remark": m.Remark, "version": gorm.Expr("version + 1")})
		if res.Error != nil {
			return res.Error
		}
		if res.RowsAffected != 1 {
			return fault.New(409, "资料已更新，请刷新后重新编辑")
		}
		*id = x.ID
		return shared.Audit(t, u, "编辑顾客资料", fmt.Sprint(x.ID))
	})
}
