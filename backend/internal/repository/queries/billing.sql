-- name: CreateInvoice :one
INSERT INTO invoices (tenant_id, clinic_id, encounter_id, patient_id, invoice_number, sub_total, tax, total, payment_method, status)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10) RETURNING *;

-- name: GetInvoiceByID :one
SELECT i.*, p.name as patient_name, p.nik
FROM invoices i
JOIN patients p ON p.id = i.patient_id
WHERE i.id = $1 AND i.tenant_id = $2;

-- name: ListInvoices :many
SELECT i.*, p.name as patient_name, p.nik
FROM invoices i
JOIN patients p ON p.id = i.patient_id
WHERE i.tenant_id = $1 AND i.clinic_id = $2
ORDER BY i.created_at DESC
LIMIT $3 OFFSET $4;

-- name: CountInvoices :one
SELECT COUNT(*) FROM invoices WHERE tenant_id = $1 AND clinic_id = $2;

-- name: UpdateInvoicePayment :one
UPDATE invoices SET payment_method = $3, status = $4, updated_at = NOW()
WHERE id = $1 AND tenant_id = $2 RETURNING *;

-- name: CreateInvoiceItem :one
INSERT INTO invoice_items (invoice_id, item_type, item_name, quantity, unit_price, total_price)
VALUES ($1, $2, $3, $4, $5, $6) RETURNING *;

-- name: ListInvoiceItems :many
SELECT ii.* FROM invoice_items ii WHERE ii.invoice_id = $1 ORDER BY ii.id;
