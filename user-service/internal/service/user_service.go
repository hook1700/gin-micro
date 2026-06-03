// Package service 业务逻辑层。
package service

import (
	"context"

	"github.com/gin-micro/user-service/internal/model"
	"github.com/gin-micro/user-service/internal/repository"
)

// UserService 用户业务接口。
type UserService interface {
	GetUser(ctx context.Context, id string) (*model.User, error)
}

type userService struct {
	repo repository.UserRepository
}

// NewUserService 构造函数。
func NewUserService(repo repository.UserRepository) UserService {
	return &userService{repo: repo}
}

func (s *userService) GetUser(ctx context.Context, id string) (*model.User, error) {
	return s.repo.FindByID(ctx, id)
}
