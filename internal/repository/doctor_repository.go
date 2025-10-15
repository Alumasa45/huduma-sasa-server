package repository

import (
    "context"
    "github.com/google/uuid"
    "telemed.com/huduma/internal/repository/sqlc"
)

type DoctorRepository interface {
    CreateDoctor(ctx context.Context, arg sqlc.CreateDoctorParams) (sqlc.Doctor, error)
    GetDoctorByID(ctx context.Context, id uuid.UUID) (sqlc.Doctor, error)
    GetDoctorByUserID(ctx context.Context, userID uuid.UUID) (sqlc.Doctor, error)
    ListDoctorsByTenant(ctx context.Context, tenantID uuid.UUID) ([]sqlc.Doctor, error)
    ListDoctorsBySpecialization(ctx context.Context, specialization string, tenantID uuid.UUID) ([]sqlc.Doctor, error)
    UpdateDoctor(ctx context.Context, arg sqlc.UpdateDoctorParams) (sqlc.Doctor, error)
    DeleteDoctor(ctx context.Context, id uuid.UUID) error
}
