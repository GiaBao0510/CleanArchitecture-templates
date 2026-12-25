package kafka

import (
	ProductDomain "github.com/GiaBao0510/CleanArchitecture-templates/internal/domain/product"
	ProductUC "github.com/GiaBao0510/CleanArchitecture-templates/internal/usecase/product"
	"github.com/segmentio/kafka-go"
)

type ProductEventPublisher = DomainEventPublisher[ProductDomain.ProductSnapshot]

func NewProductEventPublisher(w *kafka.Writer, topic string) *ProductEventPublisher{
	return NewDomainEventPublisher[ProductDomain.ProductSnapshot](w, topic)
}

// Kiểm tra lúc biên dịch: adapter phải thỏa port của usecase
var _ ProductUC.EventPublisher = (*ProductEventPublisher)(nil)
