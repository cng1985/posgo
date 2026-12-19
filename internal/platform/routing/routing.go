package routing

import (
	"context"
	"errors"
	"github.com/cng1985/posgo/internal/platform/domain"
	"github.com/cng1985/posgo/internal/platform/response"
	"github.com/gin-gonic/gin"
	"net/http"
)

type Routes struct {
	Business, Admin *gin.RouterGroup
	Guard           func(bool, string) gin.HandlerFunc
}

func (r Routes) Both(path, permission string, h gin.HandlerFunc) {
	r.Business.POST(path, r.Guard(false, permission), h)
	r.Admin.POST(path, r.Guard(true, permission), h)
}
func (r Routes) Manage(path, permission string, h gin.HandlerFunc) {
	r.Admin.POST(path, r.Guard(true, permission), h)
}
func Bind[T any](c *gin.Context, x *T) bool {
	if c.ContentType() != "application/json" {
		response.Fail(c, 400, "请求格式错误")
		return false
	}
	if e := c.ShouldBindJSON(x); e != nil {
		var big *http.MaxBytesError
		if errors.As(e, &big) {
			response.HandleError(c, e)
		} else {
			response.Fail(c, 400, "请求格式错误")
		}
		return false
	}
	return true
}
func Handler[X, Y any](run func(context.Context, *X) (response.Response[Y], error)) gin.HandlerFunc {
	return func(c *gin.Context) {
		var x X
		if !Bind(c, &x) {
			return
		}
		v, e := run(c.Request.Context(), &x)
		if e != nil {
			response.HandleError(c, e)
			return
		}
		response.SuccessResponse(c, v)
	}
}
func Authorized(ctx context.Context, p string) bool {
	s := domain.From(ctx)
	return s.Allows(p) && s.Permission == p
}
