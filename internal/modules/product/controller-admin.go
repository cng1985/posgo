package product

import "github.com/cng1985/posgo/internal/platform/routing"

func (c *Controller) registerAdmin(routes routing.Routes) {
	routes.Manage("product", "product:write", routing.Handler(c.resource.Save))
	routes.Manage("stock", "inventory:adjust", routing.Handler(c.resource.Adjust))
	routes.Manage("history", "inventory:read", routing.Handler(c.resource.History))
}
