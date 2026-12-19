package checkout

import (
	"github.com/cng1985/posgo/internal/modules/payment"
	"github.com/cng1985/posgo/internal/modules/promotion"
)

type CheckoutOpenRequest struct{ Opening int }
type CheckoutCloseRequest struct{ ID, Actual, Total int }
type CheckoutSaleRequest struct {
	AuthCode                        string
	Barcode                         bool
	deviceIP                        string
	Choice                          promotion.Choice
	Stamp                           string
	MemberID, Discount, Paid, Total int
	Method, Ticket, Note            string
	Items                           []Line
}
type CheckoutRefundRequest struct {
	ID   int
	Note string
}
type settlement struct {
	verifiedRefund                      string
	reserve                             *payment.Intent
	Choice                              promotion.Choice
	Stamp                               string
	ID, MemberID, Discount, Paid, Total int
	Method, Ticket, Note                string
	Items                               []Line
}
