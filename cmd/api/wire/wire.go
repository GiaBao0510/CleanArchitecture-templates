//go:build wireinject
package wire

import (
	"context"

	"github.com/google/wire"
	"go.uber.org/zap"

	"github.com/GiaBao0510/CleanArchitecture-templates/internal/adapter/delivery/rest/route"
	"github.com/GiaBao0510/CleanArchitecture-templates/internal/bootstrap"
	"github.com/GiaBao0510/CleanArchitecture-templates/internal/infrastructure/config"
	"github.com/GiaBao0510/CleanArchitecture-templates/internal/infrastructure/server"

	orderUC "github.com/GiaBao0510/CleanArchitecture-templates/internal/usecase/order"
	productUC "github.com/GiaBao0510/CleanArchitecture-templates/internal/usecase/product"
	userUC "github.com/GiaBao0510/CleanArchitecture-templates/internal/usecase/user"

	orderREST "github.com/GiaBao0510/CleanArchitecture-templates/internal/adapter/delivery/rest/order"
	productREST "github.com/GiaBao0510/CleanArchitecture-templates/internal/adapter/delivery/rest/product"
	userREST "github.com/GiaBao0510/CleanArchitecture-templates/internal/adapter/delivery/rest/user"

	orderGRPC "github.com/GiaBao0510/CleanArchitecture-templates/internal/adapter/delivery/grpc/order"
	productGRPC "github.com/GiaBao0510/CleanArchitecture-templates/internal/adapter/delivery/grpc/product"
	userGRPC "github.com/GiaBao0510/CleanArchitecture-templates/internal/adapter/delivery/grpc/user"

	restmiddleware "github.com/GiaBao0510/CleanArchitecture-templates/internal/adapter/delivery/rest/middleware"
)

// InitializeAPI là injector dành cho tiến trình API.
// hàm này sẽ sinh ra code cho file  wire_gen
func InitializeAPI(
	ctx context.Context,
	cfg *config.Config,
	logger *zap.Logger,
) (*bootstrap.API, func(), error) {

	wire.Bind(new(orderUC.IOrderService), new(orderUC.Service))
	wire.Bind(new(productUC.IProductService), new(orderUC.Service))
	wire.Bind(new(userUC.IUserService), new(orderUC.Service))

	wire.Build(

		// Tài nguyên dùng chung và cấu hình
		bootstrap.NewRepositoryBundle,
		bootstrap.ProvideRedisConfig,
		bootstrap.ProvideRedisClient,
		bootstrap.ProvideKafkaWriter,
		bootstrap.ProvideSlog,

		// Repository cụ thể cho từng domain
		bootstrap.ProvideUserRepository,
		bootstrap.ProvideOrderRepository,
		bootstrap.ProvideProductRepository,

		// Event publisher và usecase service cho từng domain.
		bootstrap.ProvideUserEventPublisher,
		bootstrap.ProvideOrderEventPublisher,
		bootstrap.ProvideProductEventPublisher,
		userUC.NewService,
		productUC.NewService,
		orderUC.NewService,

		// REST handler và router.
		orderREST.NewHandler,
		productREST.NewHandler,
		userREST.NewHandler,
		route.NewDependencies,
		restmiddleware.NewLoggingMiddleware,
		route.NewRouter,

		// gRPC handler, đăng ký service và server.
		userGRPC.NewServer,
		orderGRPC.NewServer,
		productGRPC.NewServer,
		bootstrap.ProviderGRPCRegistrars,
		bootstrap.ProvideGRPCServerOptions,
		server.NewGRPCServer,

		// Những dependency cuối cùng của API.
		server.NewLifecycle,
		bootstrap.NewAPI,
	)

	return nil, nil, nil
}
