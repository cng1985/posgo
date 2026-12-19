package member

import (
	"context"
	fault "github.com/cng1985/posgo/internal/platform/errors"
	"github.com/cng1985/posgo/internal/platform/response"
	"github.com/cng1985/posgo/internal/platform/routing"
	"strings"
)

type Resource struct{ repo *Repository }

func NewResource(r *Repository) *Resource { return &Resource{r} }
func (r *Resource) Register(ctx context.Context, x *MemberRegisterRequest) (response.Response[int], error) {
	if !routing.Authorized(ctx, "member:create") {
		return response.Response[int]{}, fault.Denied()
	}
	x.Name = strings.TrimSpace(x.Name)
	return r.repo.Register(ctx, x)
}
