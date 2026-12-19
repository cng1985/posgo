package checkout

import (
	"context"
	fault "github.com/cng1985/posgo/internal/platform/errors"
	"github.com/cng1985/posgo/internal/platform/response"
	"github.com/cng1985/posgo/internal/platform/routing"
	"strings"
)

type Resource struct{ repo *Repository }

func NewResource(r *Repository) *Resource { return &Resource{r} }
func (r *Resource) Open(ctx context.Context, x *CheckoutOpenRequest) (response.Response[int], error) {
	if !routing.Authorized(ctx, "shift:open") {
		return response.Response[int]{}, fault.Denied()
	}
	return r.repo.Open(ctx, x)
}
func (r *Resource) Close(ctx context.Context, x *CheckoutCloseRequest) (response.Response[int], error) {
	if !routing.Authorized(ctx, "shift:close") {
		return response.Response[int]{}, fault.Denied()
	}
	return r.repo.Close(ctx, x)
}
func (r *Resource) Sale(ctx context.Context, x *CheckoutSaleRequest) (response.Response[int], error) {
	if !routing.Authorized(ctx, "order:sale") {
		return response.Response[int]{}, fault.Denied()
	}
	x.Note = strings.TrimSpace(x.Note)
	return r.repo.Sale(ctx, x)
}
func (r *Resource) Refund(ctx context.Context, x *CheckoutRefundRequest) (response.Response[int], error) {
	if !routing.Authorized(ctx, "order:refund") {
		return response.Response[int]{}, fault.Denied()
	}
	x.Note = strings.TrimSpace(x.Note)
	return r.repo.Refund(ctx, x)
}
