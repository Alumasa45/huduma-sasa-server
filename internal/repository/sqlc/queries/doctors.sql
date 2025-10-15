-- name: CreateDoctor :one
INSERT INTO doctors (
    id,
    tenant_id,
    user_id,
    name,
    specialization,
    license_number,
    consultation_fee,
    consultation_duration,
    accepting_appointments
)
VALUES (
    $1, $2, $3, $4, $5, $6, $7, $8, $9
)
RETURNING *;

-- name: GetDoctorByID :one
SELECT * FROM doctors WHERE id = $1;

-- name: GetDoctorByUserID :one
SELECT * FROM doctors WHERE user_id = $1;

-- name: ListDoctorsByTenant :many
SELECT * FROM doctors WHERE tenant_id = $1;

-- name: ListDoctorsBySpecialization :many
SELECT *
FROM doctors
WHERE specialization = $1
  AND tenant_id = $2
  AND accepting_appointments = true;

-- name: UpdateDoctor :one
UPDATE doctors
SET
  name = $2,
  specialization = $3,
  license_number = $4,
  consultation_fee = $5,
  consultation_duration = $6,
  accepting_appointments = $7
WHERE id = $1
RETURNING *;

-- name: UpdateDoctorAcceptingAppointments :exec
UPDATE doctors SET accepting_appointments = $2 WHERE id = $1;

-- name: UpdateDoctorGoogleCalendar :exec
UPDATE doctors
SET
  google_calendar_connected = $2,
  google_calendar_id = $3,
  google_calendar_refresh_token = $4
WHERE id = $1;

-- name: DeleteDoctor :exec
DELETE FROM doctors WHERE id = $1;

-- name: CountDoctorsByTenant :one
SELECT COUNT(*) FROM doctors WHERE tenant_id = $1;

-- name: GetDoctorWithUser :one
SELECT d.*, u.email as user_email
FROM doctors d
JOIN users u ON d.user_id = u.id
WHERE d.id = $1;
