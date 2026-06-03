// Package repository 数据访问层（内存桩）。
package repository

import (
	"context"

	"github.com/gin-micro/pay-service/internal/model"
)

// PayRepository 支付数据访问。
type PayRepository interface {
	FindByID(ctx context.Context, id string) (*model.Pay, error)
}

type payRepo struct{}

// NewPayRepository 构造函数。
func NewPayRepository() PayRepository {
	return &payRepo{}
}

func (r *payRepo) FindByID(ctx context.Context, id string) (*model.Pay, error) {
	return &model.Pay{ID: id, OrderID: "o001", Amount: 100}, nil
}
