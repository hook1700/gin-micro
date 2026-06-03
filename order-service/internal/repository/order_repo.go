// Package repository 数据访问层（内存桩）。
package repository

import (
	"context"

	"github.com/gin-micro/order-service/internal/model"
)

// OrderRepository 订单数据访问。
type OrderRepository interface {
	FindByID(ctx context.Context, id string) (*model.Order, error)
}

type orderRepo struct{}

// NewOrderRepository 构造函数。
func NewOrderRepository() OrderRepository {
	return &orderRepo{}
}

func (r *orderRepo) FindByID(ctx context.Context, id string) (*model.Order, error) {
	return &model.Order{ID: id, UserID: "u001", Amount: 100}, nil
}
