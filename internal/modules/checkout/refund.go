package checkout

import (
	"context"
	"crypto/rand"
	"strings"
	"time"

	"github.com/cng1985/posgo/internal/modules/payment"
	"github.com/cng1985/posgo/internal/modules/promotion"
	"github.com/cng1985/posgo/internal/modules/shared"
	fault "github.com/cng1985/posgo/internal/platform/errors"
	"github.com/cng1985/posgo/internal/platform/response"
	"github.com/cng1985/posgo/internal/platform/routing"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type refundRequest struct {
	ID           int
	Note         string
	Query, Retry bool
}
type refundView struct {
	Number string
	Done   bool
}

// Reserve the original order and its unused voucher before any money can move.
// Never hold the database transaction across provider calls.
func (r *Resource) originalRefund(ctx context.Context, x *refundRequest) (response.Response[refundView], error) {
	var zero response.Response[refundView]
	if !routing.Authorized(ctx, "order:refund") || r.repo.store.Config.Demo {
		return zero, fault.Denied()
	}
	if x.ID <= 0 {
		return zero, fault.Invalid("订单无效")
	}
	var o Order
	var g *payment.Gateway
	submit := false
	_, err := r.repo.store.Write(ctx, x.ID, func(t *gorm.DB, u shared.User, id *int) error {
		var shift Shift
		lock := clause.Locking{Strength: "UPDATE"}
		if t.Clauses(lock).Where(map[string]any{"staff": u.Name, "end": nil}).First(&shift).Error != nil {
			return fault.Invalid("请先开班")
		}
		if t.Clauses(lock).First(&o, x.ID).Error != nil || (!u.Admin && o.Staff != u.Name) || !payment.Online(o.Method) || o.TradeID == "" || o.PaymentNo == "" || o.Benefit.NoRefund {
			return fault.Invalid("请检查订单权限、渠道流水及退款限制")
		}
		if o.Refund != nil {
			return nil
		}
		var c payment.Channel
		if t.Where("method = ?", o.Method).First(&c).Error != nil {
			return fault.Invalid("原渠道配置不存在")
		}
		settings, e := c.Settings()
		if e != nil {
			return e
		}
		g, e = payment.Connect(ctx, settings)
		if e != nil {
			return e
		}
		if o.RefundNo != "" {
			submit = x.Retry && !x.Query
			return nil
		}
		note := strings.TrimSpace(x.Note)
		if x.Query || x.Retry || note == "" || len([]byte(note)) > 80 {
			return fault.Invalid("请填写退款原因，最多 80 字节")
		}
		if o.Benefit.Issued > 0 {
			res := t.Model(&promotion.Voucher{}).Where("issuer = ? AND used_by = 0 AND void = ?", o.ID, false).Update("void", true)
			if res.Error != nil {
				return res.Error
			}
			if res.RowsAffected != 1 {
				return fault.Invalid("赠券已使用，请先退回用券订单")
			}
		}
		o.RefundNo = "RF" + rand.Text()
		o.Reason = note
		if e := t.Model(&o).Select("RefundNo", "Reason").Updates(&o).Error; e != nil {
			return e
		}
		submit = true
		return shared.Audit(t, u, "申请原路退款", o.RefundNo)
	})
	if err != nil {
		return zero, err
	}
	v := refundView{Number: o.RefundNo, Done: o.Refund != nil}
	if v.Done {
		return response.OK(v), nil
	}
	ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 20*time.Second)
	defer cancel()
	if !g.Refund(ctx, o, submit) {
		return response.OK(v), nil
	}
	_, err = r.repo.store.Write(ctx, o.ID, func(t *gorm.DB, u shared.User, id *int) error {
		var shift Shift
		lock := clause.Locking{Strength: "UPDATE"}
		if t.Clauses(lock).Where(map[string]any{"staff": u.Name, "end": nil}).First(&shift).Error != nil {
			return fault.Invalid("渠道已退款，请开班后再次查询入账")
		}
		var latest Order
		if e := t.Clauses(lock).First(&latest, o.ID).Error; e != nil {
			return e
		}
		if latest.Refund != nil {
			return nil
		}
		return settle(t, u, &shift, "refund", settlement{ID: o.ID, Note: o.Reason, verifiedRefund: o.RefundNo}, id)
	})
	if err != nil {
		return zero, err
	}
	v.Done = true
	return response.OK(v), nil
}
