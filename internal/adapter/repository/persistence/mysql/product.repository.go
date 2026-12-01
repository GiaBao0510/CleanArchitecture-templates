package mysql

import (
	"context"
	"database/sql"
	"errors"

	queries "github.com/GiaBao0510/CleanArchitecture-templates/gen/sqlc/mysql"
	domain "github.com/GiaBao0510/CleanArchitecture-templates/internal/domain/product"
	domainErr "github.com/GiaBao0510/CleanArchitecture-templates/internal/domain/error"
	"github.com/GiaBao0510/CleanArchitecture-templates/pkg/utils"
	"github.com/google/uuid"
)

type ProductRepository struct {
	q *queries.Queries
}

func NewProductRepository(db *sql.DB) *ProductRepository {
	return &ProductRepository{q: queries.New(db)}
}

func (r *ProductRepository) Create(ctx context.Context, p *domain.Product) error {
	return mapError(r.q.CreateProduct(ctx, queries.CreateProductParams{
		ID: uuid.NewString(), Name: p.Name, Price: p.Price, 
		CreatedAt: p.CreatedAt, UpdatedAt: p.UpdatedAt,
	}))
}

func (r *ProductRepository) GetByID(ctx context.Context, id uuid.UUID) (*domain.Product, error) {
	ID := id.String()

	row, err := r.q.GetProductByID(ctx, ID)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, domainErr.ErrNotFound
	}
	if err != nil {
		return nil, err
	}

	productID, err := utils.StringToUUID(row.ID)
	if err != nil {
		return nil, err
	}

	return &domain.Product{
		ID: productID, Name: row.Name, Price: row.Price,
		CreatedAt: row.CreatedAt, UpdatedAt: row.UpdatedAt,
	}, nil
}

func (r *ProductRepository) List(ctx context.Context, limit, offset int32) ([]*domain.Product, error){
	rows, err := r.q.ListProducts(ctx, queries.ListProductsParams{
		Limit: limit, Offset: offset,
	})
	if err != nil {
		return nil, err
	}

	products := make([]*domain.Product, 0, len(rows))
	for _, row := range rows {
		productID, err := utils.StringToUUID(row.ID)
		if err != nil {
			return nil, err
		}
		products = append(products, &domain.Product{
			ID: productID, Name: row.Name, Price: row.Price,
			CreatedAt: row.CreatedAt, UpdatedAt: row.UpdatedAt,
		})
	}
	return products, nil
}

func (r *ProductRepository) Update(ctx context.Context, p *domain.Product) error {
	productID := utils.UUIDtoString(p.ID)

	n, err := r.q.UpdateProduct(ctx, queries.UpdateProductParams{
		ID: productID, Name: p.Name, Price: p.Price,
		UpdatedAt: p.UpdatedAt,
	})
	if err != nil {
		return mapError(err)
	}
	if n == 0 {
		return domainErr.ErrNotFound
	}

	return nil
}

func (r *ProductRepository) Delete(ctx context.Context, id uuid.UUID) error {
	productID := utils.UUIDtoString(id)

	n, err := r.q.DeleteProduct(ctx, productID)
	if err != nil {
		return mapError(err)
	}
	if n == 0 {
		return domainErr.ErrNotFound
	}
	return nil
}
