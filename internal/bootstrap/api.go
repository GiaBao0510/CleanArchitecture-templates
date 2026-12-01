package bootstrap

import (
	"context"
	"errors"
	"fmt"
	"net"
	"net/http"
	"sync"
	"time"
	"github.com/redis/go-redis/v9"
	"github.com/segmentio/kafka-go"
	"go.uber.org/zap"
	"google.golang.org/grpc"
	restuser "github.com/GiaBao0510/CleanArchitecture-templates/internal/adapter/delivery/rest/user"
	restmiddleware "github.com/GiaBao0510/CleanArchitecture-templates/internal/adapter/delivery/rest/middleware"
	"github.com/GiaBao0510/CleanArchitecture-templates/internal/adapter/delivery/rest/route"
	grpcuser "github.com/GiaBao0510/CleanArchitecture-templates/internal/adapter/delivery/grpc/user"
	ws "github.com/GiaBao0510/CleanArchitecture-templates/internal/adapter/delivery/websocket"
	kafkapublisher "github.com/GiaBao0510/CleanArchitecture-templates/internal/adapter/repository/publisher/kafka"
	"github.com/GiaBao0510/CleanArchitecture-templates/internal/infrastructure/config"
	"github.com/GiaBao0510/CleanArchitecture-templates/internal/infrastructure/server"
	uc "github.com/GiaBao0510/CleanArchitecture-templates/internal/usecase/user"
)

// struct API 
type API struct {
	httpServer *http.Server
	grpcServer *grpc.Server
	grpcAddr string
	cleanup *server.Lifecycle
	logger *zap.Logger
}

// Hàm khởi tạo
func NewAPI(
	ctx context.Context,
	cfg *config.Config,
	logger *zap.Logger,
	redisClient *redis.Client,
	write *kafka.Writer,
) (*API, error) {
	lifecycle := server.NewLifecycle()

	repository, closeDB, err := NewUserRepository(ctx, cfg, redisClient, logger)
	if err != nil {
		return nil, err
	}
	lifecycle.Add(func() error {	// thêm 1 hàm mới
		closeDB()
		return nil
	})

	publicsher := kafkapublisher.NewPublisher(write)
	service := uc.NewService(repository, publicsher)

	restHandler := restuser.NewHandler(service)
	logMiddleware := restmiddleware.NewLoggingMiddleware(logger)
	router := route.NewRouter(restHandler, logMiddleware)

	//Websocket handler sẽ được mout trên HTTP router
	mux := http.NewServeMux()
	mux.Handle("/ws/users", ws.NewHandler(ws.NewHub()))
	mux.Handle("/",router)

	httpServer := server.NewHTTP(cfg.Http, mux)
	grpcServer := server.NewGRPC(grpcuser.NewServer(service))

	return &API {
		httpServer: httpServer,
		grpcServer: grpcServer,
		grpcAddr: cfg.GRPC.Address,
		cleanup: lifecycle,
		logger: logger,
	}, nil
}

// Khởi chạy lắng nghe dựa trên các Address
func(a *API) Run(ctx context.Context, timeout time.Duration) error {
	httpListener, err := net.Listen("tcp", a.httpServer.Addr)
	if err != nil {
		return fmt.Errorf("listen HTTP: %w", err)
	}

	grpcListener, err := net.Listen("tcp", a.grpcAddr)
	if err != nil {
		_ = httpListener.Close()
		return fmt.Errorf("listen gRPC: %w", err)
	}

	errCh := make(chan error, 2)
	var wg sync.WaitGroup
	wg.Add(2)

	go func(){
		defer wg.Done()
		errCh <- a.httpServer.Serve(httpListener)
	}()

	go func() {
		defer wg.Done()
		errCh <- a.grpcServer.Serve(grpcListener)
	}()

	var runErr error
	select {
	case <- ctx.Done():
	case err := <- errCh:
		if err != nil && !errors.Is(err, http.ErrServerClosed){
			runErr = err
		}
		
	}

	// Không dùng lại ctx đã bị cancel để graceful shutdown
	shutdownCtx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()

	if err := a.httpServer.Shutdown(shutdownCtx); err != nil {
		a.logger.Error("HTTP shutdown failed", zap.Error(err))
		_ = a.httpServer.Close()
	}

	grpcDone := make(chan struct{})
	go func(){
		a.grpcServer.GetServiceInfo()
		close(grpcDone)
	}()

	select {
	case <- grpcDone:
	case <- shutdownCtx.Done():
		a.grpcServer.Stop()
		<-grpcDone
	}

	wg.Wait()

	if err := a.cleanup.Close(); err != nil {
		a.logger.Error("cleanup failed", zap.Error(err))
	}

	return runErr
}