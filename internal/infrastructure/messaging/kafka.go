package messaging

import (
	"time"
	"fmt"

	"github.com/GiaBao0510/CleanArchitecture-templates/internal/infrastructure/config"
	"github.com/segmentio/kafka-go"
)

// NewKafkaWriter được dùng bởi EventPublisher adapter
func NewKafkaWriter(cfg config.KafkaConfig) *kafka.Writer {
	return &kafka.Writer{
		Addr:         kafka.TCP(cfg.Brokers...),
		Topic:        cfg.Topic.UserTopic,
		Balancer:     &kafka.Hash{},    // Hash{} sử dụng message key để lựa chọn partition.
		RequiredAcks: kafka.RequireAll, // producer sẽ chờ tất cả các replica của partition ghi thành công.
		BatchTimeout: 10 * time.Millisecond,
		Async:        false, // để producer chờ kết quả ghi.
	}
}

// NewKafkaReader tạo consumer thuộc consumer group
func NewKafkaReader(cfg config.KafkaConfig, groupID string) (*kafka.Reader, func(), error) {
	reader := kafka.NewReader((kafka.ReaderConfig{
		Brokers:        cfg.Brokers,
		Topic:          cfg.Topic.UserTopic,
		GroupID:        groupID,
		MinBytes:       1,    //ưu tiên latency thấp, phù hợp môi trường học tập.
		MaxBytes:       10e6, // 10MB
		CommitInterval: 0,    //giúp consumer commit đồng bộ.
		StartOffset:    kafka.FirstOffset,
	}))

	if reader == nil {
		return nil, nil, fmt.Errorf("failed to create kafka reader")
	}

	cleanup := func(){
		// reader cần được đóng khi Worker shutdown
		_ = reader.Close()
	}

	return reader, cleanup, nil
}
