package payment

import (
	"context"
	"fmt"
	"net/http"
	"net/url"
	"regexp"
	"strings"
	"time"

	fault "github.com/cng1985/posgo/internal/platform/errors"
	"github.com/shopspring/decimal"
	"github.com/smartwalle/alipay/v3"
	"github.com/wechatpay-apiv3/wechatpay-go/core"
	"github.com/wechatpay-apiv3/wechatpay-go/core/auth/verifiers"
	"github.com/wechatpay-apiv3/wechatpay-go/core/notify"
	"github.com/wechatpay-apiv3/wechatpay-go/core/option"
	"github.com/wechatpay-apiv3/wechatpay-go/services/payments"
	"github.com/wechatpay-apiv3/wechatpay-go/services/payments/native"
	"github.com/wechatpay-apiv3/wechatpay-go/utils"
)

const (
	Pending = "pending"
	Paid    = "paid"
	Closed  = "closed"
)

type Gateway struct {
	cfg     Settings
	wx      *native.NativeApiService
	ali     *alipay.Client
	handler *notify.Handler
}

var identifier = regexp.MustCompile("^[A-Za-z0-9_]{5,80}$")

func Connect(ctx context.Context, x Settings) (*Gateway, error) {
	g := &Gateway{cfg: x}
	u, e := url.Parse(x.NotifyBase)
	if e != nil || u.Scheme != "https" || u.Hostname() == "" || u.User != nil || u.RawQuery != "" || u.Fragment != "" || !identifier.MatchString(x.AppID) {
		return nil, fault.Invalid("请填写 AppID 和公网 HTTPS 回调根地址")
	}
	g.cfg.NotifyBase = strings.TrimRight(x.NotifyBase, "/")
	if x.Method == Wechat {
		if !identifier.MatchString(x.Merchant) || !identifier.MatchString(x.Serial) || !identifier.MatchString(x.PublicID) || !strings.HasPrefix(x.PublicID, "PUB_KEY_ID_") || len(x.APIKey) != 32 {
			return nil, fault.Invalid("请核对商户号、证书序列号、公钥 ID 和 32 字节 APIv3 密钥")
		}
		priv, e := utils.LoadPrivateKey(x.PrivateKey)
		if e != nil || priv.N.BitLen() < 2048 {
			return nil, fault.Invalid("请填写微信商户 PKCS#8 私钥 PEM")
		}
		pub, e := utils.LoadPublicKey(x.PublicKey)
		if e != nil || pub.N.BitLen() < 2048 {
			return nil, fault.Invalid("请填写微信支付平台公钥 PEM")
		}
		client, e := core.NewClient(ctx, option.WithWechatPayPublicKeyAuthCipher(x.Merchant, x.Serial, priv, x.PublicID, pub))
		if e != nil {
			return nil, fault.Invalid("微信支付初始化失败")
		}
		g.wx = &native.NativeApiService{Client: client}
		g.handler, e = notify.NewRSANotifyHandler(x.APIKey, verifiers.NewSHA256WithRSAPubkeyVerifier(x.PublicID, *pub))
		if e != nil {
			return nil, fault.Invalid("微信通知配置无效")
		}
	} else if x.Method == Alipay {
		g.ali, e = alipay.New(x.AppID, x.PrivateKey, true)
		if e != nil || g.ali.LoadAliPayPublicKey(x.PublicKey) != nil {
			return nil, fault.Invalid("请检查支付宝 RSA2 应用私钥与支付宝公钥")
		}
	} else {
		return nil, fault.Invalid("不支持该渠道")
	}
	return g, nil
}

func (g *Gateway) Create(ctx context.Context, i Intent) (string, error) {
	x := g.cfg
	if g.wx != nil {
		expiry := i.CreatedAt.Add(5 * time.Minute)
		r, _, e := g.wx.Prepay(ctx, native.PrepayRequest{Appid: &x.AppID, Mchid: &x.Merchant, Description: core.String("门店消费"), OutTradeNo: &i.Number, NotifyUrl: core.String(x.NotifyBase + "/api/payments/notify/wechat"), TimeExpire: &expiry, Amount: &native.Amount{Total: core.Int64(int64(i.Order.Total)), Currency: core.String("CNY")}})
		if e == nil && r != nil && r.CodeUrl != nil && strings.HasPrefix(*r.CodeUrl, "weixin://") {
			return *r.CodeUrl, nil
		}
	} else {
		r, e := g.ali.TradePreCreate(ctx, alipay.TradePreCreate{Trade: alipay.Trade{Subject: "门店消费", OutTradeNo: i.Number, TotalAmount: fmt.Sprintf("%d.%02d", i.Order.Total/100, i.Order.Total%100), ProductCode: "FACE_TO_FACE_PAYMENT", TimeExpire: i.CreatedAt.Add(5 * time.Minute).In(time.FixedZone("CST", 8*3600)).Format(time.DateTime), NotifyURL: x.NotifyBase + "/api/payments/notify/alipay"}})
		if e == nil && r != nil && r.Code == alipay.CodeSuccess && r.OutTradeNo == i.Number && r.QRCode != "" {
			return r.QRCode, nil
		}
	}
	return "", fault.Invalid("未取得支付码，请核对商户配置并查单")
}

type Result struct{ Status, TradeID string }

func (g *Gateway) Query(ctx context.Context, i Intent) (Result, error) {
	if g.wx != nil {
		r, _, e := g.wx.QueryOrderByOutTradeNo(ctx, native.QueryOrderByOutTradeNoRequest{OutTradeNo: &i.Number, Mchid: &g.cfg.Merchant})
		if e == nil && r != nil {
			return g.wechatResult(i, r)
		}
	} else {
		r, e := g.ali.TradeQuery(ctx, alipay.TradeQuery{OutTradeNo: i.Number})
		if e == nil && r != nil {
			if r.SubCode == "ACQ.TRADE_NOT_EXIST" {
				// Before the buyer scans, Alipay may have no trade to close. Require a
				// signed negative query after the absolute payment deadline and grace period.
				if time.Since(i.CreatedAt) > 6*time.Minute {
					return Result{Status: Closed}, nil
				}
				return Result{Status: Pending}, nil
			}
			if r.Code == alipay.CodeSuccess {
				return aliResult(i, r)
			}
		}
	}
	return Result{}, fault.Invalid("暂时无法核实支付结果，请继续查单，勿重复收款")
}
func (g *Gateway) wechatResult(i Intent, r *payments.Transaction) (Result, error) {
	if r.OutTradeNo == nil || *r.OutTradeNo != i.Number || r.Mchid == nil || *r.Mchid != g.cfg.Merchant || r.Appid == nil || *r.Appid != g.cfg.AppID || r.TradeState == nil {
		return Result{}, fault.Invalid("微信商户或订单不匹配")
	}
	switch *r.TradeState {
	case "SUCCESS":
		if r.Amount == nil || r.Amount.Total == nil || *r.Amount.Total != int64(i.Order.Total) || r.Amount.Currency == nil || *r.Amount.Currency != "CNY" || r.TransactionId == nil || *r.TransactionId == "" {
			return Result{}, fault.Invalid("微信流水或金额异常，请对账")
		}
		return Result{Paid, *r.TransactionId}, nil
	case "CLOSED", "REVOKED", "PAYERROR":
		return Result{Status: Closed}, nil
	}
	return Result{Status: Pending}, nil
}
func aliResult(i Intent, r *alipay.TradeQueryRsp) (Result, error) {
	if r.OutTradeNo != i.Number {
		return Result{}, fault.Invalid("支付宝订单不匹配")
	}
	switch r.TradeStatus {
	case "TRADE_SUCCESS", "TRADE_FINISHED":
		n, e := decimal.NewFromString(r.TotalAmount)
		if e != nil || !n.Equal(decimal.New(int64(i.Order.Total), -2)) || r.TradeNo == "" || r.TransCurrency != "" && r.TransCurrency != "CNY" {
			return Result{}, fault.Invalid("支付宝流水或金额异常，请对账")
		}
		return Result{Paid, r.TradeNo}, nil
	case "TRADE_CLOSED":
		return Result{Status: Closed}, nil
	}
	return Result{Status: Pending}, nil
}
func (g *Gateway) Close(ctx context.Context, i Intent) error {
	if g.wx != nil {
		_, e := g.wx.CloseOrder(ctx, native.CloseOrderRequest{OutTradeNo: &i.Number, Mchid: &g.cfg.Merchant})
		if e == nil {
			return nil
		}
	} else {
		r, e := g.ali.TradeClose(ctx, alipay.TradeClose{OutTradeNo: i.Number})
		if e == nil && r != nil && r.Code == alipay.CodeSuccess && r.OutTradeNo == i.Number {
			return nil
		}
	}
	return fault.Invalid("尚未确认关单，请继续查询，勿重复收款")
}
func (g *Gateway) Notification(req *http.Request) string {
	if g.wx != nil {
		var tx payments.Transaction
		n, e := g.handler.ParseNotifyRequest(req.Context(), req, &tx)
		if e == nil && n.EventType == "TRANSACTION.SUCCESS" && tx.OutTradeNo != nil {
			return *tx.OutTradeNo
		}
	} else if req.ParseForm() == nil && req.PostForm.Get("alipay_cert_sn") == "" {
		n, e := g.ali.DecodeNotification(req.Context(), req.PostForm)
		if e == nil && n != nil && n.AppId == g.cfg.AppID {
			return n.OutTradeNo
		}
	}
	return ""
}
