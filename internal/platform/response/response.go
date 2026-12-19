package response

import "github.com/gin-gonic/gin"

type Response[T any] struct {
	Code int    `json:"code"`
	Msg  string `json:"msg"`
	Data T      `json:"data,omitempty"`
}
type PageResponse[T any] struct {
	Code     int    `json:"code"`
	Msg      string `json:"msg"`
	Data     []T    `json:"data"`
	Total    int64  `json:"total"`
	Page     int    `json:"page"`
	PageSize int    `json:"page_size"`
}

func OK[T any](data T) Response[T] { return Response[T]{200, "success", data} }
func SuccessResponse[T any](c *gin.Context, r Response[T]) {
	if r.Code != 200 {
		Internal(c)
		return
	}
	c.JSON(200, Response[any]{Code: r.Code, Msg: r.Msg, Data: r.Data})
}
func SuccessPage[T any](c *gin.Context, r PageResponse[T]) {
	if r.Code != 200 {
		Internal(c)
		return
	}
	if r.Data == nil {
		r.Data = []T{}
	}
	c.JSON(200, r)
}
