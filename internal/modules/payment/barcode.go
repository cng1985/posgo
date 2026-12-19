package payment

import (
	"context"
	"errors"
	"fmt"
	"regexp"

	"github.com/smartwalle/alipay/v3"
	"github.com/wechatpay-apiv3/wechatpay-go/core"
	"github.com/wechatpay-apiv3/wechatpay-go/services/payments"
)

var codes = map[string]*regexp.Regexp{
	Wechat: regexp.MustCompile("^1[0-5][0-9]{16}$"),
	Alipay: regexp.MustCompile("^2[5-9][0-9]{14,22}$"),
}

func ValidCode(method, code string) bool { return Online(method) && codes[method].MatchString(code) }
func yuan(cents int) string              { return fmt.Sprintf("%d.%02d", cents/100, cents%100) }

// Charge is called once per reserved intent. Only a verified result can settle it.
// Never log or persist the payment code or return a raw provider error.
func (g *Gateway) Charge(ctx context.Context, i Intent, code, ip string) Result {
	pending := Result{Status: Pending}
	if g.wx != nil {
		store := g.cfg.StoreID
		if store == "" {
			store = "0001"
		}
		body := map[string]any{
			"appid": g.cfg.AppID, "mchid": g.cfg.Merchant, "out_trade_no": i.Number, "description": "门店消费",
			"amount":     map[string]any{"total": i.Order.Total, "currency": "CNY"},
			"payer":      map[string]string{"auth_code": code},
			"scene_info": map[string]any{"device_ip": ip, "device_id": fmt.Sprintf("POS%d", i.Order.ShiftID), "store_info": map[string]string{"id": store}},
		}
		res, e := g.wx.Client.Post(ctx, "https://api.mch.weixin.qq.com/v3/pay/transactions/codepay", body)
		if e != nil {
			var api *core.APIError
			if errors.As(e, &api) && api.StatusCode >= 400 && api.StatusCode < 500 {
				switch api.Code {
				case "AUTH_CODE_INVALID", "AUTH_CODE_EXPIRE", "AUTH_CODE_ERROR", "AUTHCODEEXPIRE", "AUTH_CODE_INVALID_OR_EXPIRED", "NOTENOUGH", "PARAM_ERROR", "NO_AUTH", "APPID_MCHID_NOT_MATCH", "RULELIMIT", "BANKERROR_NOTENOUGH", "SIGN_ERROR", "INVALID_REQUEST", "MCH_NOT_EXISTS", "ORDER_CLOSED":
					return Result{Status: Closed}
				}
			}
			return pending
		}
		var tx payments.Transaction
		if core.UnMarshalResponse(res.Response, &tx) == nil {
			if result, e := g.wechatResult(i, &tx); e == nil {
				return result
			}
		}
		return pending
	}
	r, e := g.ali.TradePay(ctx, alipay.TradePay{Trade: alipay.Trade{Subject: "门店消费", OutTradeNo: i.Number, TotalAmount: yuan(i.Order.Total), ProductCode: "FACE_TO_FACE_PAYMENT", TimeoutExpress: "2m"}, Scene: "bar_code", AuthCode: code})
	if e == nil && r != nil {
		// IsSuccess also accepts 10003 (payment in progress).
		if r.Code == alipay.CodeSuccess {
			result, err := aliResult(i, &alipay.TradeQueryRsp{TradeStatus: "TRADE_SUCCESS", TradeNo: r.TradeNo, OutTradeNo: r.OutTradeNo, TotalAmount: r.TotalAmount})
			if err == nil {
				return result
			}
		}
		switch r.Code {
		case "40001", "40002", "40006":
			return Result{Status: Closed}
		case "40004":
			switch r.SubCode {
			case "ACQ.PAYMENT_AUTH_CODE_INVALID", "ACQ.PAYMENT_AUTH_CODE_EXPIRED", "ACQ.BUYER_BALANCE_NOT_ENOUGH", "ACQ.TRADE_HAS_CLOSE", "ACQ.ACCESS_FORBIDDEN", "ACQ.BUYER_ENABLE_STATUS_ABNORMAL", "ACQ.INVALID_PARAMETER", "ACQ.PAYMENT_FAIL", "ACQ.NOT_SUPPORT_PAYMENT_INSTALMENT", "ACQ.SELLER_NOT_EXIST":
				return Result{Status: Closed}
			}
		}
	}
	return pending
}

func (g *Gateway) ReverseCharge(ctx context.Context, i Intent) bool {
	if g.wx != nil {
		res, e := g.wx.Client.Post(ctx, "https://api.mch.weixin.qq.com/v3/pay/transactions/out-trade-no/"+i.Number+"/reverse", map[string]string{"mchid": g.cfg.Merchant, "appid": g.cfg.AppID})
		if e != nil {
			return false
		}
		var reply struct {
			Merchant string `json:"mchid"`
			Number   string `json:"out_trade_no"`
			App      string `json:"appid"`
		}
		return core.UnMarshalResponse(res.Response, &reply) == nil && reply.Merchant == g.cfg.Merchant && reply.Number == i.Number && reply.App == g.cfg.AppID
	}
	r, e := g.ali.TradeCancel(ctx, alipay.TradeCancel{OutTradeNo: i.Number})
	return e == nil && r != nil && r.Code == alipay.CodeSuccess && r.OutTradeNo == i.Number && r.RetryFlag != "Y"
}
