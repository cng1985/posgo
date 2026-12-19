package dashboard

import (
	"github.com/cng1985/posgo/internal/platform/routing"
)

type Controller struct{ resource *Resource }

func NewController(r *Resource) *Controller { return &Controller{r} }
func (c *Controller) Register(routes routing.Routes) {
	routes.Both("state", "dashboard:read", routing.Handler(c.resource.Snapshot))
	c.registerAdmin(routes)
}
