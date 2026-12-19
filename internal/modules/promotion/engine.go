package promotion

import (
	"fmt"
	"github.com/cng1985/posgo/internal/modules/shared"
	fault "github.com/cng1985/posgo/internal/platform/errors"
	"slices"
	"time"
)

var zone = time.FixedZone("CST", 8*3600)

func (r Rule) active(at time.Time, x QuoteRequest) bool {
	day, clock := at.Format(time.DateOnly), at.Format("15:04")
	return r.Enabled && r.Start <= day && day <= r.End && (r.From == "" || r.From <= clock && clock <= r.Until) &&
		(len(r.Days) == 0 || slices.Contains(r.Days, int(at.Weekday()))) &&
		(len(r.Methods) == 0 || slices.Contains(r.Methods, x.Method)) &&
		(r.Audience == "all" || r.Audience == "member" && x.MemberID > 0 || r.Audience == "guest" && x.MemberID == 0) &&
		(len(r.Members) == 0 || slices.Contains(r.Members, x.MemberID))
}

type unit struct {
	sku, price, amount, mult int
	used, stack              bool
}
type group []*unit

func (g group) sum() int {
	n := 0
	for _, u := range g {
		n += u.amount
	}
	return n
}

// Allocate by cumulative rounding so all shares add up to the exact total.
func (g group) set(total int) {
	old := g.sum()
	if old == 0 {
		return
	}
	total = max(0, min(old, total))
	n, allocated := 0, 0
	for _, u := range g {
		n += u.amount
		next := (n*total + old/2) / old
		u.amount = next - allocated
		allocated = next
	}
}
func rate(amount, bp int) int { return (amount*bp + 5000) / 10000 }
func (r Rule) tier(n int) (Tier, bool) {
	for i := len(r.Tiers) - 1; i >= 0; i-- {
		if n >= r.Tiers[i].Min {
			return r.Tiers[i], true
		}
	}
	return Tier{}, false
}
func (r Rule) eligible(all group, sku map[int]shared.SKU) group {
	allowed := map[int]bool{}
	for _, id := range r.SKUs {
		allowed[id] = true
	}
	for id, p := range sku {
		if len(r.Categories) > 0 && slices.Contains(r.Categories, p.Category) {
			allowed[id] = true
		}
	}
	var g group
	for _, u := range all {
		if u.used && !(r.whole() && r.Stack && u.stack) {
			continue
		}
		if len(r.SKUs)+len(r.Categories) == 0 || allowed[u.sku] {
			g = append(g, u)
		}
	}
	return g
}
func (r Rule) groups(g group) []group {
	if r.Group != "same" && r.Group != "different" {
		return []group{g}
	}
	by := map[int]group{}
	var ids []int
	for _, u := range g {
		if by[u.sku] == nil {
			ids = append(ids, u.sku)
		}
		by[u.sku] = append(by[u.sku], u)
	}
	var out []group
	if r.Group == "same" {
		for _, id := range ids {
			out = append(out, by[id])
		}
		return out
	}
	size := len(g)
	for _, id := range r.SKUs {
		size = min(size, len(by[id]))
	}
	var sets group
	for i := 0; i < size; i++ {
		for _, id := range r.SKUs {
			sets = append(sets, by[id][i])
		}
	}
	return []group{sets}
}
func (r Rule) bundle(g group) (group, Tier) {
	if len(g) == 0 {
		return nil, Tier{}
	}
	switch r.Kind {
	case "rank":
		for i, u := range g {
			index := i
			if r.Cycle {
				index %= len(r.Tiers)
			}
			bp := r.Tail
			if index < len(r.Tiers) {
				bp = r.Tiers[index].Value
			}
			u.amount = rate(u.amount, bp)
		}
		return g, r.Tiers[0]
	case "gift":
		size := r.Buy + r.Free
		g = g[:len(g)/size*size]
		t := r.Tiers[0]
		for i, u := range g {
			if i%size >= r.Buy {
				if r.GiftRate {
					u.amount = rate(u.amount, t.Value)
				} else {
					u.amount = min(u.amount, t.Value)
				}
			}
		}
		return g, t
	}
	t, ok := r.tier(len(g))
	if !ok {
		return nil, Tier{}
	}
	sets := 1
	if len(r.Tiers) == 1 {
		sets = len(g) / t.Min
		g = g[:sets*t.Min]
	}
	target := g.sum()
	switch r.Kind {
	case "rate":
		target = rate(target, t.Value)
	case "bundle":
		target = t.Value * sets
	case "unit":
		target = 0
		for _, u := range g {
			target += min(u.amount, t.Value)
		}
	case "minus":
		target -= sets * t.Value
	}
	g.set(target - t.Extra*sets)
	return g, t
}
func (q *Quote) hit(c Campaign, g group, saving int) {
	r := c.Rule
	for _, u := range g {
		u.used = true
		u.stack = r.Stack
		u.mult = max(u.mult, r.Multiplier)
	}
	q.Result.NoRefund = q.Result.NoRefund || r.NoRefund
	q.Result.Savings += saving
	q.Result.Hits = append(q.Result.Hits, shared.PromotionHit{ID: c.ID, Version: c.Version, Name: r.Name, Saving: saving})
}
func (q *Quote) offer(c Campaign, t Tier, credit int, sku map[int]shared.SKU, remaining map[int]int) {
	for _, id := range t.Gifts {
		p, ok := sku[id]
		if !ok || p.Hidden || remaining[id] < t.GiftQty {
			continue
		}
		total := min(p.Price, t.GiftPrice) * t.GiftQty
		if c.Rule.Kind == "credit" {
			total = max(0, p.Price*t.GiftQty-credit)
		}
		q.Offers = append(q.Offers, Offer{Campaign: c.ID, SKU: id, Name: fmt.Sprintf("%s · %s", p.Name, p.Spec), Total: total, Qty: t.GiftQty, Stock: remaining[id]})
	}
}
func (r Rule) benefit(amount int, t Tier) int {
	if !r.Cumulative {
		return t.Value
	}
	n := 0
	for i := len(r.Tiers) - 1; i >= 0; i-- {
		a := r.Tiers[i]
		n += amount / a.Min * a.Value
		amount %= a.Min
	}
	return n
}
func calculate(at time.Time, x QuoteRequest, plans []Campaign, sku map[int]shared.SKU) (Quote, error) {
	var q Quote
	var all group
	remaining := map[int]int{}
	for id, p := range sku {
		remaining[id] = p.Stock
	}
	for _, l := range x.Items {
		p := sku[l.ID]
		if p.ID == 0 || p.Hidden || p.Price != l.Price || p.Stock < l.Qty || l.Qty <= 0 || l.Qty > 9999 {
			return q, fault.Invalid("商品价格或库存已变化，请刷新")
		}
		q.Subtotal += l.Qty * l.Price
		if q.Subtotal > 100000000 || len(all)+l.Qty > 50000 {
			return q, fault.Invalid("单笔试算上限为 5 万件、100 万元")
		}
		remaining[l.ID] -= l.Qty
		for i := 0; i < l.Qty; i++ {
			all = append(all, &unit{sku: l.ID, price: l.Price, amount: l.Price})
		}
	}
	slices.SortStableFunc(all, func(a, b *unit) int {
		if a.price == b.price {
			return a.sku - b.sku
		}
		return b.price - a.price
	})
	var bundles, orders []Campaign
	for _, c := range plans {
		r := c.Rule
		if !r.active(at.In(zone), x) {
			continue
		}
		q.Options = append(q.Options, Option{c.ID, r.Name, r.Manual})
		if r.Manual && !slices.Contains(x.Choice.Manual, c.ID) {
			continue
		}
		if r.whole() {
			orders = append(orders, c)
		} else {
			bundles = append(bundles, c)
		}
	}
	for _, c := range bundles {
		r := c.Rule
		var used group
		var tier Tier
		before := 0
		for _, g := range r.groups(r.eligible(all, sku)) {
			matched, t := r.bundle(g)
			if len(matched) == 0 {
				continue
			}
			for _, u := range matched {
				before += u.price
			}
			used = append(used, matched...)
			if t.Min > tier.Min {
				tier = t
			}
		}
		if len(used) == 0 {
			continue
		}
		q.hit(c, used, before-used.sum())
		base := used.sum()
		if r.GiftBefore {
			base = before
		}
		if base > r.GiftThreshold || base == r.GiftThreshold && !r.GiftStrict {
			q.offer(c, tier, 0, sku, remaining)
		}
	}
	vip := func() {
		if x.MemberID != 0 {
			n := all.sum()
			all.set(rate(n, 9500))
			q.Result.MemberSaving = n - all.sum()
		}
	}
	// Project the exact per-item rounding before checking scoped thresholds.
	var memberAmounts map[*unit]int
	appliedVIP := false
	for _, c := range orders {
		r := c.Rule
		g := r.eligible(all, sku)
		if len(g) == 0 {
			continue
		}
		n := g.sum()
		if r.VIPFirst && x.MemberID != 0 {
			if memberAmounts == nil {
				memberAmounts = make(map[*unit]int, len(all))
				projected := make(group, len(all))
				for i, u := range all {
					v := *u
					projected[i] = &v
				}
				projected.set(rate(all.sum(), 9500))
				for i, u := range all {
					memberAmounts[u] = projected[i].amount
				}
			}
			n = 0
			for _, u := range g {
				n += memberAmounts[u]
			}
		}
		t, ok := r.tier(n)
		if !ok {
			continue
		}
		value := r.benefit(n, t)
		if value > 100000000 {
			return q, fault.Invalid("活动权益超出上限")
		}
		q.offer(c, t, value, sku, remaining)
		// An optional exchange alone cannot restrict refunds or displace a discount.
		if (r.Kind == "exchange" || r.Kind == "credit") && x.Choice.Gifts[c.ID] == 0 {
			continue
		}
		if r.VIPFirst {
			vip()
			appliedVIP = true
		}
		switch r.Kind {
		case "discount":
			g.set(rate(n, value))
		case "reduce":
			g.set(n - value)
		case "voucher":
			q.Result.Issued = value
		}
		q.hit(c, g, n-g.sum())
		break
	}
	if !appliedVIP {
		vip()
	}
	q.Total = all.sum()
	for _, a := range q.Offers {
		if x.Choice.Gifts[a.Campaign] != a.SKU {
			continue
		}
		p := sku[a.SKU]
		if remaining[p.ID] < a.Qty {
			return q, fault.Invalid("换购库存不足")
		}
		remaining[p.ID] -= a.Qty
		q.Gifts = append(q.Gifts, shared.Line{ID: p.ID, Price: p.Price, Qty: a.Qty, Code: p.Code, Pic: p.Pic, Name: p.Name, Spec: p.Spec})
		q.Subtotal += p.Price * a.Qty
		q.Total += a.Total
		saving := p.Price*a.Qty - a.Total
		q.Result.Savings += saving
		for i, h := range q.Result.Hits {
			if h.ID == a.Campaign {
				q.Result.Hits[i].Saving += saving
			}
		}
	}
	if len(q.Gifts) != len(x.Choice.Gifts) {
		return q, fault.Invalid("换购条件已变化，请取消原换购后重选")
	}
	q.Result.ExtraLines = len(q.Gifts)
	if x.MemberID != 0 {
		amounts := map[int]int{}
		for _, u := range all {
			if u.mult > 0 {
				amounts[u.mult] += u.amount
			}
		}
		q.pointBases = amounts
	}
	q.Total -= x.Discount
	if q.Total < 1 || q.Total > 100000000 {
		return q, fault.Invalid("优惠后应收须在 0.01 至 100 万元之间")
	}
	q.points(x.Discount)
	return q, nil
}

// Prorate subsequent order-level discounts before truncating to whole yuan.
func (q *Quote) points(discount int) {
	q.Result.Points = 0
	if q.Total <= 0 {
		return
	}
	for mult, base := range q.pointBases {
		q.Result.Points += base * q.Total / (q.Total + discount) / 100 * mult
	}
}
