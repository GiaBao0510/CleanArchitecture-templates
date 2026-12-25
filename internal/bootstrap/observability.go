package bootstrap

import (
	"context"
	"time"

	"github.com/GiaBao0510/CleanArchitecture-templates/internal/infrastructure/auth"
	"github.com/GiaBao0510/CleanArchitecture-templates/internal/infrastructure/config"
	"github.com/GiaBao0510/CleanArchitecture-templates/internal/infrastructure/telemetry"
	"github.com/prometheus/client_golang/prometheus"
	"go.opentelemetry.io/contrib/instrumentation/net/http/otelhttp"
	"go.uber.org/zap"
)

// gom mọi chuyển đổi cấu hình sang tùy chọn:
func ProviderMetricsRegistry() *prometheus.Registry { return telemetry.NewRegistry() }

func ProviderTracing(ctx context.Context, cfg *config.Config, logger *zap.Logger) (*telemetry.Tracing, func(), error) {
	tracing, err := telemetry.SetUpTracing(ctx, cfg.Telemetry, cfg.App.Name, cfg.App.Version)
	if err != nil {
		return nil, nil, err
	}
	cleanup := func() {
		flushCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second) // ctx mới để flush span
		defer cancel()
		if err := tracing.Shutdown(flushCtx); err != nil {
			logger.Error("shutdown tracing", zap.Error(err))
		}
	}
	return tracing, cleanup, nil
}

func ProviderJWTManager(cfg *config.Config) (*auth.JWTManager, error) {
	if !cfg.Auth.Enabled {
		return nil, nil // api mở
	}
	return auth.NewJWTManager(cfg.Auth)
}

// ProvideRouterOptions: nơi DUY NHẤT ánh xạ config -> option của delivery; nil nghĩa là tắt tính năng đó.
func ProvideRouterOptions(cfg *config.Config, logger *zap.Logger, tracing *telemetry.Tracing,
	registry *prometheus.Registry, jwt *auth.JWTManager) route.Options {
	opts := route.Options{Recover: mdw.Recover(logger)}
	if tracing.Enabled {
		opts.Tracing = otelhttp.NewMiddleware("http")
	}
	if len(cfg.CORS.AllowedOrigins) > 0 {
		opts.CORS = mdw.CORS(mdw.CORSOptions{AllowedOrigins: cfg.CORS.AllowedOrigins, AllowedMethods: cfg.CORS.AllowedMethods,
			AllowedHeaders: cfg.CORS.AllowedHeaders, ExposedHeaders: cfg.CORS.ExposedHeaders,
			AllowCredentials: cfg.CORS.AllowCredentials, MaxAge: cfg.CORS.MaxAge})
	}
	if cfg.RateLimit.Enabled {
		opts.RateLimit = mdw.RateLimit(mdw.RateLimitOptions{
			RequestsPerSecond: float64(cfg.RateLimit.RequestsPerSecond), Burst: cfg.RateLimit.BurstSize})
	}
	if cfg.Telemetry.MetricsEnabled {
		opts.Metrics = mdw.NewHTTPMetrics(registry)
		opts.MetricsPath = cfg.Telemetry.MetricsPath
		opts.MetricsHandler = telemetry.MetricsHandler(registry)
	}
	if jwt != nil {
		opts.Guard = &route.Guard{
			Verify: func(token string) (mdw.Principal, error) { // Claims (infra) -> Principal (delivery)
				c, err := jwt.Verify(token)
				if err != nil {
					return mdw.Principal{}, err
				}
				return mdw.Principal{Subject: c.Subject, Roles: c.Roles}, nil
			},
			WriteRoles: []string{"admin"},
		}
	}
	return opts
}
