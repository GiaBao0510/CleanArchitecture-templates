package bootstrap

import (
	"context"

	"github.com/GiaBao0510/CleanArchitecture-templates/internal/adapter/delivery/consumer"
	domain "github.com/GiaBao0510/CleanArchitecture-templates/internal/domain/user"
	"github.com/GiaBao0510/CleanArchitecture-templates/internal/infrastructure/config"
	"github.com/GiaBao0510/CleanArchitecture-templates/internal/infrastructure/messaging"
	"github.com/segmentio/kafka-go"
	"go.uber.org/zap"
)

type Worker struct {
	consumer *consumer.UserConsumer
	logger   *zap.Logger
}

type LoggingUserEventHandler struct {
	logger *zap.Logger
}

// NewLoggingUserEventHandler tạo LoggingUserEventHandler.
func NewLoggingUserEventHandler(logger *zap.Logger) *LoggingUserEventHandler {
	return &LoggingUserEventHandler{logger: logger}
}

// hàm HandlerUserEvent đây là 1 background dùng để xử lý sự kiện của user
func (h *LoggingUserEventHandler) HandlerUserEvent(
	ctx context.Context,
	event domain.Event,
) error {
	h.logger.Info("user event received",
		zap.String("event_id", event.ID.String()),
		zap.String("event_type", string(event.Type)),
		zap.String("user_id", event.AggregateID.String()),
	)

	return nil
}

func NewWorker(
	userConsumer *consumer.UserConsumer,
	logger *zap.Logger,
) *Worker {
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