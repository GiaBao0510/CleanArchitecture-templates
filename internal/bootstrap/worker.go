package bootstrap

import (
	"context"

	"github.com/GiaBao0510/CleanArchitecture-templates/internal/adapter/delivery/consumer"
	domain "github.com/GiaBao0510/CleanArchitecture-templates/internal/domain/user"
	"github.com/GiaBao0510/CleanArchitecture-templates/internal/infrastructure/config"
	"github.com/GiaBao0510/CleanArchitecture-templates/internal/infrastructure/messaging"
	"go.uber.org/zap"
)

type Worker struct {
	consumer *consumer.UserConsumer
	logger *zap.Logger
}

type LoggingUserEventHandler struct {
	logger *zap.Logger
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
	cfg *config.Config,  
	logger *zap.Logger,
) *Worker {
	reader := messaging.NewKafkaReader(
		cfg.Kafka,
		cfg.Kafka.WorkerGroupID,
	)

	handler := &LoggingUserEventHandler{logger: logger}

	return &Worker{
		consumer: consumer.NewUserConsumer(reader, handler, logger),
		logger: logger,
	}
}

func (w *Worker) Run( ctx context.Context) error{
	defer func() {
		if err := w.consumer.Close(); err != nil{
			w.logger.Error("close consumer failed", zap.Error(err))
		}
	}()

	return  w.consumer.Run(ctx)
}