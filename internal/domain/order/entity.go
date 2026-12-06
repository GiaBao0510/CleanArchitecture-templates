package order

import ( 
	"time"

	"github.com/google/uuid"
	domainErr "github.com/GiaBao0510/CleanArchitecture-templates/internal/domain/error"
)

type Order struct {
	ID uuid.UUID
	Quantity int
	Total float64
	CreatedAt time.Time
	UpdatedAt time.Time
}

func NewOrder(p Order) (*Order, error){
	
	if err := validation(p); err != nil {
		return nil, err
	}

	now := time.Now().UTC()
	return &Order{
		ID: uuid.New(),
		Quantity: p.Quantity,
		Total: p.Total,
		CreatedAt: now,
		UpdatedAt: now,
	}, nil
}

func validation(p Order) error{
	if p.Quantity < 0 {
		return domainErr.ErrNotNegative
	}

	if p.Total < 0 {
		return domainErr.ErrNotNegative
	}

	return nil
}