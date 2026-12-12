package consumer

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"

	"github.com/GiaBao0510/CleanArchitecture-templates/internal/domain/shared"
	"github.com/segmentio/kafka-go"
	"go.uber.org/zap"
)

// ErrPermanent đánh dấu lỗi mà retry cũng không khắc phục được
var ErrPermanent = errors.New("permanent processing error")

// MessageHandler xử lý một message thô của MỘT topic.
type MessageHandler func(ctx context.Context, msg kafka.Message) error

// EventHandler là handler nghiệp vụ nhận event đã decode (T là snapshot của aggregate).
type EventHandler[T any] interface {
	Handle(ctx context.Context, event shared.Event[T]) error
}

type DLQWriter interface{
	WriteMessages(ctx context.Context, msgs ...kafka.Message) error
}

// TypedHandler decode JSON -> shared.Event[T], kiểm tra loại event hợp lệ rồi gọi handler.
func TypedHandler[T any](h EventHandler[T], allowedTypes ...string) MessageHandler{
	allowed := make(map[string]struct{}, len(allowedTypes))
	for _, t := range allowedTypes{
		allowed[t] = struct{}{}
	}

	return func(ctx context.Context, msg kafka.Message) error {
		var event shared.Event[T]
		if err := json.Unmarshal(msg.Value, &event); err != nil {
			return fmt.Errorf("decode event from topic %s: %w: %w", msg.Topic, ErrPermanent, err)
		}
		if _, ok := allowed[event.Type]; !ok{
			return fmt.Errorf("unsupported event type %q on topic %s: %w", event.Type, msg.Topic, ErrPermanent)
		}
		return h.Handle(ctx, event)
	}
}

// Consumer đọc nhiều topic bằng MỘT reader, định tuyến theo msg.Topic.
type Consumer struct {
	reader  *kafka.Reader
	handlers map[string]MessageHandler
	dlq DLQWriter
	logger  *zap.Logger
}

func New( reader *kafka.Reader, handlers map[string]MessageHandler, dlq DLQWriter, logger *zap.Logger) *Consumer {
	return &Consumer{reader:  reader, logger:  logger, handlers: handlers, dlq: dlq}
}

// Hàm Run: chủ yếu để phát hiện vấn đề nếu gặp lỗi trong quá trình thực hiện xử lý message sẽ thông báo lỗi
func (c *Consumer) Run(ctx context.Context) error {
	for {
		msg, err := c.reader.FetchMessage(ctx)
		if err != nil {
			if ctx.Err() != nil || errors.Is(err, io.EOF){
				return nil
			}
			return fmt.Errorf("fetch Kafka message: %w", err)
		}

		if err := c.process(ctx, msg); err != nil {
			return err
		}

		// Thực hiện commit sau khi xử lý xong message
		if err := c.reader.CommitMessages(ctx, msg); err != nil {
			return fmt.Errorf("commit Kafka offset: %w", err)
		}
	}
}

// Hàm xử lý message
func(c *Consumer) process(ctx context.Context, msg kafka.Message) error {
	err := c.dispatch(ctx, msg); 
	if err == nil {
		return nil
	}

	if !errors.Is(err, ErrPermanent) {
		return err // lỗi tạm thời: dừng để chạy lại, không làm mất message
	}
		
	c.logger.Error("process user event failed",
		zap.Error(err), zap.String("topic", msg.Topic),
		zap.Int("partition", msg.Partition),
		zap.Int64("offset", msg.Offset))
	if c.dlq == nil {
		return nil
	}

	return c.dlq.WriteMessages(ctx, kafka.Message{
		Key: msg.Key,
		Value: msg.Value,
		Headers: append(msg.Headers,
			kafka.Header{Key: "dlq_reason", Value: []byte(err.Error())},
			kafka.Header{Key: "origin_topic", Value: []byte(msg.Topic)}),
	})
}

// Hàm xử lý message
func (c *Consumer) dispatch( ctx context.Context, msg kafka.Message) error {
	h, ok := c.handlers[msg.Topic]
	if !ok {
		return fmt.Errorf("no handler registered for topic %q: %w", msg.Topic, ErrPermanent)
	}

	return h(ctx, msg)
}

// Hàm đóng
func (c *Consumer) Close() error { return c.reader.Close() }