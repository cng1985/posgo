package identity

import (
	"github.com/cng1985/posgo/internal/platform/routing"
)

type Controller struct{ resource *Resource }

func NewController(r *Resource) *Controller { return &Controller{r} }
func (c *Controller) Register(routes routing.Routes) {
	c.registerAdmin(routes)
	c.sessions(routes)
}
