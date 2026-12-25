package telemetry

import (
	"context"
	"fmt"
	"strings"

	"github.com/GiaBao0510/CleanArchitecture-templates/internal/infrastructure/config"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/exporters/otlp/otlptrace/otlptracegrpc"
	"go.opentelemetry.io/otel/propagation"
	"go.opentelemetry.io/otel/sdk/resource"
)

// thiết lập tracing để:
func SetUpTracing(ctx context.Context, cfg config.TelemetryConfig, serviceName, version string) (*Tracing, error) {
	if !cfg.TracingEnabled {
		return &Tracing{}, nil // chi phí bằng 0
	}
	endpoint := strings.TrimPrefix(strings.TrimPrefix(cfg.OTLEndpoint, "http://"), "https://")
	exporter, err := otlptracegrpc.New(ctx, otlptracegrpc.WithEndpoint(endpoint), otlptracegrpc.WithInsecure())
	if err != nil {
		return nil, fmt.Errorf("create OTLP trace exporter: %w", err)
	}
	tp := sdktrace.NewTracerProvider(
		sdktrace.WithBatcher(exporter),
		sdktrace.WithResource(resource.NewSchemaless(
			attribute.String("service.name", serviceName), attribute.String("service.version", version))),
		sdktrace.WithSampler(sdktrace.ParentBased(sdktrace.TraceIDRatioBased(cfg.SampleRate))),
	)
	otel.SetTracerProvider(tp)
	otel.SetTextMapPropagator(propagation.NewCompositeTextMapPropagator(propagation.TraceContext{}, propagation.Baggage{}))
	return &Tracing{Enabled: true, shutdown: tp.Shutdown}, nil
}
