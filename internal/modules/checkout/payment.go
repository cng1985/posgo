package checkout

import (
	"context"
	"crypto/rand"
	"encoding/base64"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/cng1985/posgo/internal/modules/payment"
	"github.com/cng1985/posgo/internal/modules/promotion"
	"github.com/cng1985/posgo/internal/modules/shared"
	"github.com/cng1985/posgo/internal/platform/domain"
	fault "github.com/cng1985/posgo/internal/platform/errors"
	"github.com/cng1985/posgo/internal/platform/response"
	"github.com/cng1985/posgo/internal/platform/routing"
	"github.com/gin-gonic/gin"
	"github.com/skip2/go-qrcode"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type paymentRequest struct {
	Ticket string
	Cancel bool
}
type paymentView struct {
	Barcode                                        bool
	Number, Ticket, Method, Status, Image, Message string
	Total, OrderID                                 int
}

func view(i payment.Intent, msg string) (response.Response[paymentView], error) {
	v := paymentView{Barcode: i.Barcode, Number: i.Number, Ticket: i.Ticket, Method: i.Method, Status: i.Status, Total: i.Order.Total, OrderID: i.OrderID, Message: msg}
	if i.Barcode {
		if i.Status == payment.Pending && msg == "" {
			v.Message = "等待支付确认，请顾客查看手机，勿重复扫码"
		}
		if i.Reversing && i.Status == payment.Pending {
			v.Message = "撤销处理中，请勿重复收款"
		}
		return response.OK(v), nil
	}
	if i.Status == payment.Pending && time.Since(i.CreatedAt) >= 5*time.Minute && msg == "" {
		v.Message = "二维码已到期，正在核实交易结果"
	}
	if i.Status == payment.Pending && i.QR != "" && time.Since(i.CreatedAt) < 5*time.Minute {
		b, e := qrcode.Encode(i.QR, qrcode.Medium, 320)
		if e != nil {
			return response.Response[paymentView]{}, e
		}
		v.Image = "data:image/png;base64," + base64.StdEncoding.EncodeToString(b)
	}
	return response.OK(v), nil
}
func noPending(t *gorm.DB, staff string) error {
	var count int64
	if e := t.Model(&payment.Intent{}).Where("staff = ? AND status = ?", staff, payment.Pending).Count(&count).Error; e != nil {
		return e
	}
	if count > 0 {
		return fault.New(409, "有待确认的线上收款，请先完成查单")
	}
	return nil
}
func reserve(t *gorm.DB, u shared.User, i *payment.Intent, o Order, choice promotion.Choice) error {
	i.Order = o
	if e := t.Create(i).Error; e != nil {
		return e
	}
	if o.Benefit.Credit > 0 {
		// Negative IDs reserve a voucher without attributing it to a completed order.
		res := t.Model(&promotion.Voucher{}).Where("code = ? AND used_by = 0 AND void = ?", strings.TrimSpace(choice.Coupon), false).Update("used_by", -i.ID)
		if res.Error != nil || res.RowsAffected != 1 {
			return fault.Invalid("现金券已被使用")
		}
	}
	return movement(t, u, *i, -1, "支付预留")
}
func movement(t *gorm.DB, u shared.User, i payment.Intent, sign int, label string) error {
	for _, l := range i.Order.Lines {
		var p shared.SKU
		if e := t.First(&p, l.ID).Error; e != nil {
			return e
		}
		if e := shared.MovementEntry(t, u, p, sign*l.Qty, label+" "+i.Number); e != nil {
			return e
		}
	}
	return shared.Audit(t, u, label, i.Number)
}
func (r *Resource) start(ctx context.Context, x *CheckoutSaleRequest) (response.Response[paymentView], error) {
	var zero response.Response[paymentView]
	if !routing.Authorized(ctx, "order:sale") {
		return zero, fault.Denied()
	}
	if !payment.Online(x.Method) || x.Stamp == "" || r.repo.store.Config.Demo {
		return zero, fault.Invalid("请在正式门店配置线上支付并重新试算")
	}
	if x.Barcode != (x.AuthCode != "") || x.Barcode && !payment.ValidCode(x.Method, x.AuthCode) {
		return zero, fault.Invalid("请扫描所选渠道的顾客付款码")
	}
	var g *payment.Gateway
	var i payment.Intent
	created := false
	_, e := r.repo.store.Write(ctx, 0, func(t *gorm.DB, u shared.User, id *int) error {
		err := t.Where("ticket = ?", x.Ticket).First(&i).Error
		if err == nil {
			if i.Barcode != x.Barcode || i.Staff != u.Name || !sameSale(i.Order, settlement{Ticket: x.Ticket, Method: x.Method, Stamp: x.Stamp, Choice: x.Choice, MemberID: x.MemberID, Note: strings.TrimSpace(x.Note), Discount: x.Discount, Total: x.Total, Paid: x.Paid, Items: x.Items}) {
				return fault.Invalid("订单内容已变，请查单")
			}
			return nil
		}
		if !errors.Is(err, gorm.ErrRecordNotFound) {
			return err
		}
		var shift Shift
		if t.Clauses(clause.Locking{Strength: "UPDATE"}).Where(map[string]any{"staff": u.Name, "end": nil}).First(&shift).Error != nil {
			return fault.Invalid("请先开班")
		}
		if err = noPending(t, u.Name); err != nil {
			return err
		}
		g, err = gateway(t.Clauses(clause.Locking{Strength: "UPDATE"}), x.Method)
		if err != nil {
			return err
		}
		i = payment.Intent{Barcode: x.Barcode, Number: "PG" + rand.Text(), Staff: u.Name, Method: x.Method, Status: payment.Pending, Ticket: x.Ticket}
		created = true
		return settle(t, u, &shift, "sale", settlement{reserve: &i, Ticket: x.Ticket, Method: x.Method, Stamp: x.Stamp, Choice: x.Choice, MemberID: x.MemberID, Note: strings.TrimSpace(x.Note), Discount: x.Discount, Total: x.Total, Paid: x.Paid, Items: x.Items}, id)
	})
	if e != nil {
		return zero, e
	}
	if !created {
		return view(i, "")
	}
	// Never keep an inventory transaction open while calling the payment network.
	ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 12*time.Second)
	defer cancel()
	if i.Barcode {
		result := g.Charge(ctx, i, x.AuthCode, x.deviceIP)
		x.AuthCode = ""
		if result.Status == payment.Closed {
			return r.complete(context.WithoutCancel(ctx), i, result, "付款码不可用或支付被拒绝，请核对后重新扫码")
		}
		return r.complete(context.WithoutCancel(ctx), i, result, "")
	}
	code, e := g.Create(ctx, i)
	if e != nil {
		// The QR was never published. An unsuccessful precreate cannot debit a customer.
		return r.complete(ctx, i, payment.Result{Status: payment.Closed}, "未取得付款二维码，请检查商户参数及签约权限")
	}
	res := r.repo.store.DB.WithContext(ctx).Model(&payment.Intent{}).Where("id = ? AND status = ?", i.ID, payment.Pending).Update("qr", code)
	if res.Error != nil {
		return zero, res.Error
	}
	if res.RowsAffected != 1 {
		return r.status(ctx, &paymentRequest{Ticket: i.Ticket})
	}
	i.QR = code
	return view(i, "")
}
func gateway(t *gorm.DB, method string) (*payment.Gateway, error) {
	var c payment.Channel
	if t.Where("method = ?", method).First(&c).Error != nil || !c.Enabled {
		return nil, fault.Invalid("该渠道未启用，请联系管理员配置支付")
	}
	x, e := c.Settings()
	if e != nil {
		return nil, e
	}
	return payment.Connect(t.Statement.Context, x)
}
func (r *Resource) status(ctx context.Context, x *paymentRequest) (response.Response[paymentView], error) {
	var zero response.Response[paymentView]
	if !routing.Authorized(ctx, "order:sale") {
		return zero, fault.Denied()
	}
	t := r.repo.store.DB.WithContext(ctx)
	var i payment.Intent
	q := t.Where("staff = ?", domain.From(ctx).Actor)
	if x.Ticket == "" {
		q = q.Where("status = ?", payment.Pending)
	} else {
		q = q.Where("ticket = ?", x.Ticket)
	}
	e := q.First(&i).Error
	if errors.Is(e, gorm.ErrRecordNotFound) {
		return view(payment.Intent{}, "")
	}
	if e != nil {
		return zero, e
	}
	if i.Status != payment.Pending {
		return view(i, "")
	}
	if !i.Barcode && i.QR == "" {
		if time.Since(i.CreatedAt) > 30*time.Second {
			return r.complete(ctx, i, payment.Result{Status: payment.Closed}, "下单超时，未展示付款码")
		}
		return view(i, "正在生成二维码")
	}
	g, e := gateway(t, i.Method)
	if e != nil {
		return zero, e
	}
	if i.Barcode && i.Reversing {
		return r.reverse(ctx, i, g)
	}
	result, e := g.Query(ctx, i)
	if e != nil {
		return view(i, e.Error())
	}
	if i.Barcode && result.Status == payment.Pending && (x.Cancel || time.Since(i.CreatedAt) > 2*time.Minute) {
		// Persist the decision before contacting the provider. A concurrent poll must not book a reversed payment.
		res := t.Model(&payment.Intent{}).Where("id = ? AND status = ? AND reversing = ?", i.ID, payment.Pending, false).Update("reversing", true)
		if res.Error != nil {
			return zero, res.Error
		}
		if res.RowsAffected != 1 {
			var current payment.Intent
			if e := t.First(&current, i.ID).Error; e != nil {
				return zero, e
			}
			return view(current, "")
		}
		i.Reversing = true
		return r.reverse(ctx, i, g)
	}
	if !i.Barcode && (x.Cancel || time.Since(i.CreatedAt) >= 5*time.Minute) && result.Status == payment.Pending {
		if err := g.Close(ctx, i); err != nil {
			return view(i, err.Error())
		}
		result = payment.Result{Status: payment.Closed}
	} else if result.Status == payment.Pending {
		return view(i, "")
	}
	return r.complete(ctx, i, result, "")
}

func (r *Resource) complete(ctx context.Context, i payment.Intent, result payment.Result, msg string) (response.Response[paymentView], error) {
	if result.Status == payment.Pending {
		return view(i, msg)
	}
	e := r.repo.store.DB.WithContext(ctx).Transaction(func(t *gorm.DB) error {
		var current payment.Intent
		if e := t.Clauses(clause.Locking{Strength: "UPDATE"}).First(&current, i.ID).Error; e != nil {
			return e
		}
		i = current
		if i.Status != payment.Pending || i.Reversing && result.Status == payment.Paid {
			return nil
		}
		var u shared.User
		if e := t.Where("name = ?", i.Staff).First(&u).Error; e != nil {
			return e
		}
		o := i.Order
		var choice promotion.Choice
		if o.Benefit.Credit > 0 {
			var v promotion.Voucher
			if e := t.Clauses(clause.Locking{Strength: "UPDATE"}).Where("used_by = ?", -i.ID).First(&v).Error; e != nil {
				return e
			}
			if e := t.Model(&v).Update("used_by", 0).Error; e != nil {
				return e
			}
			choice.Coupon = v.Code
		}
		switch result.Status {
		case payment.Closed:
			for _, l := range o.Lines {
				if e := t.Model(&shared.SKU{}).Where("id = ?", l.ID).Update("stock", gorm.Expr("stock + ?", l.Qty)).Error; e != nil {
					return e
				}
			}
			if e := movement(t, u, i, 1, "支付释放"); e != nil {
				return e
			}
		case payment.Paid:
			if result.TradeID == "" {
				return fault.Invalid("缺少渠道流水")
			}
			o.PaymentNo = i.Number
			o.TradeID = result.TradeID
			o.At = time.Now().UTC()
			if e := t.Create(&o).Error; e != nil {
				return e
			}
			if e := promotion.Record(t, &o, choice); e != nil {
				return e
			}
			res := t.Model(&Shift{}).Where(map[string]any{"id": o.ShiftID, "end": nil}).Update("net", gorm.Expr("net + ?", o.Total))
			if res.Error != nil || res.RowsAffected != 1 {
				return fault.Invalid("班次异常，请对账")
			}
			i.OrderID = o.ID
			if e := shared.Audit(t, u, "销售", fmt.Sprintf("#%d %s +%d分 %s", o.ID, o.Method, o.Total, i.Number)); e != nil {
				return e
			}
		default:
			return fault.Invalid("未知支付结果")
		}
		i.QR = ""
		i.Status = result.Status
		return t.Save(&i).Error
	})
	if e != nil {
		return response.Response[paymentView]{}, e
	}
	return view(i, msg)
}

// A verified notification triggers a fresh signed query, never a client-supplied amount.
func (r *Resource) callback(method string) gin.HandlerFunc {
	return func(c *gin.Context) {
		ctx := c.Request.Context()
		t := r.repo.store.DB.WithContext(ctx)
		g, e := gateway(t, method)
		if e != nil {
			c.Status(400)
			return
		}
		number := g.Notification(c.Request)
		var i payment.Intent
		if number == "" || t.Where("number = ? AND method = ?", number, method).First(&i).Error != nil {
			c.Status(400)
			return
		}
		if i.Status != payment.Paid {
			result, e := g.Query(ctx, i)
			if e != nil || result.Status != payment.Paid {
				c.Status(503)
				return
			}
			v, e := r.complete(ctx, i, result, "")
			if e != nil || v.Data.Status != payment.Paid {
				c.Status(503)
				return
			}
		}
		if method == payment.Wechat {
			c.Status(204)
		} else {
			c.String(200, "success")
		}
	}
}

func (r *Resource) reverse(ctx context.Context, i payment.Intent, g *payment.Gateway) (response.Response[paymentView], error) {
	if !g.ReverseCharge(ctx, i) {
		return view(i, "撤销处理中，请继续查单")
	}
	return r.complete(ctx, i, payment.Result{Status: payment.Closed}, "已撤销付款码交易")
}
