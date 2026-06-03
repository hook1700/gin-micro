// Package response 提供统一的 HTTP 返回结构。
package response

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

// Body 是统一返回结构。
type Body struct {
	Code int         `json:"code"`
	Msg  string      `json:"msg"`
	Data interface{} `json:"data,omitempty"`
}

// OK 返回成功响应。
func OK(c *gin.Context, data interface{}) {
	c.JSON(http.StatusOK, Body{Code: 0, Msg: "ok", Data: data})
}

// Fail 返回业务失败响应（HTTP 200 + 业务码）。
func Fail(c *gin.Context, code int, msg string) {
	c.JSON(http.StatusOK, Body{Code: code, Msg: msg})
}

// Error 返回 HTTP 错误。
func Error(c *gin.Context, httpStatus int, msg string) {
	c.JSON(httpStatus, Body{Code: httpStatus, Msg: msg})
}
