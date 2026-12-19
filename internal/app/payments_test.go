package app

import (
	"crypto"
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"crypto/x509"
	"encoding/base64"
	"encoding/json"
	"encoding/pem"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/cng1985/posgo/internal/modules/payment"
	"github.com/cng1985/posgo/internal/modules/promotion"
	"github.com/cng1985/posgo/internal/platform/config"
	"github.com/cng1985/posgo/internal/platform/response"
)

// Only the HTTP transport is replaced. The SDKs still sign and verify actual wire messages.
type paymentWire struct {
	key              *rsa.PrivateKey
	number           string
	amount           int
	badSign          bool
	code, refundNo   string
	charges, refunds int
	refundDone       bool
}

func (w *paymentWire) sign(s string) string {
	if w.badSign {
		s += "invalid"
	}
	h := sha256.Sum256([]byte(s))
	b, e := rsa.SignPKCS1v15(rand.Reader, w.key, crypto.SHA256, h[:])
	if e != nil {
		panic(e)
	}
	return base64.StdEncoding.EncodeToString(b)
}
func (w *paymentWire) RoundTrip(r *http.Request) (*http.Response, error) {
	h := http.Header{}
	h.Set("Content-Type", "application/json")
	var body string
	switch r.URL.Hostname() {
	case "api.mch.weixin.qq.com":
		if !strings.HasPrefix(r.Header.Get("Authorization"), "WECHATPAY2-") {
			return nil, fmt.Errorf("missing signing")
		}
		if strings.HasPrefix(r.URL.Path, "/v3/refund/domestic/refunds") {
			if r.Method == "POST" {
				var x struct {
					No    string `json:"out_refund_no"`
					Trade string `json:"transaction_id"`
				}
				json.NewDecoder(r.Body).Decode(&x)
				if x.Trade != "wx-test" || x.No == "" {
					return nil, fmt.Errorf("refund reference")
				}
				w.refunds++
				w.refundNo = x.No
			} else if !strings.HasSuffix(r.URL.Path, "/"+w.refundNo) {
				return nil, fmt.Errorf("refund query")
			}
			state := "PROCESSING"
			if w.refundDone {
				state = "SUCCESS"
			}
			body = fmt.Sprintf(`{"refund_id":"wx-r","transaction_id":"wx-test","out_trade_no":"%s","out_refund_no":"%s","status":"%s","amount":{"total":890,"refund":%d,"currency":"CNY"}}`, w.number, w.refundNo, state, w.amount)
		} else if strings.HasSuffix(r.URL.Path, "/reverse") {
			body = fmt.Sprintf(`{"appid":"wx12345","mchid":"1234567890","out_trade_no":"%s"}`, w.number)
		} else if r.Method == "POST" {
			var v struct {
				Number string `json:"out_trade_no"`
				Payer  struct {
					Code string `json:"auth_code"`
				} `json:"payer"`
			}
			json.NewDecoder(r.Body).Decode(&v)
			w.number = v.Number
			body = `{"code_url":"weixin://wxpay/test"}`
			if r.URL.Path == "/v3/pay/transactions/codepay" {
				w.code = v.Payer.Code
				w.charges++
				body = fmt.Sprintf(`{"appid":"wx12345","mchid":"1234567890","trade_state":"USERPAYING","out_trade_no":"%s"}`, w.number)
			}
		} else {
			body = fmt.Sprintf(`{"appid":"wx12345","mchid":"1234567890","trade_state":"SUCCESS","out_trade_no":"%s","transaction_id":"wx-test","amount":{"total":%d,"currency":"CNY"}}`, w.number, w.amount)
		}
		if r.Method == "GET" && w.amount == 0 {
			body = fmt.Sprintf(`{"appid":"wx12345","mchid":"1234567890","trade_state":"USERPAYING","out_trade_no":"%s"}`, w.number)
		}
		ts := fmt.Sprint(time.Now().Unix())
		h.Set("Wechatpay-Timestamp", ts)
		h.Set("Wechatpay-Nonce", "test")
		h.Set("Wechatpay-Serial", "PUB_KEY_ID_TEST")
		h.Set("Wechatpay-Signature", w.sign(ts+"\ntest\n"+body+"\n"))
	case "openapi.alipay.com":
		if r.FormValue("sign") == "" {
			return nil, fmt.Errorf("missing signing")
		}
		var x struct {
			Code   string `json:"auth_code"`
			Trade  string `json:"trade_no"`
			Refund string `json:"out_request_no"`
			Number string `json:"out_trade_no"`
		}
		json.Unmarshal([]byte(r.FormValue("biz_content")), &x)
		if x.Number != "" {
			w.number = x.Number
		}
		method := r.FormValue("method")
		var data string
		switch method {
		case "alipay.trade.pay":
			w.code = x.Code
			w.charges++
			data = fmt.Sprintf(`{"code":"10003","msg":"user paying","trade_no":"ali-test","out_trade_no":"%s","total_amount":"8.90"}`, w.number)
		case "alipay.trade.cancel":
			data = fmt.Sprintf(`{"code":"10000","out_trade_no":"%s","retry_flag":"N","action":"close"}`, w.number)
		case "alipay.trade.refund", "alipay.trade.fastpay.refund.query":
			if x.Trade != "ali-test" || x.Refund == "" {
				return nil, fmt.Errorf("refund reference")
			}
			if method == "alipay.trade.refund" {
				w.refunds++
				w.refundNo = x.Refund
			}
			status := ""
			if w.refundDone {
				status = "REFUND_SUCCESS"
			}
			data = fmt.Sprintf(`{"code":"10000","trade_no":"ali-test","out_trade_no":"%s","out_request_no":"%s","refund_amount":"%d.%02d","refund_status":"%s"}`, w.number, w.refundNo, w.amount/100, w.amount%100, status)
		case "alipay.trade.precreate":
			data = fmt.Sprintf(`{"code":"10000","out_trade_no":"%s","qr_code":"https://qr.alipay.com/test"}`, w.number)
		case "alipay.trade.close":
			data = fmt.Sprintf(`{"code":"10000","out_trade_no":"%s"}`, w.number)
		default:
			status := "TRADE_SUCCESS"
			if w.amount == 0 {
				status = "WAIT_BUYER_PAY"
			}
			data = fmt.Sprintf(`{"code":"10000","out_trade_no":"%s","trade_no":"ali-test","trade_status":"%s","total_amount":"%d.%02d"}`, w.number, status, w.amount/100, w.amount%100)
		}
		body = fmt.Sprintf(`{"%s_response":%s,"sign":"%s"}`, strings.ReplaceAll(method, ".", "_"), data, w.sign(data))
	default:
		return nil, fmt.Errorf("unexpected host")
	}
	return &http.Response{StatusCode: 200, Header: h, Body: io.NopCloser(strings.NewReader(body)), Request: r}, nil
}

func TestPaymentGateways(t *testing.T) {
	cfg := &config.Config{}
	cfg.Database.Driver = "sqlite"
	cfg.Database.SQLite.Path = ":memory:"
	r, e := harness(cfg, "", true)
	if e != nil {
		t.Fatal(e)
	}
	db, _ := r.DB.DB()
	defer db.Close()
	var u User
	if e = r.DB.Where("name = ?", "小林").First(&u).Error; e != nil {
		t.Fatal(e)
	}
	admin := adminUser(t, r)
	t.Setenv("POS_PAYMENT_KEY", base64.StdEncoding.EncodeToString(make([]byte, 32)))
	priv, _ := rsa.GenerateKey(rand.Reader, 2048)
	platform, _ := rsa.GenerateKey(rand.Reader, 2048)
	key, _ := x509.MarshalPKCS8PrivateKey(priv)
	pub, _ := x509.MarshalPKIXPublicKey(&platform.PublicKey)
	w := &paymentWire{key: platform}
	orig := http.DefaultTransport
	http.DefaultTransport = w
	defer func() { http.DefaultTransport = orig }()
	var id response.Response[int]
	var result response.Response[struct {
		Status, Image, Message string
		OrderID                int
	}]
	for n, m := range []string{payment.Wechat, payment.Alipay, payment.Alipay} {
		cfg := payment.Settings{Method: m, Enabled: true, AppID: "wx12345", Merchant: "1234567890", Serial: "AAAAAA", PublicID: "PUB_KEY_ID_TEST", NotifyBase: "https://shop.example.com", APIKey: strings.Repeat("x", 32), PrivateKey: string(pem.EncodeToMemory(&pem.Block{Type: "PRIVATE KEY", Bytes: key})), PublicKey: string(pem.EncodeToMemory(&pem.Block{Type: "PUBLIC KEY", Bytes: pub}))}
		if n < 2 {
			if r.call(u, "payments/save", cfg, &id) == nil {
				t.Fatal("cashier configured channel")
			}
			if e = r.call(admin, "payments/save", cfg, &id); e != nil {
				t.Fatal(m, e)
			}
			var settings response.Response[payment.ConfigView]
			if e = r.call(admin, "payments/settings", struct{}{}, &settings); e != nil || len(settings.Data.Channels) != n+1 {
				t.Fatal(e)
			}
			for _, v := range settings.Data.Channels {
				if v.PrivateKey != "" || v.APIKey != "" {
					t.Fatal("leaked credentials")
				}
			}
		}
		ticket := fmt.Sprintf("payment-%d", n)
		_, sale := quoted(t, r, u, promotion.QuoteRequest{Method: m, Items: []Line{{ID: 1, Qty: 1, Price: 890}}}, ticket)
		if r.call(u, "sale", sale, &id) == nil {
			t.Fatal("manual bypass")
		}
		if e = r.call(u, "payments/start", sale, &result); e != nil || result.Data.Status != "pending" || !strings.HasPrefix(result.Data.Image, "data:image/png;base64,") {
			t.Fatal(m, e, result.Data.Message)
		}
		if e = r.call(u, "payments/start", sale, &result); e != nil {
			t.Fatal("retry", e)
		}
		if _, e = r.write(u, "close", Request{ID: 1}); e == nil {
			t.Fatal("pending shift closed")
		}
		w.amount = 891
		if e = r.call(u, "payments/status", sale, &result); e != nil || result.Data.Status != "pending" {
			t.Fatal("wrong amount", e)
		}
		w.amount = 890
		w.badSign = true
		if e = r.call(u, "payments/status", sale, &result); e != nil || result.Data.Status != "pending" {
			t.Fatal("invalid signature", e)
		}
		w.badSign = false
		if n == 2 {
			w.amount = 0
			sale["Cancel"] = true
		} else if n == 0 {
			block, _ := aes.NewCipher([]byte(cfg.APIKey))
			aead, _ := cipher.NewGCM(block)
			nonce := "testnonce123"
			encrypted := aead.Seal(nil, []byte(nonce), []byte(fmt.Sprintf(`{"out_trade_no":"%s"}`, w.number)), []byte("transaction"))
			body := fmt.Sprintf(`{"event_type":"TRANSACTION.SUCCESS","resource":{"algorithm":"AEAD_AES_256_GCM","associated_data":"transaction","nonce":"%s","ciphertext":"%s"}}`, nonce, base64.StdEncoding.EncodeToString(encrypted))
			for j := 0; j < 3; j++ {
				req := httptest.NewRequest("POST", "/api/payments/notify/wechat", strings.NewReader(body))
				ts := fmt.Sprint(time.Now().Unix())
				req.Header.Set("Wechatpay-Timestamp", ts)
				req.Header.Set("Wechatpay-Nonce", "test")
				req.Header.Set("Wechatpay-Serial", cfg.PublicID)
				sig := w.sign(ts + "\ntest\n" + body + "\n")
				if j == 0 {
					sig = "invalid"
				}
				req.Header.Set("Wechatpay-Signature", sig)
				rec := httptest.NewRecorder()
				r.Router().ServeHTTP(rec, req)
				if (rec.Code == 204) != (j > 0) {
					t.Fatal("wechat notify", rec.Code, j)
				}
			}
		} else if n == 1 {
			for j := 0; j < 3; j++ {
				form := url.Values{"app_id": {cfg.AppID}, "out_trade_no": {w.number}}
				sig := w.sign(form.Encode())
				if j == 0 {
					sig = "invalid"
				}
				form.Set("sign", sig)
				req := httptest.NewRequest("POST", "/api/payments/notify/alipay", strings.NewReader(form.Encode()))
				req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
				rec := httptest.NewRecorder()
				r.Router().ServeHTTP(rec, req)
				if (rec.Code == 200) != (j > 0) {
					t.Fatal("notify", rec.Code, j)
				}
			}
		}
		for range 2 {
			if e = r.call(u, "payments/status", sale, &result); e != nil {
				t.Fatal(e)
			}
		}
		if n == 2 && result.Data.Status != "closed" || n < 2 && result.Data.Status != "paid" {
			t.Fatal(m, result.Data.Status, result.Data.Message)
		}
		s, e := r.state(u)
		k := min(n+1, 2)
		if e != nil || len(s.Orders) != k || s.Products[0].Stock != 20-k || s.Shifts[0].Net != 890*k || s.Orders[0].TradeID == "" {
			t.Fatal("incorrect settlement", e)
		}
	}

	a := campaign("voucher", promotion.Tier{Min: 800, Value: 100})
	if e = r.call(admin, "promotions/save", a, &id); e != nil {
		t.Fatal(e)
	}
	for n, method := range []string{payment.Wechat, payment.Alipay} {
		code := []string{"131234567890123456", "281234567890123456"}[n]
		for _, cancel := range []bool{true, false} {
			ticket := fmt.Sprintf("scan-%d-%t", n, cancel)
			_, sale := quoted(t, r, u, promotion.QuoteRequest{Method: method, Items: []Line{{ID: 1, Qty: 1, Price: 890}}}, ticket)
			sale["Barcode"] = true
			sale["AuthCode"] = "123"
			if r.call(u, "payments/start", sale, &result) == nil {
				t.Fatal("invalid code")
			}
			sale["AuthCode"] = code
			w.amount = 0
			w.charges = 0
			for range 2 {
				if e = r.call(u, "payments/start", sale, &result); e != nil || result.Data.Status != "pending" || result.Data.Image != "" {
					t.Fatal(method, e, result.Data.Status)
				}
			}
			if w.code != code || w.charges != 1 {
				t.Fatal("charge or retry invalid", w.charges)
			}
			if !cancel {
				w.amount = 890
			}
			if e = r.call(u, "payments/status", map[string]any{"Ticket": ticket, "Cancel": cancel}, &result); e != nil {
				t.Fatal(e)
			}
			if cancel {
				if result.Data.Status != "closed" {
					t.Fatal("reversal", method, result.Data.Status)
				}
				continue
			}
			if result.Data.Status != "paid" {
				t.Fatal("charge not confirmed", method, result.Data.Status)
			}
			s0, e := r.state(u)
			if e != nil || s0.Orders[0].Benefit.IssuedCode == "" {
				t.Fatal("missing voucher", e)
			}
			req := map[string]any{"ID": result.Data.OrderID, "Note": "测试退货"}
			if r.call(u, "refund", req, &id) == nil {
				t.Fatal("manual refund bypass")
			}
			var refund response.Response[struct {
				Number string
				Done   bool
			}]
			w.refunds = 0
			w.refundDone = false
			if e = r.call(u, "payments/refund", req, &refund); e != nil || refund.Data.Done || w.refunds != 1 || w.refundNo != refund.Data.Number {
				t.Fatal("submit", method, e, w.refunds)
			}
			var voucher promotion.Voucher
			if e = r.DB.Where("issuer = ?", result.Data.OrderID).First(&voucher).Error; e != nil || !voucher.Void {
				t.Fatal("refund voucher not frozen", e)
			}
			w.refundDone = true
			w.amount = 890
			w.badSign = true
			if e = r.call(u, "payments/refund", req, &refund); e != nil || refund.Data.Done {
				t.Fatal("invalid refund signature", e)
			}
			w.badSign = false
			w.amount = 889
			if e = r.call(u, "payments/refund", req, &refund); e != nil || refund.Data.Done {
				t.Fatal("amount", e)
			}
			s, e := r.state(u)
			if e != nil || s.Products[0].Stock != 17 || s.Shifts[0].Net != 2670 || s.Orders[0].Refund != nil {
				t.Fatal("premature reversal", e)
			}
			w.amount = 890
			req["Query"] = true
			for range 2 {
				if e = r.call(u, "payments/refund", req, &refund); e != nil || !refund.Data.Done || w.refunds != 1 {
					t.Fatal("query", method, e, refund, w.refunds)
				}
			}
			s, e = r.state(u)
			if e != nil || s.Products[0].Stock != 18 || s.Shifts[0].Net != 1780 || s.Orders[0].Refund == nil {
				t.Fatal("refund", e)
			}
			raw, _ := json.Marshal(s)
			if strings.Contains(string(raw), code) {
				t.Fatal("stored auth code")
			}
		}
	}
}
