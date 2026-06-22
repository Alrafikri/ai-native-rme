-- name: CreateAppointment :one
INSERT INTO appointments (tenant_id, clinic_id, patient_id, doctor_id, appointment_time, complaint, status, queue_number)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8) RETURNING *;

-- name: GetAppointmentByID :one
SELECT a.*, p.name as patient_name, p.nik, u.name as doctor_name
FROM appointments a
JOIN patients p ON p.id = a.patient_id
JOIN staff s ON s.id = a.doctor_id
JOIN users u ON u.id = s.user_id
WHERE a.id = $1 AND a.tenant_id = $2;

-- name: ListAppointments :many
SELECT a.*, p.name as patient_name, p.nik, u.name as doctor_name
FROM appointments a
JOIN patients p ON p.id = a.patient_id
JOIN staff s ON s.id = a.doctor_id
JOIN users u ON u.id = s.user_id
WHERE a.tenant_id = $1 AND a.clinic_id = $2
  AND a.appointment_time::date = $3::date
ORDER BY a.appointment_time, a.queue_number;

-- name: ListPatientAppointments :many
SELECT a.*, u.name as doctor_name
FROM appointments a
JOIN staff s ON s.id = a.doctor_id
JOIN users u ON u.id = s.user_id
WHERE a.patient_id = $1 AND a.tenant_id = $2
ORDER BY a.appointment_time DESC
LIMIT 20;

-- name: UpdateAppointmentStatus :one
UPDATE appointments SET status = $3, updated_at = NOW()
WHERE id = $1 AND tenant_id = $2 RETURNING *;

-- name: GetNextQueueNumber :one
SELECT COALESCE(MAX(queue_number), 0) + 1 FROM appointments
WHERE tenant_id = $1 AND clinic_id = $2 AND appointment_time::date = $3::date;
