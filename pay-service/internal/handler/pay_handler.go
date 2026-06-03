// Package handler HTTP 入口。
package handler

import (
	"github.com/gin-gonic/gin"

	"github.com/gin-micro/pay-service/internal/service"
	"github.com/gin-micro/pkg/response"
)

// PayHandler 支付 HTTP handler。
type PayHandler struct {
	svc service.PayService
}

// NewPayHandler 构造函数。
func NewPayHandler(svc service.PayService) *PayHandler {
	return &PayHandler{svc: svc}
}

// GetPay GET /pays/:id
func (h *PayHandler) GetPay(c *gin.Context) {
	id := c.Param("id")
	p, err := h.svc.GetPay(c.Request.Context(), id)
	if err != nil {
		response.Fail(c, 3001, err.Error())
		return
	}
	response.OK(c, gin.H{
		"pay_id":   p.ID,
		"order_id": p.OrderID,
		"amount":   p.Amount,
	})
}
