// Package router 路由注册。
package router

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/gin-micro/order-service/internal/handler"
	"github.com/gin-micro/order-service/internal/repository"
	"github.com/gin-micro/order-service/internal/service"
	mw "github.com/gin-micro/pkg/middleware"
)

// Setup 构建 gin engine。
func Setup() *gin.Engine {
	r := gin.New()
	r.Use(mw.Recovery(), mw.AccessLog())

	r.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "ok"})
	})

	repo := repository.NewOrderRepository()
	svc := service.NewOrderService(repo)
	h := handler.NewOrderHandler(svc)

	r.GET("/orders/:id", h.GetOrder)

	return r
}
