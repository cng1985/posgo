package shared

import (
	"gorm.io/gorm"
	"time"
)

func MovementEntry(t *gorm.DB, u User, p SKU, delta int, reason string) error {
	return t.Create(&Movement{SKU: p.ID, Code: p.Code, Staff: u.Name, Delta: delta, Balance: p.Stock, Reason: reason, At: time.Now().UTC()}).Error
}
