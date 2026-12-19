package promotion

import "github.com/cng1985/posgo/internal/platform/routing"

type Controller struct{ resource *Resource }

func NewController(r *Resource) *Controller { return &Controller{r} }
func (c *Controller) Register(routes routing.Routes) {
	routes.Both("promotions/quote", "promotion:quote", routing.Handler(c.resource.Quote))
	c.registerAdmin(routes)
}
