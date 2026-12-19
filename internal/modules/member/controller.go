package member

import (
	"github.com/cng1985/posgo/internal/platform/routing"
)

type Controller struct{ resource *Resource }

func NewController(r *Resource) *Controller { return &Controller{r} }
func (c *Controller) Register(routes routing.Routes) {
	routes.Both("member", "member:create", routing.Handler(c.resource.Register))
	routes.Both("member/update", "member:update", routing.Handler(c.resource.Update))
}
