package server

import (
	"google.golang.org/grpc"
)

// GRPCServiceRegistrar là một hàm để đăng ký một gRPC service. Mỗi domain sẽ cung cấp 1 hàm đăng ký riêng
type GRPCServiceRegistrar  func(grpc.ServiceRegistrar)

// Hàm NewGRPCServer tạo một gRPC server mới và đăng ký các service
func NewGRPCServer(
	registrars []GRPCServiceRegistrar,
	option ...grpc.ServerOption,
) *grpc.Server {
	
	// Khởi tạo một gRPC server duy nhất
	grpcServer := grpc.NewServer(option...)

	// Đăng ký các service vào gRPC server
	for _, register := range registrars {
		register(grpcServer)
	}

	return grpcServer
}
