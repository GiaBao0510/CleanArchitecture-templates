package server

import (
	"time"

	"github.com/GiaBao0510/CleanArchitecture-templates/internal/infrastructure/config"
	"google.golang.org/grpc"
	"google.golang.org/grpc/keepalive"
	"google.golang.org/grpc/reflection"
)

// GRPCServiceRegistrar là một hàm để đăng ký một gRPC service. Mỗi domain sẽ cung cấp 1 hàm đăng ký riêng
type GRPCServiceRegistrar func(grpc.ServiceRegistrar)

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

func GRPCOptions(cfg config.GRPCconfig) []grpc.ServerOption {
	var opts []grpc.ServerOption
	if cfg.MaxRecvMsgSize > 0 {
		opts = append(opts, grpc.MaxRecvMsgSize(cfg.MaxRecvMsgSize))
	}
	if cfg.MaxSendMsgSize > 0 {
		opts = append(opts, grpc.MaxSendMsgSize(cfg.MaxSendMsgSize))
	}
	if cfg.KeepaliveTime > 0 {
		opts = append(opts,
			// Server ping client sau KeepaliveTime rảnh; không đáp trong Timeout thì đóng kết nối "chết".
			grpc.KeepaliveParams(keepalive.ServerParameters{Time: cfg.KeepaliveTime, Timeout: cfg.KeepaliveTimeout}),
			// Chống client ping dồn dập: tối thiểu 1 phút/lần.
			grpc.KeepaliveEnforcementPolicy(keepalive.EnforcementPolicy{MinTime: time.Minute}),
		)
	}
	return opts
}

// Reflection: grpcurl/Postman liệt kê service không cần .proto. Chỉ bật ở local/staging.
func ReflectionRegistrar() GRPCServiceRegistrar {
	return func(r grpc.ServiceRegistrar) {
		if s, ok := r.(reflection.GRPCServer); ok {
			reflection.Register(s)
		}
	}
}
