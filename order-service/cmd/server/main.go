package main

import (
	"fmt"
	"log"
	"net"
	"net/http"

	"google.golang.org/grpc"

	grpcsvr "github.com/gin-micro/order-service/internal/handler/grpc"
	"github.com/gin-micro/order-service/internal/repository"
	"github.com/gin-micro/order-service/internal/router"
	"github.com/gin-micro/order-service/internal/service"
	"github.com/gin-micro/pkg/logger"
	"github.com/gin-micro/pkg/registry/consul"
	"github.com/gin-micro/pkg/sentinel"
	"github.com/gin-micro/pkg/trace"
)

const (
	serviceName = "order-service"
	host        = "127.0.0.1"
	httpPort    = 8082
	grpcPort    = 50052
)

func main() {
	if err := logger.Init(); err != nil {
		log.Fatalf("init logger: %v", err)
	}
	if err := trace.Init(serviceName); err != nil {
		log.Printf("init trace: %v", err)
	}
	if err := sentinel.Init(); err != nil {
		log.Printf("init sentinel: %v", err)
	}

	if err := consul.Register(serviceName, host, httpPort); err != nil {
		log.Printf("consul register: %v", err)
	}

	repo := repository.NewOrderRepository()
	svc := service.NewOrderService(repo)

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

	r := router.Setup()
	log.Printf("%s HTTP running :%d", serviceName, httpPort)
	if err := http.ListenAndServe(fmt.Sprintf(":%d", httpPort), r); err != nil {
		log.Fatalf("http serve: %v", err)
	}
}
