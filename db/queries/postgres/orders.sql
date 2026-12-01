-- name: CreateOrder :exec
INSERT INTO orders (id, quantity, total, created_at, updated_at)
VALUES (sqlc.arg(id)::uuid, sqlc.arg(quantity), sqlc.arg(total),
        sqlc.arg(created_at), sqlc.arg(updated_at));

-- name: GetOrderByID :one
SELECT id::text AS id, quantity, total, created_at, updated_at
FROM orders
WHERE id = sqlc.arg(id)::uuid;

-- name: ListOrders :many
SELECT id::text AS id, quantity, total, created_at, updated_at
FROM orders
ORDER BY created_at DESC, id DESC
LIMIT $1 OFFSET $2;

-- name: UpdateOrder :execrows
UPDATE orders
SET quantity = sqlc.arg(quantity),
    total = sqlc.arg(total),
    updated_at = sqlc.arg(updated_at)
WHERE id = sqlc.arg(id)::uuid;

-- name: DeleteOrder :execrows
DELETE FROM orders
WHERE id = sqlc.arg(id)::uuid;