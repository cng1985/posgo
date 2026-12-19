package promotion

import (
	"github.com/cng1985/posgo/internal/modules/shared"
	"testing"
	"time"
)

var now = time.Date(2026, 10, 1, 2, 30, 0, 0, time.UTC)

func rule(kind string, min, value int) Rule {
	return Rule{Kind: kind, Audience: "all", Name: "秋季", Start: "2026-10-01", End: "2026-10-01", Enabled: true, Tiers: []Tier{{Min: min, Value: value}}}
}
func price(t *testing.T, x QuoteRequest, rules ...Rule) Quote {
	t.Helper()
	sku := map[int]shared.SKU{}
	for _, l := range x.Items {
		sku[l.ID] = shared.SKU{ID: l.ID, Price: l.Price, Stock: 1000, Category: "水果"}
	}
	var plans []Campaign
	for i, r := range rules {
		if e := validate(r); e != nil {
			t.Fatal(e)
		}
		plans = append(plans, Campaign{Rule: r, ID: i + 1, Version: 1})
	}
	q, e := calculate(now, x, plans, sku)
	if e != nil {
		t.Fatal(e)
	}
	if q.Total+q.Result.Savings+q.Result.MemberSaving+x.Discount != q.Subtotal {
		t.Fatal("amount mismatch", q)
	}
	return q
}
func basket(prices ...int) QuoteRequest {
	x := QuoteRequest{Method: "现金"}
	for i, p := range prices {
		x.Items = append(x.Items, shared.Line{ID: i + 1, Qty: 1, Price: p})
	}
	return x
}
func TestManualExamples(t *testing.T) {
	tier := rule("rate", 2, 8000)
	tier.Tiers = append(tier.Tiers, Tier{Min: 3, Value: 7000, Extra: 500})
	gift := rule("gift", 1, 0)
	gift.Buy = 3
	gift.Free = 1
	combo := rule("bundle", 3, 58800)
	combo.SKUs = []int{1, 2, 3}
	combo.Group = "different"
	rank := rule("rank", 1, 9000)
	rank.Tiers = append(rank.Tiers, Tier{Min: 2, Value: 8000}, Tier{Min: 3, Value: 7000})
	rank.Tail = 5000
	cycle := rank
	cycle.Cycle = true
	for _, tc := range []struct {
		name     string
		prices   []int
		rule     Rule
		expected int
	}{
		{"满减", []int{29800}, rule("reduce", 29800, 5000), 24800},
		{"未到门槛", []int{29799}, rule("reduce", 29800, 5000), 29799},
		{"分级让利", []int{10000, 10000, 10000}, tier, 20500},
		{"低价品免费", []int{1000, 3000, 2000, 500}, gift, 6000},
		{"指定组合", []int{30000, 30000, 30000}, combo, 58800},
		{"缺少一款", []int{30000, 30000}, combo, 60000},
		{"每件优惠", []int{60000, 60000, 60000}, rule("unit", 3, 50000), 150000},
		{"逐件尾档", []int{1000, 4000, 2000, 3000}, rank, 7900},
		{"循环", []int{1000, 4000, 2000, 3000}, cycle, 8300},
		{"满额打折", []int{200000}, rule("discount", 200000, 8000), 160000},
		{"重复让利", []int{1000, 1000, 1000, 1000, 1000}, rule("minus", 2, 100), 4800},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got := price(t, basket(tc.prices...), tc.rule).Total; got != tc.expected {
				t.Fatalf("got %d expected %d", got, tc.expected)
			}
		})
	}
}
func TestScopeAndStacking(t *testing.T) {
	x := basket(10000, 10000)
	b := rule("rate", 1, 8000)
	b.SKUs = []int{1}
	o := rule("reduce", 15000, 1000)
	for _, a := range []bool{true, false} {
		for _, z := range []bool{true, false} {
			b.Stack = a
			o.Stack = z
			want := 18000
			if a && z {
				want = 17000
			}
			if price(t, x, b, o).Total != want {
				t.Fatal(a, z)
			}
		}
	}
	b.Audience = "member"
	b.Members = []int{3}
	b.Days = []int{4}
	b.From = "10:30"
	b.Until = "10:30"
	b.Methods = []string{"微信"}
	b.Manual = true
	x.MemberID = 3
	x.Method = "微信"
	if price(t, x, b).Total != 19000 {
		t.Fatal("manual automatically applied")
	}
	x.Choice.Manual = []int{1}
	if price(t, x, b).Total != 17100 {
		t.Fatal("manual not applied")
	}
	x.Method = "现金"
	if price(t, x, b).Total != 19000 {
		t.Fatal("payment bypass")
	}
	x.Method = "微信"
	x.MemberID = 1
	if price(t, x, b).Total != 19000 {
		t.Fatal("member bypass")
	}
}
func TestPriorityAndTiers(t *testing.T) {
	x := basket(600000)
	v := rule("voucher", 100000, 10000)
	v.Tiers = append(v.Tiers, Tier{Min: 500000, Value: 30000})
	v.Cumulative = true
	if price(t, x, v).Result.Issued != 40000 {
		t.Fatal("expected 400 voucher")
	}
	if price(t, x, rule("reduce", 1, 20), rule("reduce", 1, 100)).Total != 599980 {
		t.Fatal("multiple order plans")
	}
	x.MemberID = 1
	o := rule("reduce", 600000, 5000)
	if price(t, x, o).Total != 565250 {
		t.Fatal("vip after")
	}
	o.VIPFirst = true
	if price(t, x, o).Total != 570000 {
		t.Fatal("vip first")
	}
}

func TestOptionalExchange(t *testing.T) {
	x := basket(1000)
	r := rule("exchange", 500, 0)
	r.NoRefund = true
	r.Tiers[0].Gifts = []int{1}
	r.Tiers[0].GiftQty = 1
	lower := rule("reduce", 500, 100)
	q := price(t, x, r, lower)
	if q.Total != 900 || q.Result.NoRefund || len(q.Offers) != 1 {
		t.Fatal(q)
	}
	x.Choice.Gifts = map[int]int{1: 1}
	q = price(t, x, r, lower)
	if q.Total != 1000 || !q.Result.NoRefund || len(q.Gifts) != 1 {
		t.Fatal(q)
	}
}
