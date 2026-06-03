// Package service 业务逻辑层。
package service

import (
	"context"

	"github.com/gin-micro/pay-service/internal/model"
	"github.com/gin-micro/pay-service/internal/repository"
)

// PayService 支付业务接口。
type PayService interface {
	GetPay(ctx context.Context, id string) (*model.Pay, error)
}

type payService struct {
	repo repository.PayRepository
}

// NewPayService 构造函数。
func NewPayService(repo repository.PayRepository) PayService {
	return &payService{repo: repo}
}

func (s *payService) GetPay(ctx context.Context, id string) (*model.Pay, error) {
	return s.repo.FindByID(ctx, id)
}
