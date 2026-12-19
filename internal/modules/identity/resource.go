package identity

import (
	"context"
	fault "github.com/cng1985/posgo/internal/platform/errors"
	"github.com/cng1985/posgo/internal/platform/response"
	"github.com/cng1985/posgo/internal/platform/routing"
	"strings"
)

type Resource struct{ repo *Repository }

func NewResource(r *Repository) *Resource { return &Resource{r} }
func (r *Resource) Create(ctx context.Context, x *IdentityCreateRequest) (response.Response[int], error) {
	if !routing.Authorized(ctx, "account:create") {
		return response.Response[int]{}, fault.Denied()
	}
	x.Name = strings.TrimSpace(x.Name)
	return r.repo.Create(ctx, x)
}
func (r *Resource) Toggle(ctx context.Context, x *IdentityToggleRequest) (response.Response[int], error) {
	if !routing.Authorized(ctx, "account:toggle") {
		return response.Response[int]{}, fault.Denied()
	}
	return r.repo.Toggle(ctx, x)
}
