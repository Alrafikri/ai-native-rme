-- name: ListInventory :many
SELECT * FROM inventory_items
WHERE tenant_id = $1 AND clinic_id = $2
ORDER BY name
LIMIT $3 OFFSET $4;

-- name: CountInventory :one
SELECT COUNT(*) FROM inventory_items
WHERE tenant_id = $1 AND clinic_id = $2;

-- name: CreateInventory :one
INSERT INTO inventory_items (tenant_id, clinic_id, name, category, stock, unit, buying_price, selling_price, expiry_date, min_stock)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)
RETURNING *;

-- name: UpdateInventory :one
UPDATE inventory_items
SET name = $3, category = $4, stock = $5, unit = $6, buying_price = $7, selling_price = $8, expiry_date = $9, min_stock = $10, updated_at = NOW()
WHERE id = $1 AND tenant_id = $2
RETURNING *;

-- name: GetInventoryByID :one
SELECT * FROM inventory_items
WHERE id = $1 AND tenant_id = $2;
