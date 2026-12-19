package checkout

type CheckoutOpenRequest struct{ Opening int }
type CheckoutCloseRequest struct{ ID, Actual, Total int }
type CheckoutSaleRequest struct {
	MemberID, Discount, Paid, Total int
	Method, Ticket, Note            string
	Items                           []Line
}
type CheckoutRefundRequest struct {
	ID   int
	Note string
}
type settlement struct {
	ID, MemberID, Discount, Paid, Total int
	Method, Ticket, Note                string
	Items                               []Line
}
