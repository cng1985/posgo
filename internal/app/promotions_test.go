package app

import (
	"fmt"
	"github.com/cng1985/posgo/internal/modules/promotion"
	"github.com/cng1985/posgo/internal/modules/shared"
	"github.com/cng1985/posgo/internal/platform/response"
	"github.com/cng1985/posgo/migrations"
	"testing"
)

func campaign(kind string, tier promotion.Tier) promotion.PromotionSaveRequest {
	return promotion.PromotionSaveRequest{Rule: promotion.Rule{Kind: kind, Name: "手册测试", Audience: "all", Start: "2000-01-01", End: "2099-12-31", Enabled: true, Tiers: []promotion.Tier{tier}}}
}
func adminUser(t *testing.T, r *Repository) User {
	var a User
	if e := r.DB.Where("admin = ?", true).First(&a).Error; e != nil {
		t.Fatal(e)
	}
	return a
}
func quoted(t *testing.T, r *Repository, u User, x promotion.QuoteRequest, ticket string) (promotion.Quote, map[string]any) {
	t.Helper()
	var q response.Response[promotion.Quote]
	if e := r.call(u, "promotions/quote", x, &q); e != nil {
		t.Fatal(e)
	}
	return q.Data, map[string]any{"MemberID": x.MemberID, "Ticket": ticket, "Items": x.Items, "Choice": x.Choice, "Stamp": q.Data.Stamp, "Total": q.Data.Total, "Paid": q.Data.Total, "Method": x.Method}
}
func TestPromotionLifecycle(t *testing.T) {
	r, u, x := fixture(t)
	admin := adminUser(t, r)
	a := campaign("reduce", promotion.Tier{Min: 500, Value: 100})
	var out response.Response[int]
	if r.call(u, "promotions/save", a, &out) == nil {
		t.Fatal("clerk created promotion")
	}
	if e := r.call(admin, "promotions/save", a, &out); e != nil {
		t.Fatal(e)
	}
	a.ID = out.Data
	a.Version = 1
	q, order := quoted(t, r, u, promotion.QuoteRequest{Items: x.Items, Method: "现金"}, "lifecycle")
	if q.Total != 790 {
		t.Fatal(q)
	}
	a.Rule.Enabled = false
	if e := r.call(admin, "promotions/save", a, &out); e != nil {
		t.Fatal(e)
	}
	if r.call(admin, "promotions/save", a, &out) == nil {
		t.Fatal("stale version")
	}
	if r.call(u, "sale", order, &out) == nil {
		t.Fatal("accepted stale quote")
	}
	s, _ := r.state(u)
	if s.Products[0].Stock != 20 || len(s.Orders) != 0 {
		t.Fatal("stale order written")
	}
}
func TestCouponGiftAndReversal(t *testing.T) {
	r, u, x := fixture(t)
	admin := adminUser(t, r)
	m, e := r.write(u, "member", Request{Name: "小雨", Phone: "13800000001"})
	if e != nil {
		t.Fatal(e)
	}
	a := campaign("voucher", promotion.Tier{Min: 800, Value: 200, Gifts: []int{2}, GiftQty: 1})
	a.Rule.Multiplier = 5
	var out response.Response[int]
	if e := r.call(admin, "promotions/save", a, &out); e != nil {
		t.Fatal(e)
	}
	a.ID = out.Data
	a.Version = 1
	ask := promotion.QuoteRequest{MemberID: m, Method: "现金", Items: x.Items, Choice: promotion.Choice{Gifts: map[int]int{a.ID: 2}}}
	q, order := quoted(t, r, u, ask, "gift-order")
	if q.Total != 846 || q.Result.Points != 40 || q.Result.Issued != 200 || len(q.Gifts) != 1 {
		t.Fatal(q)
	}
	for range 2 {
		if e := r.call(u, "sale", order, &out); e != nil {
			t.Fatal(e)
		}
	}
	id := out.Data
	order["Choice"] = promotion.Choice{}
	if r.call(u, "sale", order, &out) == nil {
		t.Fatal("accepted changed selection on retry")
	}
	s, e := r.state(u)
	if e != nil || s.Products[1].Stock != 22 || s.Members[0].Points != 40 || len(s.Orders) != 1 {
		t.Fatal(e)
	}
	code := s.Orders[0].Benefit.IssuedCode
	if code == "" {
		t.Fatal("no voucher on receipt")
	}
	a.Rule.Enabled = false
	if e := r.call(admin, "promotions/save", a, &out); e != nil {
		t.Fatal(e)
	}
	ask.Choice = promotion.Choice{Coupon: code}
	q, redeem := quoted(t, r, u, ask, "use-ticket")
	if q.Total != 646 {
		t.Fatal(q.Total)
	}
	results := make(chan int, 2)
	for i := range 2 {
		go func() {
			data := map[string]any{}
			for k, v := range redeem {
				data[k] = v
			}
			data["Ticket"] = fmt.Sprintf("redeem-%d", i)
			var got response.Response[int]
			if err := r.call(u, "sale", data, &got); err != nil {
				results <- 0
				return
			}
			results <- got.Data
		}()
	}
	one, two := <-results, <-results
	if (one == 0) == (two == 0) {
		t.Fatal("double spend", one, two)
	}
	if _, e = r.write(u, "refund", Request{ID: id, Note: "test"}); e == nil {
		t.Fatal("refunded used voucher")
	}
	for _, n := range []int{one + two, id} {
		if _, e = r.write(u, "refund", Request{ID: n, Note: "test"}); e != nil {
			t.Fatal(e)
		}
	}
	s, _ = r.state(u)
	if s.Products[0].Stock != 20 || s.Products[1].Stock != 23 || s.Members[0].Points != 0 || s.Shifts[0].Cash != 0 {
		t.Fatal("reversal mismatch")
	}
	if r.call(u, "promotions/quote", ask, &q) == nil {
		t.Fatal("void voucher accepted")
	}
}
func TestCannotRefundOrFabricateGift(t *testing.T) {
	r, u, x := fixture(t)
	a := campaign("exchange", promotion.Tier{Min: 500, Gifts: []int{2}, GiftQty: 1})
	a.Rule.NoRefund = true
	var out response.Response[int]
	if e := r.call(adminUser(t, r), "promotions/save", a, &out); e != nil {
		t.Fatal(e)
	}
	ask := promotion.QuoteRequest{Method: "现金", Items: x.Items, Choice: promotion.Choice{Gifts: map[int]int{out.Data: 3}}}
	var preview response.Response[promotion.Quote]
	if r.call(u, "promotions/quote", ask, &preview) == nil {
		t.Fatal("unlisted gift")
	}
	ask.Choice.Gifts[out.Data] = 2
	_, sale := quoted(t, r, u, ask, "no-refund")
	if e := r.call(u, "sale", sale, &out); e != nil {
		t.Fatal(e)
	}
	if _, e := r.write(u, "refund", Request{ID: out.Data, Note: "test"}); e == nil {
		t.Fatal("refund not prevented")
	}
	var n int64
	r.DB.Model(&shared.Movement{}).Count(&n)
	if n != 2 {
		t.Fatal(n)
	}
}

func TestPromotionUpgradeWithLegacySale(t *testing.T) {
	r, u, sale := fixture(t)
	if _, err := r.write(u, "member", Request{Name: "老会员", Phone: "13800000002"}); err != nil {
		t.Fatal(err)
	}
	id, err := r.write(u, "sale", sale)
	if err != nil {
		t.Fatal(err)
	}
	// Recreate the v2 shape in this test's private in-memory SQLite database.
	for _, query := range []string{
		"ALTER TABLE orders DROP COLUMN benefit",
		"ALTER TABLE members DROP COLUMN points",
		"DROP TABLE vouchers", "DROP TABLE campaigns",
		"DELETE FROM revisions WHERE version >= 3",
	} {
		if err = r.DB.Exec(query).Error; err != nil {
			t.Fatal(err)
		}
	}
	if err = migrations.Apply(r.DB); err != nil {
		t.Fatal(err)
	}
	s, err := r.state(u)
	if err != nil || len(s.Members) != 1 || s.Members[0].Points != 0 || len(s.Orders) != 1 || s.Orders[0].Total != 890 {
		t.Fatal("legacy data changed", err)
	}
	if _, err = r.write(u, "refund", Request{ID: id, Note: "历史订单退货"}); err != nil {
		t.Fatal(err)
	}
	s, err = r.state(u)
	if err != nil || s.Products[0].Stock != 20 || s.Shifts[0].Net != 0 {
		t.Fatal("legacy refund", err)
	}
}
