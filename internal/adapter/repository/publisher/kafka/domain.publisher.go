package kafka

import (
	"context"
	"fmt"
	"encoding/json"
	"github.com/segmentio/kafka-go"
	"github.com/GiaBao0510/CleanArchitecture-templates/internal/domain/shared"
)

// DomainEventPublisher gửi event có snapshot kiểu T lên Kafka.
type DomainEventPublisher[T any] struct{
	write *kafka.Writer
	topic string
}

// NewDomainEventPublisher tạo publisher cho kiểu snapshot cụ thể.
func NewDomainEventPublisher[T any](write *kafka.Writer, topic string ) *DomainEventPublisher[T]{
	return &DomainEventPublisher[T]{write: write, topic: topic}
}

// Publish chuyển event thành JSON rồi gửi một kafka message
func(p *DomainEventPublisher[T]) Publish(
	ctx context.Context,
	event shared.Event[T],
) error {
	payload, err := json.Marshal(event)
	if err != nil {
		return fmt.Errorf("marshal domain event: %w", err)
	}

	message := kafka.Message{
		Key: event.AggregateID[:],
		Value: payload,
		Headers: []kafka.Header{
			{Key: "event_type", Value: []byte(event.Type)},
			{Key: "event_ID", Value: event.ID[:]},
		},
	}

	if err := p.write.WriteMessages(ctx, message); err != nil {
		return fmt.Errorf("publish %s: %w", event.Type, err)
	}
	return nil
}
