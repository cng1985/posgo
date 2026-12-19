package promotion

import "time"

type Campaign struct {
	ID        int `json:"ID,string"`
	Version   int
	Name      string `json:"-" gorm:"size:120"`
	Rule      Rule   `gorm:"serializer:json;type:text"`
	UpdatedAt time.Time
}
type Voucher struct {
	Code                     string `gorm:"primaryKey;size:48"`
	Issuer                   int    `gorm:"uniqueIndex"`
	Amount, MemberID, UsedBy int
	Void                     bool
}
