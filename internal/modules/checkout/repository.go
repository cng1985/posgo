package checkout

import (
	"context"
	"errors"
	"fmt"
	"github.com/cng1985/posgo/internal/modules/payment"
	"github.com/cng1985/posgo/internal/modules/promotion"
	"github.com/cng1985/posgo/internal/modules/shared"
	fault "github.com/cng1985/posgo/internal/platform/errors"
	"github.com/cng1985/posgo/internal/platform/response"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
	"slices"
	"time"
)

type Repository struct{ store *shared.Store }

func NewRepository(s *shared.Store) *Repository { return &Repository{s} }
func (r *Repository) Open(ctx context.Context, x *CheckoutOpenRequest) (response.Response[int], error) {
	return r.store.Write(ctx, 0, func(t *gorm.DB, u shared.User, id *int) error {
		var shift Shift
		err := t.Clauses(clause.Locking{Strength: "UPDATE"}).Where(map[string]any{"staff": u.Name, "end": nil}).First(&shift).Error
		if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
			return err
		}

		if shift.ID != 0 || !money(x.Opening) {
			return fault.Invalid("已开班或备用金错误")
		}
		if err := t.Create(&Shift{Staff: u.Name, Start: time.Now().UTC(), Opening: x.Opening}).Error; err != nil {
			return err
		}
		return shared.Audit(t, u, "开班", fmt.Sprint(x.Opening))
	})
}
func (r *Repository) Close(ctx context.Context, x *CheckoutCloseRequest) (response.Response[int], error) {
	return r.store.Write(ctx, x.ID, func(t *gorm.DB, u shared.User, id *int) error {
		var shift Shift
		err := t.Clauses(clause.Locking{Strength: "UPDATE"}).Where(map[string]any{"staff": u.Name, "end": nil}).First(&shift).Error
		if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
			return err
		}
		if shift.ID == 0 {
			return fault.Invalid("请先开班")
		}

		if err := noPending(t, u.Name); err != nil {
			return err
		}
		if shift.ID != x.ID || !money(x.Actual) || x.Total != shift.Cash+shift.Opening {
			return fault.Invalid("交班数据已变化或金额错误，请刷新")
		}
		now := time.Now().UTC()
		shift.End = &now
		shift.Actual = x.Actual
		if err := t.Save(&shift).Error; err != nil {
			return err
		}
		return shared.Audit(t, u, "交班", fmt.Sprint(shift.ID))
	})
}
func (r *Repository) Sale(ctx context.Context, x *CheckoutSaleRequest) (response.Response[int], error) {
	return r.store.Write(ctx, 0, func(t *gorm.DB, u shared.User, id *int) error {
		var shift Shift
		err := t.Clauses(clause.Locking{Strength: "UPDATE"}).Where(map[string]any{"staff": u.Name, "end": nil}).First(&shift).Error
		if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
			return err
		}
		if shift.ID == 0 {
			return fault.Invalid("请先开班")
		}
		if payment.Online(x.Method) {
			return fault.Invalid("请通过支付渠道确认收款")
		}
		if err := noPending(t, u.Name); err != nil {
			return err
		}
		var used int64
		if e := t.Model(&payment.Intent{}).Where("ticket = ?", x.Ticket).Count(&used).Error; e != nil {
			return e
		}
		if used > 0 {
			return fault.Invalid("线上收款单号不能重复使用")
		}
		return settle(t, u, &shift, "sale", settlement{Choice: x.Choice, Stamp: x.Stamp, MemberID: x.MemberID, Discount: x.Discount, Paid: x.Paid, Total: x.Total, Method: x.Method, Ticket: x.Ticket, Note: x.Note, Items: x.Items}, id)
	})
}
func (r *Repository) Refund(ctx context.Context, x *CheckoutRefundRequest) (response.Response[int], error) {
	return r.store.Write(ctx, x.ID, func(t *gorm.DB, u shared.User, id *int) error {
		var shift Shift
		err := t.Clauses(clause.Locking{Strength: "UPDATE"}).Where(map[string]any{"staff": u.Name, "end": nil}).First(&shift).Error
		if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
			return err
		}
		if shift.ID == 0 {
			return fault.Invalid("请先开班")
		}
		return settle(t, u, &shift, "refund", settlement{ID: x.ID, Note: x.Note}, id)
	})
}
func money(n int) bool { return n >= 0 && n <= 100000000 }
func settle(t *gorm.DB, u shared.User, s *Shift, op string, x settlement, id *int) error {
	var o Order
	action := "销售"
	if op == "refund" {
		if x.ID <= 0 || x.Note == "" || t.Clauses(clause.Locking{Strength: "UPDATE"}).First(&o, x.ID).Error != nil || o.Refund != nil || (!u.Admin && o.Staff != u.Name) {
			return fault.Invalid("请检查订单权限、状态及退款原因")
		}
		if payment.Online(o.Method) && (o.TradeID != "" || o.PaymentNo != "") {
			if o.RefundNo == "" || x.verifiedRefund != o.RefundNo {
				return fault.Invalid("该订单必须通过原支付渠道退款")
			}
			if o.Benefit.Issued > 0 {
				if e := t.Model(&promotion.Voucher{}).Where("issuer = ? AND void = ? AND used_by = 0", o.ID, true).Update("void", false).Error; e != nil {
					return e
				}
			}
		}
		if err := promotion.Reverse(t, &o); err != nil {
			return err
		}
		for _, l := range o.Lines {
			if err := t.Model(&shared.SKU{}).Where("id = ?", l.ID).Update("stock", gorm.Expr("stock + ?", l.Qty)).Error; err != nil {
				return err
			}
		}
		now := time.Now().UTC()
		o.Refund = &now
		o.By = u.Name
		o.Reason = x.Note
		if err := t.Save(&o).Error; err != nil {
			return err
		}
		action = "退款"
	} else {
		if len(x.Ticket) < 8 || len(x.Ticket) > 80 || len(x.Items) < 1 || len(x.Items) > 500 || !slices.Contains([]string{"现金", "微信", "支付宝", "银行卡"}, x.Method) {
			return fault.Invalid("无效订单")
		}
		if err := t.Where("ticket = ?", x.Ticket).First(&o).Error; err == nil {
			if x.reserve != nil || o.Staff != u.Name || !sameSale(o, x) || o.Refund != nil {
				return fault.Invalid("此单已入账且内容或状态已变，请查看订单记录")
			}
			*id = o.ID
			return nil
		} else if !errors.Is(err, gorm.ErrRecordNotFound) {
			return err
		}
		quote, err := promotion.Price(t, promotion.QuoteRequest{Items: x.Items, MemberID: x.MemberID, Discount: x.Discount, Method: x.Method, Choice: x.Choice}, true)
		if err != nil {
			return err
		}
		if (x.Stamp != "" || len(quote.Result.Hits) > 0 || quote.Result.Credit > 0) && x.Stamp != quote.Stamp {
			return fault.New(409, "促销已变化，请重新试算后确认")
		}
		quote.Result.Stamp = x.Stamp
		o = Order{Benefit: quote.Result, Ticket: x.Ticket, At: time.Now().UTC(), Staff: u.Name, Method: x.Method, Note: x.Note, ShiftID: s.ID, MemberID: x.MemberID, Paid: x.Paid, Discount: x.Discount}
		for _, l := range append(slices.Clone(x.Items), quote.Gifts...) {
			if l.ID <= 0 {
				return fault.Invalid("无效商品编号")
			}
			var p shared.SKU
			if l.Qty < 1 || l.Qty > 9999 || t.Clauses(clause.Locking{Strength: "UPDATE"}).First(&p, l.ID).Error != nil || p.Hidden || p.Stock < l.Qty || p.Price != l.Price {
				return fault.Invalid("商品已变更或库存不足，请刷新并重新选购")
			}
			if err := t.Model(&p).Update("stock", p.Stock-l.Qty).Error; err != nil {
				return err
			}

			o.Lines = append(o.Lines, Line{ID: p.ID, Qty: l.Qty, Price: p.Price, Pic: p.Pic, Name: p.Name, Spec: p.Spec, Code: p.Code})
		}
		o.Total = quote.Total
		if !money(x.Discount) || o.Total < 1 || x.Total != o.Total || !money(x.Paid) || x.Paid < o.Total || (o.Method != "现金" && o.Paid != o.Total) {
			return fault.Invalid("收款或优惠金额有误")
		}
		if x.reserve != nil {
			return reserve(t, u, x.reserve, o, x.Choice)
		}
		if err := t.Create(&o).Error; err != nil {
			return err
		}
		if err := promotion.Record(t, &o, x.Choice); err != nil {
			return err
		}
	}
	for _, l := range o.Lines {
		delta := -l.Qty
		if o.Refund != nil {
			delta = l.Qty
		}
		var p shared.SKU
		if err := t.First(&p, l.ID).Error; err != nil {
			return err
		}
		if err := shared.MovementEntry(t, u, p, delta, fmt.Sprintf("%s #%d", action, o.ID)); err != nil {
			return err
		}
	}
	*id = o.ID
	amount := o.Total
	if o.Refund != nil {
		amount = -amount
	}
	s.Net += amount
	if o.Method == "现金" {
		s.Cash += amount
	}
	if err := t.Save(s).Error; err != nil {
		return err
	}
	return shared.Audit(t, u, action, fmt.Sprintf("#%d %s %+d分", o.ID, o.Method, amount))
}

// Only an identical retry may reuse a checkout receipt.
func sameSale(o Order, x settlement) bool {
	if o.MemberID != x.MemberID || o.Method != x.Method || o.Paid != x.Paid || o.Discount != x.Discount || o.Total != x.Total || o.Note != x.Note || o.Benefit.ChoiceKey != x.Choice.Key() || o.Benefit.Stamp != x.Stamp || len(o.Lines)-o.Benefit.ExtraLines != len(x.Items) {
		return false
	}
	for i, l := range o.Lines[:len(x.Items)] {
		other := x.Items[i]
		if l.ID != other.ID || l.Qty != other.Qty || l.Price != other.Price {
			return false
		}
	}
	return true
}
