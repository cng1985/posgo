package promotion

import "github.com/cng1985/posgo/internal/modules/shared"

// Monetary amounts are cents on the existing POS contract. Rates are basis points.
type Tier struct {
	Min, Value, Extra  int
	Gifts              []int
	GiftPrice, GiftQty int
}
type Rule struct {
	GiftThreshold                                                           int
	GiftBefore, GiftStrict                                                  bool
	Name, Kind, Start, End, From, Until, Audience, Group                    string
	Priority, Multiplier, Buy, Free, Tail                                   int
	Enabled, Manual, Stack, NoRefund, Cumulative, Cycle, VIPFirst, GiftRate bool
	SKUs, Members, Days                                                     []int
	Categories, Methods                                                     []string
	Tiers                                                                   []Tier
}
type PromotionSaveRequest struct {
	ID      int `json:"ID,string"`
	Version int
	Rule    Rule
}
type PromotionSearch struct {
	Page, Size int
	Keyword    string
}
type Choice struct {
	Manual []int
	Gifts  map[int]int
	Coupon string
}
type QuoteRequest struct {
	Items              []shared.Line
	MemberID, Discount int
	Method             string
	Choice             Choice
}
type Option struct {
	ID     int
	Name   string
	Manual bool
}
type Offer struct {
	Campaign, SKU, Total, Qty, Stock int
	Name                             string
}
type Quote struct {
	pointBases      map[int]int
	Total, Subtotal int
	Result          shared.Benefit
	Options         []Option
	Offers          []Offer
	Gifts           []shared.Line
	Stamp           string
}
