package product

import (
	"context"
	fault "github.com/cng1985/posgo/internal/platform/errors"
	"github.com/cng1985/posgo/internal/platform/response"
	"github.com/cng1985/posgo/internal/platform/routing"
	"strings"
)

type Resource struct{ repo *Repository }

func NewResource(r *Repository) *Resource { return &Resource{r} }
func (r *Resource) Save(ctx context.Context, x *ProductSaveRequest) (response.Response[int], error) {
	if !routing.Authorized(ctx, "product:write") {
		return response.Response[int]{}, fault.Denied()
	}
	return r.repo.Save(ctx, x)
}
func (r *Resource) Adjust(ctx context.Context, x *ProductAdjustRequest) (response.Response[int], error) {
	if !routing.Authorized(ctx, "inventory:adjust") {
		return response.Response[int]{}, fault.Denied()
	}
	x.Note = strings.TrimSpace(x.Note)
	return r.repo.Adjust(ctx, x)
}
func (r *Resource) History(ctx context.Context, x *ProductHistorySearch) (response.Response[[]Movement], error) {
	if !routing.Authorized(ctx, "inventory:read") {
		return response.Response[[]Movement]{}, fault.Denied()
	}
	if x.ID <= 0 {
		return response.Response[[]Movement]{}, fault.Invalid("无效商品")
	}
	return r.repo.History(ctx, x)
}
func (r *Resource) Search(ctx context.Context, x *ProductSearch) (response.PageResponse[ProductResponse], error) {
	var zero response.PageResponse[ProductResponse]
	if !routing.Authorized(ctx, "product:read") {
		return zero, fault.Denied()
	}
	if x.Page == 0 {
		x.Page = 1
	}
	if x.Size == 0 {
		x.Size = 20
	}
	x.Keyword = strings.TrimSpace(x.Keyword)
	if x.Page < 1 || x.Page > 1000000 || x.Size < 1 || x.Size > 100 || len(x.Keyword) > 256 {
		return zero, fault.Invalid("分页或筛选参数错误")
	}
	return r.repo.Search(ctx, x)
}
