// Package migrations runs ordered migrations under exclusive deployment control.
package migrations

import (
	"fmt"
	"github.com/cng1985/posgo/internal/modules/payment"
	"github.com/cng1985/posgo/internal/modules/promotion"
	"github.com/cng1985/posgo/internal/modules/shared"
	"gorm.io/gorm"
	"time"
)

type Revision struct {
	Version int `gorm:"primaryKey;autoIncrement:false"`
	Driver  string
	Applied time.Time
}

func Apply(db *gorm.DB) error {
	if !db.Migrator().HasTable(&Revision{}) {
		if err := db.Migrator().CreateTable(&Revision{}); err != nil {
			return err
		}
	}
	var latest Revision
	if err := db.Order("version desc").Limit(1).Find(&latest).Error; err != nil {
		return err
	}
	steps := []func(*gorm.DB) error{baseline, auditIndex, promotions, payments, customerProfiles, paymentCodes}
	if latest.Version > len(steps) {
		return fmt.Errorf("database revision %d is newer than binary", latest.Version)
	}
	for i, step := range steps {
		if i < latest.Version {
			continue
		}
		if err := db.Transaction(func(tx *gorm.DB) error {
			if err := step(tx); err != nil {
				return err
			}
			return tx.Create(&Revision{Version: i + 1, Driver: tx.Dialector.Name(), Applied: time.Now().UTC()}).Error
		}); err != nil {
			return fmt.Errorf("migration %d: %w", i+1, err)
		}
	}
	return nil
}
func baseline(db *gorm.DB) error {
	for _, table := range []any{&shared.User{}, &shared.Session{}, &shared.SKU{}, &shared.Member{}, &shared.Order{}, &shared.Shift{}, &shared.Log{}, &shared.Movement{}} {
		if !db.Migrator().HasTable(table) {
			if err := db.Migrator().CreateTable(table); err != nil {
				return err
			}
		}
	}
	return nil
}
func auditIndex(db *gorm.DB) error {
	m := db.Migrator()
	l := &shared.Log{}
	for _, field := range []string{"RequestID", "Permission", "Target", "Result", "Reason", "ActorID"} {
		if !m.HasColumn(l, field) {
			if err := m.AddColumn(l, field); err != nil {
				return err
			}
		}
	}
	if !m.HasIndex(l, "RequestID") {
		return m.CreateIndex(l, "RequestID")
	}
	return nil
}

func promotions(db *gorm.DB) error {
	m := db.Migrator()
	for _, table := range []any{&promotion.Campaign{}, &promotion.Voucher{}} {
		if !m.HasTable(table) {
			if e := m.CreateTable(table); e != nil {
				return e
			}
		}
	}
	for _, field := range []struct {
		model any
		name  string
	}{{&shared.Order{}, "Benefit"}, {&shared.Member{}, "Points"}} {
		if !m.HasColumn(field.model, field.name) {
			if e := m.AddColumn(field.model, field.name); e != nil {
				return e
			}
		}
	}
	return nil
}

func payments(db *gorm.DB) error {
	m := db.Migrator()
	for _, v := range []any{&payment.Channel{}, &payment.Intent{}} {
		if !m.HasTable(v) {
			if e := m.CreateTable(v); e != nil {
				return e
			}
		}
	}
	for _, name := range []string{"PaymentNo", "TradeID"} {
		if !m.HasColumn(&shared.Order{}, name) {
			if e := m.AddColumn(&shared.Order{}, name); e != nil {
				return e
			}
		}
	}
	return nil
}

func customerProfiles(db *gorm.DB) error {
	m := db.Migrator()
	for _, name := range []string{"Birthday", "Remark", "Version"} {
		if !m.HasColumn(&shared.Member{}, name) {
			if err := m.AddColumn(&shared.Member{}, name); err != nil {
				return err
			}
		}
	}
	return nil
}

func paymentCodes(db *gorm.DB) error {
	m := db.Migrator()
	for _, field := range []struct {
		model any
		name  string
	}{{&payment.Intent{}, "Barcode"}, {&payment.Intent{}, "Reversing"}, {&shared.Order{}, "RefundNo"}} {
		if !m.HasColumn(field.model, field.name) {
			if e := m.AddColumn(field.model, field.name); e != nil {
				return e
			}
		}
	}
	return nil
}
