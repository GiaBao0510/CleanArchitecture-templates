package kafka

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/GiaBao0510/CleanArchitecture-templates/internal/domain/shared"
	"github.com/segmentio/kafka-go"
)

// Interface này thực chất dùng để test mà không cần Kafka
type MessagerWriter interface{
	WriteMessages(ctx context.Context, msgs ...kafka.Message) error
}

// DomainEventPublisher gửi event có snapshot kiểu T lên Kafka.
type DomainEventPublisher[T any] struct {
	write *kafka.Writer
	topic string // topic riêng của aggregate này
}

// NewDomainEventPublisher tạo publisher cho kiểu snapshot cụ thể.
func NewDomainEventPublisher[T any](write *kafka.Writer, topic string) *DomainEventPublisher[T] {
	return &DomainEventPublisher[T]{write: write, topic: topic}
}

// Publish chuyển event thành JSON rồi gửi một kafka message
func (p *DomainEventPublisher[T]) Publish(
	ctx context.Context,
	event shared.Event[T],
) error {
	payload, err := json.Marshal(event)
	if err != nil {
		return fmt.Errorf("marshal domain event: %w", err)
	}

	message := kafka.Message{
		Topic: p.topic,
		Key:   event.AggregateID[:],
		Value: payload,
		Headers: []kafka.Header{
			{Key: "event_type", Value: []byte(event.Type)},
			{Key: "event_ID", Value: []byte(event.ID.String())},
		},
	}

	if err := p.write.WriteMessages(ctx, message); err != nil {
		return fmt.Errorf("publish %s: %w", event.Type, err)
	}
	return nil
}
