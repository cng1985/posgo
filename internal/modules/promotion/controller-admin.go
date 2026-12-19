package promotion

import (
	"github.com/cng1985/posgo/internal/platform/response"
	"github.com/cng1985/posgo/internal/platform/routing"
	"github.com/gin-gonic/gin"
)

func (c *Controller) registerAdmin(routes routing.Routes) {
	routes.Manage("promotions/save", "promotion:manage", routing.Handler(c.resource.Save))
	routes.Manage("promotions/search", "promotion:manage", func(g *gin.Context) {
		var x PromotionSearch
		if !routing.Bind(g, &x) {
			return
		}
		p, e := c.resource.Search(g.Request.Context(), &x)
		if e != nil {
			response.HandleError(g, e)
			return
		}
		response.SuccessPage(g, p)
	})
}
