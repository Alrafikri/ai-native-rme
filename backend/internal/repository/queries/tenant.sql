-- name: CreateTenant :one
INSERT INTO tenants (name, slug) VALUES ($1, $2) RETURNING *;

-- name: GetTenantBySlug :one
SELECT * FROM tenants WHERE slug = $1;

-- name: CreateUser :one
INSERT INTO users (tenant_id, email, password_hash, name, phone)
VALUES ($1, $2, $3, $4, $5) RETURNING *;

-- name: GetUserByEmail :one
SELECT * FROM users WHERE email = $1;

-- name: GetUserByID :one
SELECT * FROM users WHERE id = $1;

-- name: CreateClinic :one
INSERT INTO clinics (tenant_id, name, address, phone, city, province)
VALUES ($1, $2, $3, $4, $5, $6) RETURNING *;

-- name: GetClinicByID :one
SELECT * FROM clinics WHERE id = $1 AND tenant_id = $2;

-- name: CreateStaff :one
INSERT INTO staff (tenant_id, clinic_id, user_id, role, sip, str, specialty)
VALUES ($1, $2, $3, $4, $5, $6, $7) RETURNING *;

-- name: GetStaffByUserID :one
SELECT s.*, u.name, u.email FROM staff s
JOIN users u ON u.id = s.user_id
WHERE s.user_id = $1 AND s.tenant_id = $2;

-- name: ListDoctors :many
SELECT s.*, u.name, u.email FROM staff s
JOIN users u ON u.id = s.user_id
WHERE s.role = 'doctor' AND s.tenant_id = $1 AND s.clinic_id = $2
ORDER BY u.name;
