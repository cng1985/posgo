package dashboard

import "github.com/cng1985/posgo/internal/platform/routing"

func (c *Controller) registerAdmin(routes routing.Routes) {
	routes.Manage("reports/export", "report:export", routing.Handler(c.resource.Export))
}
