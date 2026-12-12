package bootstrap

import (
	"context"

	"github.com/GiaBao0510/CleanArchitecture-templates/internal/adapter/delivery/consumer"
	"github.com/GiaBao0510/CleanArchitecture-templates/internal/domain/shared"
	userDomain "github.com/GiaBao0510/CleanArchitecture-templates/internal/domain/user"
	productDomain "github.com/GiaBao0510/CleanArchitecture-templates/internal/domain/product"
	orderDomain "github.com/GiaBao0510/CleanArchitecture-templates/internal/domain/order"
	"github.com/GiaBao0510/CleanArchitecture-templates/internal/infrastructure/config"
	"github.com/GiaBao0510/CleanArchitecture-templates/internal/infrastructure/messaging"
	"github.com/segmentio/kafka-go"
	"go.uber.org/zap"
)

type Worker struct {
	consumer *consumer.Consumer
	logger   *zap.Logger
}

type LoggingUserEventHandler[T any] struct {
	logger *zap.Logger
}

// NewLoggingUserEventHandler tạo LoggingUserEventHandler.
func NewLoggingEventHandler[T any](name string, logger *zap.Logger) *LoggingUserEventHandler[T] {
	return &LoggingUserEventHandler[T]{logger: logger.With(zap.String("aggregate", name))}
}
 
// hàm HandlerUserEvent đây là 1 background dùng để xử lý sự kiện của user
func (h *LoggingUserEventHandler[T]) Handle(ctx context.Context, event shared.Event[T] ) error {
	h.logger.Info("event received",
		zap.String("event_id", event.ID.String()),
		zap.String("event_type", string(event.Type)),
		zap.String("aggregate_id", event.AggregateID.String()),
	)
	return nil
}

// ProvideEventConsumer đăng ký handler cho từng topic.
func ProvideEventConsumer(cfg *config.Config, reader *kafka.Reader, dlq *kafka.Writer, logger *zap.Logger) *consumer.Consumer {
	t := cfg.Kafka.Topics
	return consumer.New(reader, map[string]consumer.MessageHandler{
		t.User: consumer.TypedHandler[userDomain.UserSnapshot](
			NewLoggingEventHandler[userDomain.UserSnapshot]("user", logger),
			string(userDomain.EventTypeUserCreated),
			string(userDomain.EventTypeUserUpdated),
			string(userDomain.EventTypeUserDeleted)),
		t.Order: consumer.TypedHandler[orderDomain.OrderSnapshot](
			NewLoggingEventHandler[orderDomain.OrderSnapshot]("order", logger),
			string(orderDomain.EventTypeOrderCreated),
			string(orderDomain.EventTypeOrderUpdated),
			string(orderDomain.EventTypeOrderDeleted)),
		t.Product: consumer.TypedHandler[productDomain.ProductSnapshot](
			NewLoggingEventHandler[productDomain.ProductSnapshot]("product", logger),
			string(productDomain.EventTypeProductCreated),
			string(productDomain.EventTypeProductUpdated),
			string(productDomain.EventTypeProductDeleted)),
	},dlq, logger)
}

func NewWorker( userConsumer *consumer.Consumer, logger *zap.Logger) *Worker {
	return &Worker{
        consumer: userConsumer,
        logger:   logger,
    }
}

func (w *Worker) Run(ctx context.Context) error {
	return w.consumer.Run(ctx)
}

// ProvideKafkaReader tạo Kafka reader từ cấu hình ứng dụng.
func ProvideKafkaReader(cfg *config.Config) (*kafka.Reader, func(), error) {
	return messaging.NewKafkaReader(cfg.Kafka, cfg.Kafka.WorkerGroupID)
}