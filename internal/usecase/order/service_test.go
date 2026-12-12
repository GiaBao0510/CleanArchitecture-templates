package order

import (
	"context"
	"errors"
	"testing"
	"log/slog"

	domainErr "github.com/GiaBao0510/CleanArchitecture-templates/internal/domain/error"
	domain "github.com/GiaBao0510/CleanArchitecture-templates/internal/domain/order"
	"github.com/google/uuid"
)

type testRepository struct {
	order  *domain.Order
	limit  int32
	offset int32
}

func (r *testRepository) Create(_ context.Context, o *domain.Order) error {
	r.order = o
	return nil
}

func (r *testRepository) GetByID(_ context.Context, id uuid.UUID) (*domain.Order, error) {
	if r.order == nil || r.order.ID != id {
		return nil, domainErr.ErrNotFound
	}
	return r.order, nil
}

func (r *testRepository) List(_ context.Context, limit, offset int32) ([]*domain.Order, error) {
	r.limit, r.offset = limit, offset
	if r.order == nil {
		return []*domain.Order{}, nil
	}
	return []*domain.Order{r.order}, nil
}

func (r *testRepository) Update(_ context.Context, o *domain.Order) error {
	r.order = o
	return nil
}

func (r *testRepository) Delete(_ context.Context, id uuid.UUID) error {
	if r.order == nil || r.order.ID != id {
		return domainErr.ErrNotFound
	}
	r.order = nil
	return nil
}

type testPublisher struct {
	events []domain.Event
}

func (p *testPublisher) Publish(_ context.Context, event domain.Event) error {
	p.events = append(p.events, event)
	return nil
}

func TestOrderServiceLifecycle(t *testing.T) {
	ctx := context.Background()
	repo := &testRepository{}
	publisher := &testPublisher{}
	log := slog.Logger{}
	service := NewService(repo, publisher, &log)

	created, err := service.Create(ctx, CreateOrderRequest{Quantity: 2, Total: 15})
	if err != nil {
		t.Fatalf("Create() error = %v", err)
	}
	if created.ID == uuid.Nil || len(publisher.events) != 1 || publisher.events[0].Type != string(domain.EventTypeOrderCreated) {
		t.Fatal("Create() should persist an order and publish its created event")
	}

	got, err := service.Get(ctx, created.ID)
	if err != nil || got.ID != created.ID {
		t.Fatalf("Get() = (%v, %v), want order %s", got, err, created.ID)
	}

	updated, err := service.Update(ctx, UpdateOrderRequest{ID: created.ID, Quantity: 3, Total: 25})
	if err != nil || updated.Quantity != 3 || updated.Total != 25 {
		t.Fatalf("Update() = (%v, %v), want updated order", updated, err)
	}
	if publisher.events[len(publisher.events)-1].Type != string(domain.EventTypeOrderUpdated) {
		t.Fatal("Update() should publish the updated event")
	}

	if _, err := service.List(ctx, ListOrderRequest{Limit: 0, Offset: -1}); err != nil {
		t.Fatalf("List() error = %v", err)
	}
	if repo.limit != 10 || repo.offset != 0 {
		t.Fatalf("List() pagination = (%d, %d), want (10, 0)", repo.limit, repo.offset)
	}

	if err := service.Delete(ctx, created.ID); err != nil {
		t.Fatalf("Delete() error = %v", err)
	}
	if repo.order != nil || publisher.events[len(publisher.events)-1].Type != string(domain.EventTypeOrderDeleted) {
		t.Fatal("Delete() should remove the order and publish its deleted event")
	}
}

func TestOrderServiceRejectsInvalidCreate(t *testing.T) {
	repo := &testRepository{}
	publisher := &testPublisher{}
	log := slog.Logger{}
	service := NewService(repo, publisher, &log)

	_, err := service.Create(context.Background(), CreateOrderRequest{ Quantity: -1, Total: 100})
	if !errors.Is(err, domainErr.ErrNotNegative) {
		t.Fatalf("Create() error = %v, want %v", err, domainErr.ErrNotNegative)
	}
	if repo.order != nil || len(publisher.events) != 0 {
		t.Fatal("invalid orders must not be persisted or published")
	}
}
