package product

import (
	"context"
	"fmt"
	"github.com/cng1985/posgo/internal/modules/shared"
	"github.com/cng1985/posgo/internal/platform/domain"
	fault "github.com/cng1985/posgo/internal/platform/errors"
	"github.com/cng1985/posgo/internal/platform/response"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
	"strings"
)

type Repository struct{ store *shared.Store }

func NewRepository(s *shared.Store) *Repository { return &Repository{s} }
func (r *Repository) Save(ctx context.Context, x *ProductSaveRequest) (response.Response[int], error) {
	return r.store.Write(ctx, int(x.Product.ID), func(t *gorm.DB, u shared.User, id *int) error {

		p := x.Product.entity()
		if len([]rune(p.Name)) > 128 || len([]rune(p.Code)) > 128 || len([]rune(p.Spec)) > 128 || strings.TrimSpace(p.Name) == "" || strings.TrimSpace(p.Spec) == "" || strings.TrimSpace(p.Code) == "" || strings.TrimSpace(p.Category) == "" || p.Price < 1 || p.Price > 100000000 || p.Stock < 0 || p.Stock > 10000000 || p.Pic < 0 || p.Pic > 16 {
			return fault.Invalid("商品信息不完整或数值无效")
		}
		creating := p.ID == 0
		if !creating {
			var old SKU
			if t.Clauses(clause.Locking{Strength: "UPDATE"}).First(&old, p.ID).Error != nil {
				return fault.Invalid("商品不存在")
			}
			p.Stock = old.Stock
		}
		if err := t.Save(&p).Error; err != nil {
			return err
		}
		if creating {
			if err := shared.MovementEntry(t, u, p, p.Stock, "期初入库"); err != nil {
				return err
			}
		}
		return shared.Audit(t, u, "商品维护", fmt.Sprintf("%s %s %s 价格%d分 库存%d 下架%t", p.Code, p.Name, p.Spec, p.Price, p.Stock, p.Hidden))
	})
}
func (r *Repository) Adjust(ctx context.Context, x *ProductAdjustRequest) (response.Response[int], error) {
	return r.store.Write(ctx, int(x.ID), func(t *gorm.DB, u shared.User, id *int) error {

		var p SKU
		if x.ID <= 0 || x.Delta == 0 || x.Delta > 10000000 || x.Delta < -10000000 || x.Note == "" || t.Clauses(clause.Locking{Strength: "UPDATE"}).First(&p, int(x.ID)).Error != nil || p.Stock+x.Delta < 0 {
			return fault.Invalid("请检查库存数量及调整原因")
		}
		if err := t.Model(&p).Update("stock", p.Stock+x.Delta).Error; err != nil {
			return err
		}
		if err := shared.MovementEntry(t, u, p, x.Delta, x.Note); err != nil {
			return err
		}
		return shared.Audit(t, u, "库存调整", fmt.Sprintf("SKU #%d %+d → %d", p.ID, x.Delta, p.Stock))
	})
}
func (r *Repository) History(ctx context.Context, x *ProductHistorySearch) (response.Response[[]Movement], error) {
	var rows []Movement
	if err := r.store.DB.WithContext(ctx).Where("sku = ?", x.ID).Order("id desc").Limit(500).Find(&rows).Error; err != nil {
		return response.Response[[]Movement]{}, err
	}
	return response.OK(rows), nil
}
func (r *Repository) Search(ctx context.Context, x *ProductSearch) (response.PageResponse[ProductResponse], error) {
	s := domain.From(ctx)
	page := response.PageResponse[ProductResponse]{Code: 200, Msg: "success", Page: x.Page, PageSize: x.Size, Data: []ProductResponse{}}
	err := r.store.DB.WithContext(ctx).Transaction(func(t *gorm.DB) error {
		q := t.Model(&SKU{})
		if !s.AdminSite {
			q = q.Where("hidden = ?", false)
		}
		if x.Low {
			q = q.Where("stock <= ?", 10)
		}
		if x.Keyword != "" {
			k := "%" + strings.NewReplacer("!", "!!", "%", "!%", "_", "!_").Replace(strings.ToLower(x.Keyword)) + "%"
			q = q.Where("(LOWER(name) LIKE ? ESCAPE '!' OR LOWER(spec) LIKE ? ESCAPE '!' OR LOWER(category) LIKE ? ESCAPE '!' OR LOWER(code) LIKE ? ESCAPE '!')", k, k, k, k)
		}
		if err := q.Count(&page.Total).Error; err != nil {
			return err
		}
		var rows []SKU
		if err := q.Order("id asc").Limit(x.Size).Offset((x.Page - 1) * x.Size).Find(&rows).Error; err != nil {
			return err
		}
		for _, p := range rows {
			page.Data = append(page.Data, toResponse(p, s.AdminSite))
		}
		return nil
	})
	if err != nil {
		return response.PageResponse[ProductResponse]{}, err
	}
	return page, nil
}
