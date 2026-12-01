-- name: CreateProduct :exec
INSERT INTO products (id, name, price, created_at, updated_at)
VALUES (sqlc.arg(id)::uuid, sqlc.arg(name), sqlc.arg(price),
        sqlc.arg(created_at), sqlc.arg(updated_at));

-- name: GetProductByID :one
SELECT id::text AS id, name, price, created_at, updated_at
FROM products
WHERE id = sqlc.arg(id)::uuid;

-- name: ListProducts :many
SELECT id::text AS id, name, price, created_at, updated_at
FROM products
ORDER BY created_at DESC, id DESC
LIMIT $1 OFFSET $2;

-- name: UpdateProduct :execrows
UPDATE products
SET name = sqlc.arg(name),
    price = sqlc.arg(price),
    updated_at = sqlc.arg(updated_at)
WHERE id = sqlc.arg(id)::uuid;

-- name: DeleteProduct :execrows
DELETE FROM products
WHERE id = sqlc.arg(id)::uuid;