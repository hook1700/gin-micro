// Package grpcsvr gRPC 实现。
package grpcsvr

import (
	"context"

	"google.golang.org/grpc"

	orderv1 "github.com/gin-micro/api/order/v1"
	"github.com/gin-micro/order-service/internal/service"
)

// OrderGRPCServer gRPC 服务端。
type OrderGRPCServer struct {
	orderv1.UnimplementedOrderServiceServer
	svc service.OrderService
}

// NewOrderGRPCServer 构造函数。
func NewOrderGRPCServer(svc service.OrderService) *OrderGRPCServer {
	return &OrderGRPCServer{svc: svc}
}

// GetOrder 实现 OrderService.GetOrder。
func (s *OrderGRPCServer) GetOrder(ctx context.Context, req *orderv1.GetOrderRequest) (*orderv1.GetOrderResponse, error) {
	o, err := s.svc.GetOrder(ctx, req.GetOrderId())
	if err != nil {
		return nil, err
	}
	return &orderv1.GetOrderResponse{
		OrderId: o.ID,
		UserId:  o.UserID,
		Amount:  int32(o.Amount),
	}, nil
}

// Register 注册到 grpc.Server。
func Register(s *grpc.Server, svc service.OrderService) {
	orderv1.RegisterOrderServiceServer(s, NewOrderGRPCServer(svc))
}
