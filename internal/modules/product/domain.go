package product

import (
	"bytes"
	fault "github.com/cng1985/posgo/internal/platform/errors"
	"strconv"
)

// Legacy clients send JSON integers. New clients keep IDs as decimal strings.
type ProductID int

func (id *ProductID) UnmarshalJSON(raw []byte) error {
	if len(raw) >= 2 && raw[0] == '"' && raw[len(raw)-1] == '"' {
		raw = raw[1 : len(raw)-1]
	}
	if len(raw) == 0 || bytes.IndexFunc(raw, func(r rune) bool { return r < '0' || r > '9' }) >= 0 {
		return fault.Invalid("无效商品编号")
	}
	v, e := strconv.ParseUint(string(raw), 10, 63)
	if e != nil {
		return e
	}
	*id = ProductID(v)
	return nil
}

type ProductInput struct {
	ID                         ProductID
	Name, Spec, Code, Category string
	Price, Stock, Pic          int
	Hidden                     bool
}
type ProductSaveRequest struct{ Product ProductInput }
type ProductAdjustRequest struct {
	ID    ProductID
	Delta int
	Note  string
}
type ProductHistorySearch struct{ ID ProductID }
type ProductSearch struct {
	Page    int    `json:"page"`
	Size    int    `json:"size"`
	Keyword string `json:"keyword"`
	Low     bool   `json:"low"`
}
type ProductResponse struct {
	ID       int64  `json:"id,string"`
	Name     string `json:"name"`
	Spec     string `json:"spec"`
	Code     string `json:"code"`
	Category string `json:"category"`
	Price    string `json:"price"`
	Stock    string `json:"stock"`
	Pic      int    `json:"pic"`
	Hidden   *bool  `json:"hidden,omitempty"`
}
