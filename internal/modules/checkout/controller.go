package checkout

import (
	"github.com/cng1985/posgo/internal/platform/routing"
)

type Controller struct{ resource *Resource }

func NewController(r *Resource) *Controller { return &Controller{r} }
func (c *Controller) Register(routes routing.Routes) {
	routes.Both("open", "shift:open", routing.Handler(c.resource.Open))
	routes.Both("close", "shift:close", routing.Handler(c.resource.Close))
	routes.Both("sale", "order:sale", routing.Handler(c.resource.Sale))
	routes.Both("refund", "order:refund", routing.Handler(c.resource.Refund))
}
