package promotion

import (
	"context"
	fault "github.com/cng1985/posgo/internal/platform/errors"
	"github.com/cng1985/posgo/internal/platform/response"
	"github.com/cng1985/posgo/internal/platform/routing"
	"slices"
	"strings"
	"time"
)

type Resource struct{ repo *Repository }

func NewResource(r *Repository) *Resource { return &Resource{r} }
func (r *Resource) Quote(ctx context.Context, x *QuoteRequest) (response.Response[Quote], error) {
	if !routing.Authorized(ctx, "promotion:quote") {
		return response.Response[Quote]{}, fault.Denied()
	}
	return r.repo.Quote(ctx, x)
}
func (r *Resource) Search(ctx context.Context, x *PromotionSearch) (response.PageResponse[Campaign], error) {
	var zero response.PageResponse[Campaign]
	if !routing.Authorized(ctx, "promotion:manage") {
		return zero, fault.Denied()
	}
	if x.Page < 1 || x.Page > 100000 || x.Size < 1 || x.Size > 100 || len(x.Keyword) > 256 {
		return zero, fault.Invalid("分页或查询参数错误")
	}
	return r.repo.Search(ctx, x)
}
func (r *Resource) Save(ctx context.Context, x *PromotionSaveRequest) (response.Response[int], error) {
	var zero response.Response[int]
	if !routing.Authorized(ctx, "promotion:manage") {
		return zero, fault.Denied()
	}
	x.Rule.Name = strings.TrimSpace(x.Rule.Name)
	if x.ID < 0 || x.Version < 0 || x.ID == 0 && x.Version != 0 {
		return zero, fault.Invalid("促销编号错误")
	}
	if e := validate(x.Rule); e != nil {
		return zero, e
	}
	return r.repo.Save(ctx, x)
}

var methods = []string{"现金", "微信", "支付宝", "银行卡"}

func (r Rule) whole() bool {
	return slices.Contains([]string{"reduce", "discount", "voucher", "exchange", "credit"}, r.Kind)
}
func validate(r Rule) error {
	if r.GiftThreshold < 0 || r.GiftThreshold > 100000000 {
		return fault.Invalid("换购门槛无效")
	}
	if r.Name == "" || len([]rune(r.Name)) > 80 || r.Priority < 0 || r.Priority > 9 || r.Multiplier < 0 || r.Multiplier > 1000 {
		return fault.Invalid("请检查活动名称、优先级和积分倍率")
	}
	if !r.whole() && !slices.Contains([]string{"rate", "bundle", "unit", "gift", "rank", "minus"}, r.Kind) {
		return fault.Invalid("请选择促销类型")
	}
	if !slices.Contains([]string{"all", "member", "guest"}, r.Audience) || len(r.Members) > 0 && r.Audience != "member" {
		return fault.Invalid("适用顾客设置错误")
	}
	for _, s := range []string{r.Start, r.End} {
		if _, e := time.Parse(time.DateOnly, s); e != nil {
			return fault.Invalid("请填写活动日期")
		}
	}
	if r.Start > r.End {
		return fault.Invalid("开始日期不得晚于截止日期")
	}
	if r.From != "" || r.Until != "" {
		for _, s := range []string{r.From, r.Until} {
			if _, e := time.Parse("15:04", s); e != nil || len(s) != 5 {
				return fault.Invalid("请填写完整的活动时段")
			}
		}
		if r.From > r.Until {
			return fault.Invalid("时段结束不能早于开始")
		}
	}
	for _, d := range r.Days {
		if d < 0 || d > 6 {
			return fault.Invalid("星期无效")
		}
	}
	for _, m := range r.Methods {
		if !slices.Contains(methods, m) {
			return fault.Invalid("收款方式无效")
		}
	}
	if len(r.SKUs)+len(r.Categories)+len(r.Members) > 1000 || len(r.SKUs) > 0 && len(r.Categories) > 0 {
		return fault.Invalid("请检查活动范围")
	}
	if !slices.Contains([]string{"", "any", "same", "different"}, r.Group) || r.Group == "different" && (len(r.SKUs) < 2 || len(r.Tiers) != 1) || r.Group != "" && r.Group != "any" && (r.whole() || r.Kind == "rank" || r.Kind == "gift") {
		return fault.Invalid("捆绑方式与活动类型不匹配")
	}
	if len(r.Tiers) < 1 || len(r.Tiers) > 30 {
		return fault.Invalid("需设置 1 到 30 档规则")
	}
	if r.Kind == "gift" && (r.Buy < 1 || r.Buy > 9999 || r.Free < 1 || r.Free > 9999 || len(r.Tiers) != 1) {
		return fault.Invalid("请填写买高赠低件数")
	}
	if r.Kind == "rank" && (r.Tail < 0 || r.Tail > 10000) {
		return fault.Invalid("默认折扣错误")
	}
	if r.Cumulative && !slices.Contains([]string{"reduce", "credit", "voucher"}, r.Kind) {
		return fault.Invalid("此类型不支持累加")
	}
	last := 0
	for i, t := range r.Tiers {
		if t.Min <= last || t.Min > 100000000 || !r.whole() && t.Min > 9999 || r.Kind == "rank" && t.Min != i+1 || r.Group == "different" && t.Min != len(r.SKUs) {
			return fault.Invalid("门槛须按升序设置，不同商品组合件数须与 SKU 数相同")
		}
		last = t.Min
		if t.Value < 0 || t.Value > 100000000 || t.Extra < 0 || t.Extra > 100000000 || t.GiftPrice < 0 || t.GiftPrice > 100000000 {
			return fault.Invalid("请检查促销金额")
		}
		if (slices.Contains([]string{"rate", "rank", "discount"}, r.Kind) || r.Kind == "gift" && r.GiftRate) && t.Value > 10000 {
			return fault.Invalid("折扣不能超过 10 折")
		}
		if slices.Contains([]string{"reduce", "credit", "voucher", "minus"}, r.Kind) && t.Value == 0 {
			return fault.Invalid("优惠金额必须大于零")
		}
		if t.Extra > 0 && (r.whole() || r.Kind == "gift" || r.Kind == "rank") {
			return fault.Invalid("此类型不能附加分级让利")
		}
		if len(t.Gifts) > 100 || len(t.Gifts) > 0 && (t.GiftQty < 1 || t.GiftQty > 9999 || r.Kind == "rank" || r.Kind == "gift") || len(t.Gifts) == 0 && (r.Kind == "exchange" || r.Kind == "credit") {
			return fault.Invalid("请检查换购商品及数量")
		}
	}
	return nil
}
