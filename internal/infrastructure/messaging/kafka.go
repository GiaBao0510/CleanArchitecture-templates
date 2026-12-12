package messaging

import (
	"fmt"
	"time"

	"github.com/GiaBao0510/CleanArchitecture-templates/internal/infrastructure/config"
	"github.com/segmentio/kafka-go"
)

// NewKafkaWriter được dùng bởi EventPublisher adapter
func NewKafkaWriter(cfg config.KafkaConfig) *kafka.Writer {
	return &kafka.Writer{
		Addr:         kafka.TCP(cfg.Brokers...),
		Balancer:     &kafka.Hash{},                                 // Hash{} sử dụng message key để lựa chọn partition.
		RequiredAcks: kafka.RequiredAcks(cfg.Producer.RequiredAcks), // producer sẽ chờ tất cả các replica của partition ghi thành công.
		MaxAttempts:  cfg.Producer.MaxRetries,
		BatchSize:    cfg.Producer.BatchSize,
		BatchTimeout: 10 * time.Millisecond,
		WriteTimeout: cfg.Producer.WriteTimeout,
		Async:        false, // để producer chờ kết quả ghi.
	}
}

func NewDLQWriter(cfg config.KafkaConfig) *kafka.Writer {
	return &kafka.Writer{Addr: kafka.TCP(cfg.Brokers...), Topic: cfg.Topics.DLQ, RequiredAcks: kafka.RequireAll}
}

// NewKafkaReader tạo consumer thuộc consumer group
func NewKafkaReader(cfg config.KafkaConfig, groupID string) (*kafka.Reader, func(), error) {

	topics := cfg.Topics.Domain()
	if len(topics) == 0 {
		return nil, nil, fmt.Errorf("kafka reader: no topics configured")
	}
	reader := kafka.NewReader((kafka.ReaderConfig{
		Brokers:        cfg.Brokers,
		GroupID:        groupID,
		GroupTopics:    topics, // user, order, product
		MinBytes:       1,      //ưu tiên latency thấp, phù hợp môi trường học tập.
		MaxBytes:       10e6,   // 10MB
		CommitInterval: 0,      //giúp consumer commit đồng bộ.
		StartOffset:    kafka.FirstOffset,
	}))

	if reader == nil {
		return nil, nil, fmt.Errorf("failed to create kafka reader")
	}

	// reader cần được đóng khi Worker shutdown
	cleanup := func() { _ = reader.Close() }
	return reader, cleanup, nil
}
