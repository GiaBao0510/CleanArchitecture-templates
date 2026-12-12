package product

import (
	"context"
	"errors"
	"log/slog"
	"testing"

	domainErr "github.com/GiaBao0510/CleanArchitecture-templates/internal/domain/error"
	domain "github.com/GiaBao0510/CleanArchitecture-templates/internal/domain/product"
	"github.com/google/uuid"
)

type testRepository struct {
	product *domain.Product
	limit   int32
	offset  int32
}

func (r *testRepository) Create(_ context.Context, p *domain.Product) error {
	r.product = p
	return nil
}

func (r *testRepository) GetByID(_ context.Context, id uuid.UUID) (*domain.Product, error) {
	if r.product == nil || r.product.ID != id {
		return nil, domainErr.ErrNotFound
	}
	return r.product, nil
}

func (r *testRepository) List(_ context.Context, limit, offset int32) ([]*domain.Product, error) {
	r.limit, r.offset = limit, offset
	if r.product == nil {
		return []*domain.Product{}, nil
	}
	return []*domain.Product{r.product}, nil
}

func (r *testRepository) Update(_ context.Context, p *domain.Product) error {
	r.product = p
	return nil
}

func (r *testRepository) Delete(_ context.Context, id uuid.UUID) error {
	if r.product == nil || r.product.ID != id {
		return domainErr.ErrNotFound
	}
	r.product = nil
	return nil
}

type testPublisher struct {
	events []domain.Event
}

func (p *testPublisher) Publish(_ context.Context, event domain.Event) error {
	p.events = append(p.events, event)
	return nil
}

func TestProductServiceLifecycle(t *testing.T) {
	ctx := context.Background()
	repo := &testRepository{}
	publisher := &testPublisher{}
	log := slog.Logger{}
	service := NewService(repo, publisher, &log)

	created, err := service.Create(ctx,  CreateProductRequest{ "Widget", 15})
	if err != nil {
		t.Fatalf("Create() error = %v", err)
	}
	if created.ID == uuid.Nil || len(publisher.events) != 1 || publisher.events[0].Type != string(domain.EventTypeProductCreated) {
		t.Fatal("Create() should persist a product and publish its created event")
	}

	got, err := service.Get(ctx, created.ID)
	if err != nil || got.ID != created.ID {
		t.Fatalf("Get() = (%v, %v), want product %s", got, err, created.ID)
	}

	updated, err := service.Update(ctx, UpdateProductRequest{ID: created.ID, Name: "Updated widget", Price: 20})
	if err != nil || updated.Name != "Updated widget" || updated.Price != 20 {
		t.Fatalf("Update() = (%v, %v), want updated product", updated, err)
	}
	if publisher.events[len(publisher.events)-1].Type != string(domain.EventTypeProductUpdated) {
		t.Fatal("Update() should publish the updated event")
	}

	if _, err := service.List(ctx, ListProductRequest{Limit: 0, Offset: -1}); err != nil {
		t.Fatalf("List() error = %v", err)
	}
	if repo.limit != 10 || repo.offset != 0 {
		t.Fatalf("List() pagination = (%d, %d), want (10, 0)", repo.limit, repo.offset)
	}

	if err := service.Delete(ctx, created.ID); err != nil {
		t.Fatalf("Delete() error = %v", err)
	}
	if repo.product != nil || publisher.events[len(publisher.events)-1].Type != string(domain.EventTypeProductDeleted) {
		t.Fatal("Delete() should remove the product and publish its deleted event")
	}
}

func TestProductServiceRejectsInvalidCreate(t *testing.T) {
	repo := &testRepository{}
	publisher := &testPublisher{}
	log := slog.Logger{}
	service := NewService(repo, publisher, &log)

	_, err := service.Create(context.Background(), CreateProductRequest{Price: 1,Name: "test"})
	if !errors.Is(err, domainErr.ErrNameIsRequired) {
		t.Fatalf("Create() error = %v, want %v", err, domainErr.ErrNameIsRequired)
	}
	if repo.product != nil || len(publisher.events) != 0 {
		t.Fatal("invalid products must not be persisted or published")
	}
}
