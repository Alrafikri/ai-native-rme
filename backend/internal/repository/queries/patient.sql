-- name: CreatePatient :one
INSERT INTO patients (
    tenant_id, clinic_id, medical_record_no, nik, name, birth_place, birth_date,
    gender, address, city, province, phone, email, blood_type, bpjs_id, allergies
) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15, $16)
RETURNING *;

-- name: GetPatientByID :one
SELECT * FROM patients WHERE id = $1 AND tenant_id = $2;

-- name: ListPatients :many
SELECT * FROM patients
WHERE tenant_id = $1 AND clinic_id = $2
ORDER BY created_at DESC
LIMIT $3 OFFSET $4;

-- name: CountPatients :one
SELECT COUNT(*) FROM patients WHERE tenant_id = $1 AND clinic_id = $2;

-- name: SearchPatients :many
SELECT * FROM patients
WHERE tenant_id = $1 AND clinic_id = $2
AND (name ILIKE '%' || $3 || '%' OR nik ILIKE '%' || $3 || '%' OR medical_record_no ILIKE '%' || $3 || '%')
ORDER BY name
LIMIT 20;

-- name: UpdatePatient :one
UPDATE patients SET
    name = $3, birth_place = $4, birth_date = $5, gender = $6,
    address = $7, city = $8, province = $9, phone = $10, email = $11,
    blood_type = $12, bpjs_id = $13, allergies = $14, is_active = $15,
    updated_at = NOW()
WHERE id = $1 AND tenant_id = $2
RETURNING *;

-- name: GetNextMedicalRecordNo :one
SELECT COALESCE(MAX(medical_record_no::int), 0) + 1 FROM patients WHERE tenant_id = $1;
