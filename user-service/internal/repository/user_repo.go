// Package repository 负责数据访问。当前为内存桩实现，接入 DB 时替换即可。
package repository

import (
	"context"

	"github.com/gin-micro/user-service/internal/model"
)

// UserRepository 用户数据访问接口。
type UserRepository interface {
	FindByID(ctx context.Context, id string) (*model.User, error)
}

type userRepo struct{}

// NewUserRepository 构造函数。
func NewUserRepository() UserRepository {
	return &userRepo{}
}

func (r *userRepo) FindByID(ctx context.Context, id string) (*model.User, error) {
	// TODO: 替换为真实 DB 查询
	return &model.User{ID: id, Name: "Tom"}, nil
}
