package checkout

import (
	"github.com/cng1985/posgo/internal/platform/response"
	"github.com/cng1985/posgo/internal/platform/routing"
	"github.com/gin-gonic/gin"
)

type Controller struct{ resource *Resource }

func NewController(r *Resource) *Controller { return &Controller{r} }
func (c *Controller) Register(routes routing.Routes) {
	routes.Business.POST("payments/notify/wechat", c.resource.callback("微信"))
	routes.Business.POST("payments/notify/alipay", c.resource.callback("支付宝"))
	routes.Both("payments/start", "order:sale", func(g *gin.Context) {
		var x CheckoutSaleRequest
		if !routing.Bind(g, &x) {
			return
		}
		x.deviceIP = g.ClientIP()
		v, e := c.resource.start(g.Request.Context(), &x)
		if e != nil {
			response.HandleError(g, e)
			return
		}
		response.SuccessResponse(g, v)
	})
	routes.Both("payments/refund", "order:refund", routing.Handler(c.resource.originalRefund))
	routes.Both("payments/status", "order:sale", routing.Handler(c.resource.status))
	routes.Both("open", "shift:open", routing.Handler(c.resource.Open))
	routes.Both("close", "shift:close", routing.Handler(c.resource.Close))
	routes.Both("sale", "order:sale", routing.Handler(c.resource.Sale))
	routes.Both("refund", "order:refund", routing.Handler(c.resource.Refund))
}
