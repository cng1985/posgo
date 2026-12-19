package payment

import (
	"context"
	"crypto/aes"
	"crypto/cipher"
	"encoding/base64"
	"encoding/json"
	"errors"
	"os"
	"strings"

	"github.com/cng1985/posgo/internal/modules/shared"
	fault "github.com/cng1985/posgo/internal/platform/errors"
	"github.com/cng1985/posgo/internal/platform/response"
	"github.com/cng1985/posgo/internal/platform/routing"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type Settings struct {
	StoreID, Method, AppID, Merchant, Serial, PublicID, PublicKey, PrivateKey, APIKey, NotifyBase string
	Version                                                                                       int
	Enabled, HasPrivate                                                                           bool
}

func vault() (cipher.AEAD, error) {
	key, e := base64.StdEncoding.DecodeString(os.Getenv("POS_PAYMENT_KEY"))
	if e != nil || len(key) != 32 {
		return nil, fault.Invalid("服务器需配置 POS_PAYMENT_KEY")
	}
	block, e := aes.NewCipher(key)
	if e != nil {
		return nil, e
	}
	return cipher.NewGCMWithRandomNonce(block)
}
func (c Channel) Settings() (Settings, error) {
	var x Settings
	a, e := vault()
	if e != nil {
		return x, e
	}
	raw, e := base64.StdEncoding.DecodeString(c.Ciphertext)
	if e == nil {
		raw, e = a.Open(nil, nil, raw, []byte(c.Method))
	}
	if e != nil || json.Unmarshal(raw, &x) != nil || x.Method != c.Method {
		return Settings{}, fault.Invalid("支付密钥无法解密，请检查服务器配置")
	}
	x.Version = c.Version
	x.Enabled = c.Enabled
	return x, nil
}

type Controller struct{ store *shared.Store }

func NewController(s *shared.Store) *Controller { return &Controller{s} }
func (c *Controller) Register(r routing.Routes) {
	r.Manage("payments/settings", "payment:manage", routing.Handler(c.settings))
	r.Manage("payments/save", "payment:manage", routing.Handler(c.save))
}

type ConfigView struct {
	Ready    bool
	Channels []Settings
}

func (c *Controller) settings(ctx context.Context, _ *struct{}) (response.Response[ConfigView], error) {
	var zero response.Response[ConfigView]
	if !routing.Authorized(ctx, "payment:manage") {
		return zero, fault.Denied()
	}
	_, err := vault()
	v := ConfigView{Ready: err == nil && !c.store.Config.Demo}
	var rows []Channel
	if e := c.store.DB.WithContext(ctx).Find(&rows).Error; e != nil {
		return zero, e
	}
	for _, row := range rows {
		x, e := row.Settings()
		if e != nil {
			return zero, e
		}
		x.PrivateKey = ""
		x.APIKey = ""
		x.HasPrivate = true
		v.Channels = append(v.Channels, x)
	}
	return response.OK(v), nil
}
func (c *Controller) save(ctx context.Context, x *Settings) (response.Response[int], error) {
	var zero response.Response[int]
	if !routing.Authorized(ctx, "payment:manage") || c.store.Config.Demo {
		return zero, fault.Denied()
	}
	if !Online(x.Method) {
		return zero, fault.Invalid("未知支付方式")
	}
	a, e := vault()
	if e != nil {
		return zero, e
	}
	return c.store.Write(ctx, 0, func(t *gorm.DB, u shared.User, id *int) error {
		var row Channel
		e := t.Clauses(clause.Locking{Strength: "UPDATE"}).Where("method = ?", x.Method).First(&row).Error
		if e != nil && !errors.Is(e, gorm.ErrRecordNotFound) {
			return e
		}
		if x.Version != row.Version {
			return fault.New(409, "支付配置已更改，请刷新")
		}
		if e == nil {
			var count int64
			if e = t.Model(&Intent{}).Where("method = ? AND status = ?", x.Method, Pending).Count(&count).Error; e != nil {
				return e
			}
			if count != 0 {
				return fault.Invalid("该渠道有待确认交易，请先完成查单")
			}
			old, e := row.Settings()
			if e != nil {
				return e
			}
			if strings.TrimSpace(x.PrivateKey) == "" {
				x.PrivateKey = old.PrivateKey
			}
			if x.APIKey == "" {
				x.APIKey = old.APIKey
			}
		}
		if len(x.StoreID) > 32 {
			return fault.Invalid("门店编号过长")
		}
		if len(x.PublicKey) > 8192 || len(x.PrivateKey) > 16384 || len(x.NotifyBase) > 500 || strings.Contains(x.PublicKey, "PRIVATE KEY") {
			return fault.Invalid("请检查支付参数长度及公钥格式")
		}
		if _, e := Connect(ctx, *x); e != nil {
			return e
		}
		raw, e := json.Marshal(x)
		if e != nil {
			return e
		}
		row = Channel{Method: x.Method, Version: x.Version + 1, Enabled: x.Enabled, Ciphertext: base64.StdEncoding.EncodeToString(a.Seal(nil, nil, raw, []byte(x.Method)))}
		if x.Version == 0 {
			e = t.Create(&row).Error
		} else {
			e = t.Save(&row).Error
		}
		if e != nil {
			return e
		}
		*id = row.Version
		action := "停用"
		if row.Enabled {
			action = "启用"
		}
		return shared.Audit(t, u, "支付配置", row.Method+" · "+action)
	})
}
