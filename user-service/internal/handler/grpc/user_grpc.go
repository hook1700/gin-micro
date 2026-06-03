// Package grpcsvr gRPC 服务实现。
package grpcsvr

import (
	"context"

	"google.golang.org/grpc"

	userv1 "github.com/gin-micro/api/user/v1"
	"github.com/gin-micro/user-service/internal/service"
)

// UserGRPCServer gRPC 服务端。
type UserGRPCServer struct {
	userv1.UnimplementedUserServiceServer
	svc service.UserService
}

// NewUserGRPCServer 构造函数。
func NewUserGRPCServer(svc service.UserService) *UserGRPCServer {
	return &UserGRPCServer{svc: svc}
}

// GetUser 实现 UserService.GetUser。
func (s *UserGRPCServer) GetUser(ctx context.Context, req *userv1.GetUserRequest) (*userv1.GetUserResponse, error) {
	u, err := s.svc.GetUser(ctx, req.GetUserId())
	if err != nil {
		return nil, err
	}
	return &userv1.GetUserResponse{
		UserId: u.ID,
		Name:   u.Name,
	}, nil
}

// Register 把 UserGRPCServer 注册到 grpc.Server。
func Register(s *grpc.Server, svc service.UserService) {
	userv1.RegisterUserServiceServer(s, NewUserGRPCServer(svc))
}
