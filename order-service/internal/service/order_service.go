// Package service 业务逻辑层。
package service

import (
	"context"

	"github.com/gin-micro/order-service/internal/model"
	"github.com/gin-micro/order-service/internal/repository"
)

// OrderService 订单业务接口。
type OrderService interface {
	GetOrder(ctx context.Context, id string) (*model.Order, error)
}

type orderService struct {
	repo repository.OrderRepository
}

// NewOrderService 构造函数。
func NewOrderService(repo repository.OrderRepository) OrderService {
	return &orderService{repo: repo}
}

func (s *orderService) GetOrder(ctx context.Context, id string) (*model.Order, error) {
	return s.repo.FindByID(ctx, id)
}
