// Package router 路由注册。
package router

import (
	"net/http"

	"github.com/gin-gonic/gin"

	mw "github.com/gin-micro/pkg/middleware"
	"github.com/gin-micro/user-service/internal/handler"
	"github.com/gin-micro/user-service/internal/repository"
	"github.com/gin-micro/user-service/internal/service"
)

// Setup 构建 gin engine。
func Setup() *gin.Engine {
	r := gin.New()
	r.Use(mw.Recovery(), mw.AccessLog())

	r.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "ok"})
	})

	// DI：repo -> service -> handler
	repo := repository.NewUserRepository()
	svc := service.NewUserService(repo)
	h := handler.NewUserHandler(svc)

	r.GET("/users/:id", h.GetUser)

	return r
}
