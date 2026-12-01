-- name: CreateOrder :exec
INSERT INTO orders (id, quantity, total, created_at, updated_at)
VALUES (?, ?, ?, ?, ?);

-- name: GetOrderByID :one 
SELECT id, quantity, total, created_at, updated_at
FROM orders
WHERE id = ?;

-- name: ListOrders :many
SELECT id, quantity, total, created_at, updated_at
FROM orders
ORDER BY created_at DESC, id DESC
LIMIT ? OFFSET ?;

-- name: UpdateOrder :execrows
UPDATE orders
SET quantity = ?, total = ?, updated_at = ?
WHERE id = ?;

-- name: DeleteOrder :execrows
DELETE FROM orders WHERE id = ?;