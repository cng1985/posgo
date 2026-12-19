package payment

import (
	"context"
	"github.com/cng1985/posgo/internal/modules/shared"
	"github.com/shopspring/decimal"
	"github.com/smartwalle/alipay/v3"
	"github.com/wechatpay-apiv3/wechatpay-go/core"
	refund "github.com/wechatpay-apiv3/wechatpay-go/services/refunddomestic"
)

// Refund uses the original provider transaction and one stable request number,
// including after a timeout. A successful HTTP response alone is insufficient.
func (g *Gateway) Refund(ctx context.Context, o shared.Order, submit bool) bool {
	if g.wx != nil {
		svc := refund.RefundsApiService{Client: g.wx.Client}
		var r *refund.Refund
		var err error
		if submit {
			r, _, err = svc.Create(ctx, refund.CreateRequest{TransactionId: &o.TradeID, OutRefundNo: &o.RefundNo, Reason: &o.Reason, Amount: &refund.AmountReq{Total: core.Int64(int64(o.Total)), Refund: core.Int64(int64(o.Total)), Currency: core.String("CNY")}})
		} else {
			r, _, err = svc.QueryByOutRefundNo(ctx, refund.QueryByOutRefundNoRequest{OutRefundNo: &o.RefundNo})
		}
		return err == nil && r != nil && r.OutRefundNo != nil && *r.OutRefundNo == o.RefundNo && r.TransactionId != nil && *r.TransactionId == o.TradeID && r.OutTradeNo != nil && *r.OutTradeNo == o.PaymentNo && r.Status != nil && *r.Status == "SUCCESS" && r.Amount != nil && r.Amount.Refund != nil && *r.Amount.Refund == int64(o.Total) && r.Amount.Total != nil && *r.Amount.Total == int64(o.Total) && r.Amount.Currency != nil && *r.Amount.Currency == "CNY"
	}
	matches := func(value string) bool {
		amount, e := decimal.NewFromString(value)
		return e == nil && amount.Equal(decimal.New(int64(o.Total), -2))
	}
	if submit {
		r, e := g.ali.TradeRefund(ctx, alipay.TradeRefund{TradeNo: o.TradeID, OutRequestNo: o.RefundNo, RefundAmount: yuan(o.Total), RefundReason: o.Reason})
		if e == nil && r != nil && r.Code == alipay.CodeSuccess && r.FundChange == "Y" && r.TradeNo == o.TradeID && r.OutTradeNo == o.PaymentNo && matches(r.RefundFee) {
			return true
		}
	}
	r, e := g.ali.TradeFastPayRefundQuery(ctx, alipay.TradeFastPayRefundQuery{TradeNo: o.TradeID, OutRequestNo: o.RefundNo})
	return e == nil && r != nil && r.Code == alipay.CodeSuccess && r.RefundStatus == "REFUND_SUCCESS" && r.TradeNo == o.TradeID && r.OutTradeNo == o.PaymentNo && r.OutRequestNo == o.RefundNo && matches(r.RefundAmount)
}
