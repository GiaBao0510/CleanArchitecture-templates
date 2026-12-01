package postgresql

import (
	"context"

	queries "github.com/GiaBao0510/CleanArchitecture-templates/gen/sqlc/postgres"
	domain "github.com/GiaBao0510/CleanArchitecture-templates/internal/domain/product"
	domainErr "github.com/GiaBao0510/CleanArchitecture-templates/internal/domain/error"
	"github.com/GiaBao0510/CleanArchitecture-templates/pkg/utils"
	"github.com/google/uuid"


	"github.com/jackc/pgx/v5/pgxpool"
)

type ProductRepository struct {
	q *queries.Queries
}

func NewProductRepository(pool *pgxpool.Pool) *ProductRepository {
	return &ProductRepository{q:queries.New(pool)}
}

func (r *ProductRepository) Create(ctx context.Context, u *domain.Product) error {
	
	// Generate a new UUID for the Product
	uuid := uuid.NewString()
	id, err := StringToPostgresUUID(uuid)
	
	if err != nil {
		return err
	}
	return mapError(r.q.CreateProduct(ctx, queries.CreateProductParams{
		ID: id, Name: u.Name, Price: u.Price,
		CreatedAt: toPgtypTimestamptz(u.CreatedAt), 
		UpdatedAt: toPgtypTimestamptz(u.UpdatedAt),
	}))

}
func (r *ProductRepository) GetByID(ctx context.Context, id uuid.UUID) (*domain.Product, error) {
	
	// Convert the UUID to a PostgreSQL-compatible format
	pgID := toPostgresUUID(id)

	// Fetch the Product from the database using the generated SQL query
	row, err := r.q.GetProductByID(ctx, pgID)
	if err != nil {
		return nil, mapError(err)
	}

	// Convert the database row to a domain.Product object
	ProductID, err := utils.StringToUUID(row.ID)
	if err != nil {
		return nil, err
	}

	return &domain.Product{
		ID: ProductID,
		Name: row.Name,
		Price: row.Price,
		CreatedAt: row.CreatedAt.Time,
		UpdatedAt: row.UpdatedAt.Time,
	}, nil
}

func (r *ProductRepository) List(ctx context.Context, limit, offset int32) ([]*domain.Product, error){
	rows, err := r.q.ListProducts(ctx, queries.ListProductsParams{
		Limit: limit,
		Offset: offset,
	})
	if err != nil {
		return nil, mapError(err)
	}

	Products := make([]*domain.Product, len(rows))
	for _, row := range rows {
		ProductID, _ := utils.StringToUUID(row.ID)
		Products = append(Products, &domain.Product{
			ID: ProductID,
			Name: row.Name,
			Price: row.Price,
			CreatedAt: row.CreatedAt.Time,
			UpdatedAt: row.UpdatedAt.Time,
		})
	}
	return Products, nil
}

func (r *ProductRepository) Update(ctx context.Context, u *domain.Product) error{ 
	id := toPostgresUUID(u.ID)
	
	n, err := r.q.UpdateProduct(ctx, queries.UpdateProductParams{
		ID: id,
		Name: u.Name,
		Price: u.Price,
		UpdatedAt: toPgtypTimestamptz(u.UpdatedAt),
	})
	if	 err != nil {
		return mapError(err)
	}

	if n == 0 {
		return domainErr.ErrNotFound
	}

	// Update the Product in the database using the generated SQL query
	return nil
}

func (r *ProductRepository) Delete(ctx context.Context, id uuid.UUID) error{
	pgID := toPostgresUUID(id)
	
	n, err := r.q.DeleteProduct(ctx, pgID)
	if err != nil {
		return mapError(err)
	}

	if n == 0 {
		return domainErr.ErrNotFound
	}

	return nil
}
