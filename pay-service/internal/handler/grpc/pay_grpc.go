// Package grpcsvr gRPC 实现。
package grpcsvr

import (
	"context"

	"google.golang.org/grpc"

	payv1 "github.com/gin-micro/api/pay/v1"
	"github.com/gin-micro/pay-service/internal/service"
)

// PayGRPCServer gRPC 服务端。
type PayGRPCServer struct {
	payv1.UnimplementedPayServiceServer
	svc service.PayService
}

// NewPayGRPCServer 构造函数。
func NewPayGRPCServer(svc service.PayService) *PayGRPCServer {
	return &PayGRPCServer{svc: svc}
}

// GetPay 实现 PayService.GetPay。
func (s *PayGRPCServer) GetPay(ctx context.Context, req *payv1.GetPayRequest) (*payv1.GetPayResponse, error) {
	p, err := s.svc.GetPay(ctx, req.GetPayId())
	if err != nil {
		return nil, err
	}
	return &payv1.GetPayResponse{
		PayId:   p.ID,
		OrderId: p.OrderID,
		Amount:  int32(p.Amount),
	}, nil
}

// Register 注册到 grpc.Server。
func Register(s *grpc.Server, svc service.PayService) {
	payv1.RegisterPayServiceServer(s, NewPayGRPCServer(svc))
}
