// Package handler HTTP 入口。
package handler

import (
	"github.com/gin-gonic/gin"

	"github.com/gin-micro/order-service/internal/service"
	"github.com/gin-micro/pkg/response"
)

// OrderHandler 订单 HTTP handler。
type OrderHandler struct {
	svc service.OrderService
}

// NewOrderHandler 构造函数。
func NewOrderHandler(svc service.OrderService) *OrderHandler {
	return &OrderHandler{svc: svc}
}

// GetOrder GET /orders/:id
func (h *OrderHandler) GetOrder(c *gin.Context) {
	id := c.Param("id")
	o, err := h.svc.GetOrder(c.Request.Context(), id)
	if err != nil {
		response.Fail(c, 2001, err.Error())
		return
	}
	response.OK(c, gin.H{
		"order_id": o.ID,
		"user_id":  o.UserID,
		"amount":   o.Amount,
	})
}
