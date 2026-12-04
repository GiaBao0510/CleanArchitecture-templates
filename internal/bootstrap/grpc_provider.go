package bootstrap

import (
	grpcServer "github.com/GiaBao0510/CleanArchitecture-templates/internal/infrastructure/server"
	
	userGRPC "github.com/GiaBao0510/CleanArchitecture-templates/internal/adapter/delivery/grpc/user"
	orderGRPC"github.com/GiaBao0510/CleanArchitecture-templates/internal/adapter/delivery/grpc/order"
	productGRPC "github.com/GiaBao0510/CleanArchitecture-templates/internal/adapter/delivery/grpc/product"
	
	userV1 "github.com/GiaBao0510/CleanArchitecture-templates/gen/proto/user/v1"
	orderV1 "github.com/GiaBao0510/CleanArchitecture-templates/gen/proto/order/v1"
	productV1 "github.com/GiaBao0510/CleanArchitecture-templates/gen/proto/product/v1"
	"google.golang.org/grpc"
)

// ProviderGRPCRegistrars kết hợp các gRPC service của từng domain
func ProviderGRPCRegistrars(
	userServer *userGRPC.Server,
	orderServer *orderGRPC.Server,
	productServer *productGRPC.Server,
) []grpcServer.GRPCServiceRegistrar {
	return []grpcServer.GRPCServiceRegistrar{
		func(registrar grpc.ServiceRegistrar){
			userV1.RegisterUserServiceServer(registrar, userServer)
		},
		func(registrar grpc.ServiceRegistrar) {
			orderV1.RegisterOrderServiceServer(registrar, orderServer)
		},
		func(registrar grpc.ServiceRegistrar) {
			productV1.RegisterProductServiceServer(registrar, productServer)
		},
	}
}