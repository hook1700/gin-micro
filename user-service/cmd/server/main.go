package main

import (
	"fmt"
	"log"
	"net"
	"net/http"

	"google.golang.org/grpc"

	"github.com/gin-micro/pkg/logger"
	"github.com/gin-micro/pkg/registry/consul"
	"github.com/gin-micro/pkg/sentinel"
	"github.com/gin-micro/pkg/trace"

	grpcsvr "github.com/gin-micro/user-service/internal/handler/grpc"
	"github.com/gin-micro/user-service/internal/repository"
	"github.com/gin-micro/user-service/internal/router"
	"github.com/gin-micro/user-service/internal/service"
)

const (
	serviceName = "user-service"
	host        = "127.0.0.1"
	httpPort    = 8081
	grpcPort    = 50051
)

func main() {
	// 基础设施初始化
	if err := logger.Init(); err != nil {
		log.Fatalf("init logger: %v", err)
	}
	if err := trace.Init(serviceName); err != nil {
		log.Printf("init trace: %v", err)
	}
	if err := sentinel.Init(); err != nil {
		log.Printf("init sentinel: %v", err)
	}

	// 服务注册
	if err := consul.Register(serviceName, host, httpPort); err != nil {
		log.Printf("consul register: %v", err)
	}

	// 依赖注入（gRPC 与 HTTP 共用一份 service）
	repo := repository.NewUserRepository()
	svc := service.NewUserService(repo)

	// 启动 gRPC
	go func() {
		lis, err := net.Listen("tcp", fmt.Sprintf(":%d", grpcPort))
		if err != nil {
			log.Fatalf("grpc listen: %v", err)
		}
		gs := grpc.NewServer()
		grpcsvr.Register(gs, svc)
		log.Printf("%s gRPC running :%d", serviceName, grpcPort)
		if err := gs.Serve(lis); err != nil {
			log.Fatalf("grpc serve: %v", err)
		}
	}()

	// 启动 HTTP
	r := router.Setup()
	log.Printf("%s HTTP running :%d", serviceName, httpPort)
	if err := http.ListenAndServe(fmt.Sprintf(":%d", httpPort), r); err != nil {
		log.Fatalf("http serve: %v", err)
	}
}
