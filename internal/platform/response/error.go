package response

import (
	"errors"
	fault "github.com/cng1985/posgo/internal/platform/errors"
	"github.com/gin-gonic/gin"
	"log/slog"
	"net/http"
	"strings"
)

func Fail(c *gin.Context, n int, msg string) { c.AbortWithStatusJSON(n, Response[any]{n, msg, nil}) }
func Internal(c *gin.Context) {
	slog.Error("request failed", "id", c.Writer.Header().Get("X-Request-ID"))
	Fail(c, 500, "服务内部错误")
}
func HandleError(c *gin.Context, e error) {
	var f *fault.Error
	var big *http.MaxBytesError
	switch {
	case errors.As(e, &f):
		Fail(c, f.Code, f.Message)
	case errors.As(e, &big):
		Fail(c, 413, "请求过大")
	case strings.Contains(e.Error(), "UNIQUE constraint failed") || strings.Contains(e.Error(), "duplicate key") || strings.Contains(e.Error(), "Duplicate entry"):
		Fail(c, 409, "条码、商品规格、手机号或用户名已存在")
	default:
		Internal(c)
	}
}
