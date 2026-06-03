// Package handler HTTP 入口（gin handler）。
package handler

import (
	"github.com/gin-gonic/gin"

	"github.com/gin-micro/pkg/response"
	"github.com/gin-micro/user-service/internal/service"
)

// UserHandler 用户 HTTP 入口。
type UserHandler struct {
	svc service.UserService
}

// NewUserHandler 构造函数。
func NewUserHandler(svc service.UserService) *UserHandler {
	return &UserHandler{svc: svc}
}

// GetUser GET /users/:id
func (h *UserHandler) GetUser(c *gin.Context) {
	id := c.Param("id")
	u, err := h.svc.GetUser(c.Request.Context(), id)
	if err != nil {
		response.Fail(c, 1001, err.Error())
		return
	}
	response.OK(c, gin.H{
		"id":   u.ID,
		"name": u.Name,
	})
}
