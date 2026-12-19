package promotion

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"github.com/cng1985/posgo/internal/modules/shared"
	fault "github.com/cng1985/posgo/internal/platform/errors"
	"github.com/cng1985/posgo/internal/platform/response"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
	"slices"
	"strings"
	"time"
)

type Repository struct{ store *shared.Store }

func NewRepository(s *shared.Store) *Repository { return &Repository{s} }
func (r *Repository) Search(ctx context.Context, x *PromotionSearch) (response.PageResponse[Campaign], error) {
	p := response.PageResponse[Campaign]{Page: x.Page, PageSize: x.Size, Code: 200, Msg: "success"}
	db := r.store.DB.WithContext(ctx).Model(&Campaign{})
	if x.Keyword != "" {
		db = db.Where("name LIKE ?", "%"+x.Keyword+"%")
	}
	if e := db.Count(&p.Total).Error; e != nil {
		return response.PageResponse[Campaign]{}, e
	}
	if e := db.Order("id desc").Limit(x.Size).Offset((x.Page - 1) * x.Size).Find(&p.Data).Error; e != nil {
		return response.PageResponse[Campaign]{}, e
	}
	return p, nil
}
func (r *Repository) Save(ctx context.Context, x *PromotionSaveRequest) (response.Response[int], error) {
	return r.store.Write(ctx, x.ID, func(t *gorm.DB, u shared.User, id *int) error {
		a := x.Rule
		if e := checkRefs(t, &shared.SKU{}, a.SKUs); e != nil {
			return e
		}
		if e := checkRefs(t, &shared.Member{}, a.Members); e != nil {
			return e
		}
		for _, tier := range a.Tiers {
			if e := checkRefs(t, &shared.SKU{}, tier.Gifts); e != nil {
				return e
			}
		}
		c := Campaign{ID: x.ID, Version: x.Version + 1, Rule: a, Name: a.Name}
		if x.ID == 0 {
			if e := t.Create(&c).Error; e != nil {
				return e
			}
		} else {
			var cur Campaign
			if t.First(&cur, x.ID).Error != nil || cur.Rule.Kind != a.Kind {
				return fault.Invalid("方案不存在或类型已锁定，请新建")
			}
			res := t.Model(&c).Where("version = ?", x.Version).Select("Rule", "Name", "Version", "UpdatedAt").Updates(&c)
			if res.Error != nil {
				return res.Error
			}
			if res.RowsAffected != 1 {
				return fault.New(409, "活动已更新，请刷新后再试")
			}
		}
		*id = c.ID
		return shared.Audit(t, u, "促销维护", fmt.Sprintf("#%d %s v%d 启用=%t", c.ID, c.Name, c.Version, a.Enabled))
	})
}
func checkRefs(t *gorm.DB, model any, ids []int) error {
	if len(ids) == 0 {
		return nil
	}
	var n int64
	if e := t.Model(model).Where("id IN ?", ids).Count(&n).Error; e != nil {
		return e
	}
	if n != int64(len(ids)) {
		return fault.Invalid("所选商品或会员重复或不存在")
	}
	return nil
}
func (r *Repository) Quote(ctx context.Context, x *QuoteRequest) (response.Response[Quote], error) {
	var q Quote
	err := r.store.DB.WithContext(ctx).Transaction(func(t *gorm.DB) error {
		var err error
		q, err = Price(t, *x, false)
		return err
	})
	if err != nil {
		return response.Response[Quote]{}, err
	}
	return response.OK(q), nil
}

// Key binds retries to the original selection without storing a redeemed voucher in the receipt.
func (c Choice) Key() string {
	if len(c.Manual) == 0 && len(c.Gifts) == 0 && c.Coupon == "" {
		return ""
	}
	b, _ := json.Marshal(c)
	return fmt.Sprintf("%x", sha256.Sum256(b))
}

// Price is shared by the read-only preview and the locked sale transaction.
func Price(t *gorm.DB, x QuoteRequest, lock bool) (Quote, error) {
	var zero Quote
	if len(x.Items) == 0 || len(x.Items) > 500 || x.Discount < 0 || x.Discount > 100000000 || !slices.Contains(methods, x.Method) || len(x.Choice.Coupon) > 48 {
		return zero, fault.Invalid("请检查购物车和收款方式")
	}
	if x.MemberID != 0 && t.First(&shared.Member{}, x.MemberID).Error != nil {
		return zero, fault.Invalid("会员不存在")
	}
	var plans []Campaign
	query := t.Order("id")
	if lock {
		query = query.Clauses(clause.Locking{Strength: "UPDATE"})
	}
	if e := query.Find(&plans).Error; e != nil {
		return zero, e
	}
	slices.SortStableFunc(plans, func(a, b Campaign) int { return a.Rule.Priority - b.Rule.Priority })
	ids := map[int]bool{}
	for _, l := range x.Items {
		if l.ID <= 0 || ids[l.ID] {
			return zero, fault.Invalid("无效或重复商品")
		}
		ids[l.ID] = true
	}
	for _, c := range plans {
		if c.Rule.Enabled {
			for _, tier := range c.Rule.Tiers {
				for _, id := range tier.Gifts {
					ids[id] = true
				}
			}
		}
	}
	keys := make([]int, 0, len(ids))
	for id := range ids {
		keys = append(keys, id)
	}
	slices.Sort(keys)
	sku := map[int]shared.SKU{}
	for len(keys) > 0 {
		end := min(len(keys), 500)
		var rows []shared.SKU
		db := t.Where("id IN ?", keys[:end]).Order("id")
		if lock {
			db = db.Clauses(clause.Locking{Strength: "UPDATE"})
		}
		if err := db.Find(&rows).Error; err != nil {
			return zero, err
		}
		for _, p := range rows {
			sku[p.ID] = p
		}
		keys = keys[end:]
	}
	q, err := calculate(time.Now(), x, plans, sku)
	if err != nil {
		return zero, err
	}
	if code := strings.TrimSpace(x.Choice.Coupon); code != "" {
		var v Voucher
		if t.Where("code = ? AND used_by = 0 AND void = ?", code, false).First(&v).Error != nil || v.MemberID != 0 && v.MemberID != x.MemberID {
			return zero, fault.Invalid("现金券无效、已使用或会员不符")
		}
		if v.Amount >= q.Total {
			return zero, fault.Invalid("用券后应收至少 0.01 元")
		}
		q.Result.Credit = v.Amount
		q.Total -= v.Amount
	}
	q.points(x.Discount + q.Result.Credit)
	q.Result.ChoiceKey = x.Choice.Key()
	b, e := json.Marshal([]any{q.Result, q.Total, q.Gifts})
	if e != nil {
		return zero, e
	}
	q.Stamp = fmt.Sprintf("%x", sha256.Sum256(b))
	q.Result.Stamp = q.Stamp
	return q, nil
}
func Record(t *gorm.DB, o *shared.Order, choice Choice) error {
	b := &o.Benefit
	if b.Credit > 0 {
		res := t.Model(&Voucher{}).Where("code = ? AND used_by = 0 AND void = ?", strings.TrimSpace(choice.Coupon), false).Update("used_by", o.ID)
		if res.Error != nil {
			return res.Error
		}
		if res.RowsAffected != 1 {
			return fault.Invalid("现金券已核销")
		}
	}
	if b.Issued > 0 {
		b.IssuedCode = rand.Text()
		if e := t.Create(&Voucher{Code: b.IssuedCode, Issuer: o.ID, MemberID: o.MemberID, Amount: b.Issued}).Error; e != nil {
			return e
		}
		if e := t.Model(o).Select("Benefit").Updates(o).Error; e != nil {
			return e
		}
	}
	return points(t, o.MemberID, b.Points)
}
func Reverse(t *gorm.DB, o *shared.Order) error {
	if o.Benefit.NoRefund {
		return fault.Invalid("该促销订单不允许退款")
	}
	if o.Benefit.Issued > 0 {
		res := t.Model(&Voucher{}).Where("issuer = ? AND used_by = 0 AND void = ?", o.ID, false).Update("void", true)
		if res.Error != nil {
			return res.Error
		}
		if res.RowsAffected != 1 {
			return fault.Invalid("赠券已使用，请先退回用券订单")
		}
	}
	if o.Benefit.Credit > 0 {
		res := t.Model(&Voucher{}).Where("used_by = ?", o.ID).Update("used_by", 0)
		if res.Error != nil {
			return res.Error
		}
		if res.RowsAffected != 1 {
			return fault.Invalid("原现金券状态异常")
		}
	}
	return points(t, o.MemberID, -o.Benefit.Points)
}
func points(t *gorm.DB, id, delta int) error {
	if delta == 0 {
		return nil
	}
	res := t.Model(&shared.Member{}).Where("id = ?", id).Update("points", gorm.Expr("points + ?", delta))
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected != 1 {
		return fault.Invalid("会员积分更新失败")
	}
	return nil
}
