package kafka

import (
	OrderDomain "github.com/GiaBao0510/CleanArchitecture-templates/internal/domain/order"
	OrderUC "github.com/GiaBao0510/CleanArchitecture-templates/internal/usecase/order"
	"github.com/segmentio/kafka-go"
)

type OrderEventPublisher = DomainEventPublisher[OrderDomain.OrderSnapshot]

func NewOrderEventPublisher(w *kafka.Writer, topic string) *OrderEventPublisher{
	return NewDomainEventPublisher[OrderDomain.OrderSnapshot](w, topic)
}

// Kiểm tra lúc biên dịch: adapter phải thỏa port của usecase
var _ OrderUC.EventPublisher = (*OrderEventPublisher)(nil)
