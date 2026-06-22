-- name: CreateEncounter :one
INSERT INTO encounters (tenant_id, clinic_id, patient_id, doctor_id, appointment_id, encounter_type, status)
VALUES ($1, $2, $3, $4, $5, $6, $7) RETURNING *;

-- name: GetEncounterByID :one
SELECT e.*, p.name as patient_name, p.nik, u.name as doctor_name
FROM encounters e
JOIN patients p ON p.id = e.patient_id
JOIN staff s ON s.id = e.doctor_id
JOIN users u ON u.id = s.user_id
WHERE e.id = $1 AND e.tenant_id = $2;

-- name: ListEncounters :many
SELECT e.*, p.name as patient_name, p.nik, u.name as doctor_name
FROM encounters e
JOIN patients p ON p.id = e.patient_id
JOIN staff s ON s.id = e.doctor_id
JOIN users u ON u.id = s.user_id
WHERE e.tenant_id = $1 AND e.clinic_id = $2
ORDER BY e.encounter_date DESC
LIMIT $3 OFFSET $4;

-- name: CompleteEncounter :one
UPDATE encounters SET status = 'completed', updated_at = NOW()
WHERE id = $1 AND tenant_id = $2 RETURNING *;

-- name: UpsertMedicalRecord :one
INSERT INTO medical_records (tenant_id, encounter_id, patient_id, subjective, objective, assessment, plan, diagnosis_code, diagnosis_description, procedure_code, procedure_description, created_by)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12)
ON CONFLICT (encounter_id) DO UPDATE SET
    subjective = EXCLUDED.subjective,
    objective = EXCLUDED.objective,
    assessment = EXCLUDED.assessment,
    plan = EXCLUDED.plan,
    diagnosis_code = EXCLUDED.diagnosis_code,
    diagnosis_description = EXCLUDED.diagnosis_description,
    procedure_code = EXCLUDED.procedure_code,
    procedure_description = EXCLUDED.procedure_description,
    updated_at = NOW()
RETURNING *;

-- name: GetMedicalRecord :one
SELECT * FROM medical_records WHERE encounter_id = $1 AND tenant_id = $2;

-- name: CreateVitalSigns :one
INSERT INTO vital_signs (tenant_id, encounter_id, patient_id, systolic_bp, diastolic_bp, heart_rate, temperature, respiratory_rate, spo2, weight, height)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11) RETURNING *;

-- name: GetVitalSigns :many
SELECT * FROM vital_signs WHERE encounter_id = $1 AND tenant_id = $2
ORDER BY recorded_at DESC;

-- name: CreatePrescription :one
INSERT INTO prescriptions (tenant_id, encounter_id, patient_id, drug_name, dosage, quantity, unit, instruction, notes)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9) RETURNING *;

-- name: ListPrescriptions :many
SELECT * FROM prescriptions
WHERE tenant_id = $1 AND encounter_id = $2
ORDER BY created_at;

-- name: CreateLabOrder :one
INSERT INTO lab_orders (tenant_id, encounter_id, patient_id, test_name, normal_range, notes)
VALUES ($1, $2, $3, $4, $5, $6) RETURNING *;

-- name: UpdateLabResult :one
UPDATE lab_orders SET result = $3, status = 'completed', updated_at = NOW()
WHERE id = $1 AND tenant_id = $2 RETURNING *;

-- name: ListLabOrders :many
SELECT * FROM lab_orders
WHERE tenant_id = $1 AND encounter_id = $2
ORDER BY created_at;
