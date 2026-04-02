package main

import (
	"log"
	"net"

	handler "github.com/3xp10it3r/Go-Kitchen-Micro-Service/services/orders/handler/orders"
	"github.com/3xp10it3r/Go-Kitchen-Micro-Service/services/orders/service"
	"google.golang.org/grpc"
)

type gRPCServer struct {
	addr string
}

func NewGRPCService(addr string) *gRPCServer {
	return &gRPCServer{
		addr: addr,
	}
}

func (s *gRPCServer) Run() error {
	lis, err := net.Listen("tcp", s.addr)
	if err != nil {
		log.Fatalf("failed to listen %v", err)
	}

	grpcServer := grpc.NewServer()

	//Register out grpc services
	ordersService := service.NewOrderService()
	handler.NewGrpcOrdersService(grpcServer, ordersService)

	// ordersHandler.CreateOrder(context.Background(), nil)
	//Done

	log.Println("Starting Server on ", s.addr)

	return grpcServer.Serve(lis)
}
