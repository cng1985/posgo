package dashboard

import (
	"context"
	"github.com/cng1985/posgo/internal/modules/shared"
	fault "github.com/cng1985/posgo/internal/platform/errors"
	"github.com/cng1985/posgo/internal/platform/response"
	"github.com/cng1985/posgo/internal/platform/routing"
)

type Resource struct{ repo *Repository }

func NewResource(r *Repository) *Resource { return &Resource{r} }
func (r *Resource) Snapshot(ctx context.Context, x *DashboardSearch) (response.Response[shared.State], error) {
	if !routing.Authorized(ctx, "dashboard:read") {
		return response.Response[shared.State]{}, fault.Denied()
	}
	return r.repo.Snapshot(ctx, x)
}
func (r *Resource) Export(ctx context.Context, x *ReportExportRequest) (response.Response[int], error) {
	if !routing.Authorized(ctx, "report:export") {
		return response.Response[int]{}, fault.Denied()
	}
	if x.Days != 1 && x.Days != 7 && x.Days != 30 {
		return response.Response[int]{}, fault.Invalid("报表日期范围无效")
	}
	return r.repo.Export(ctx, x)
}
