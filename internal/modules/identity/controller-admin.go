package identity

import "github.com/cng1985/posgo/internal/platform/routing"

func (c *Controller) registerAdmin(routes routing.Routes) {
	routes.Manage("user", "account:create", routing.Handler(c.resource.Create))
	routes.Manage("toggle", "account:toggle", routing.Handler(c.resource.Toggle))
}
