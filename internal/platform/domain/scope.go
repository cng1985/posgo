package domain

import "context"

type Scope struct {
	ActorID                            int
	Actor, RequestID, Role, Permission string
	AdminSite                          bool
}
type key struct{}

func With(ctx context.Context, s Scope) context.Context { return context.WithValue(ctx, key{}, s) }
func From(ctx context.Context) Scope                    { s, _ := ctx.Value(key{}).(Scope); return s }

var grants = map[string]map[string]bool{
	"cashier": {"promotion:quote": true, "dashboard:read": true, "member:create": true, "member:update": true, "shift:open": true, "shift:close": true, "order:sale": true, "order:refund": true, "product:read": true},
	"admin":   {"payment:manage": true, "promotion:quote": true, "dashboard:read": true, "member:create": true, "member:update": true, "shift:open": true, "shift:close": true, "order:sale": true, "order:refund": true, "product:read": true, "promotion:manage": true, "product:write": true, "report:export": true, "inventory:adjust": true, "inventory:read": true, "account:create": true, "account:toggle": true, "audit:read": true},
}

func (s Scope) Allows(p string) bool {
	return s.ActorID > 0 && s.Actor != "" && s.RequestID != "" && (!s.AdminSite || s.Role == "admin") && grants[s.Role][p]
}
