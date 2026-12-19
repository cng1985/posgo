package payment

import (
	"github.com/cng1985/posgo/internal/modules/shared"
	"time"
)

const Wechat = "微信"
const Alipay = "支付宝"

func Online(m string) bool { return m == Wechat || m == Alipay }

type Channel struct {
	Method     string `gorm:"primaryKey;size:16"`
	Enabled    bool
	Version    int
	Ciphertext string `gorm:"type:text" json:"-"`
}

type Intent struct {
	Barcode, Reversing bool `gorm:"not null;default:false"`
	ID                 int
	Number             string `gorm:"size:32;uniqueIndex"`
	Ticket             string `gorm:"size:80;uniqueIndex"`
	Staff              string `gorm:"size:128;index"`
	Method             string `gorm:"size:16"`
	Status             string `gorm:"size:16;index"`
	CreatedAt          time.Time
	Order              shared.Order `gorm:"serializer:json;type:text" json:"-"`
	QR                 string       `gorm:"type:text"`
	OrderID            int
}
