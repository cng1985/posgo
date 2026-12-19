package product

import (
	"github.com/cng1985/posgo/internal/platform/response"
	"github.com/cng1985/posgo/internal/platform/routing"
	"github.com/gin-gonic/gin"
)

type Controller struct{ resource *Resource }

func NewController(r *Resource) *Controller { return &Controller{r} }
func (c *Controller) Register(routes routing.Routes) {
	routes.Both("products/search", "product:read", c.search)
	c.registerAdmin(routes)
}
func (c *Controller) search(g *gin.Context) {
	var x ProductSearch
	if !routing.Bind(g, &x) {
		return
	}
	result, e := c.resource.Search(g.Request.Context(), &x)
	if e != nil {
		response.HandleError(g, e)
		return
	}
	response.SuccessPage(g, result)
}
