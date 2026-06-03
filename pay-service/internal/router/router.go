// Package router 路由注册。
package router

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/gin-micro/pay-service/internal/handler"
	"github.com/gin-micro/pay-service/internal/repository"
	"github.com/gin-micro/pay-service/internal/service"
	mw "github.com/gin-micro/pkg/middleware"
)

// Setup 构建 gin engine。
func Setup() *gin.Engine {
	r := gin.New()
	r.Use(mw.Recovery(), mw.AccessLog())

	r.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "ok"})
	})

	repo := repository.NewPayRepository()
	svc := service.NewPayService(repo)
	h := handler.NewPayHandler(svc)

	r.GET("/pays/:id", h.GetPay)

	return r
}
