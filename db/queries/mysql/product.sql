-- name: CreateProduct :exec
INSERT INTO products (id, name, price, created_at, updated_at)
VALUES (?, ?, ?, ?, ?);

-- name: GetProductByID :one 
SELECT id, name, price, created_at, updated_at
FROM products
WHERE id = ?;

-- name: ListProducts :many
SELECT id, name, price, created_at, updated_at
FROM products
ORDER BY created_at DESC, id DESC
LIMIT ? OFFSET ?;

-- name: UpdateProduct :execrows
UPDATE products
SET name = ?, price = ?, updated_at = ?
WHERE id = ?;

-- name: DeleteProduct :execrows
DELETE FROM products WHERE id = ?;