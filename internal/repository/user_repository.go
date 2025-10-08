package repository

import (
	"context"

	"github.com/jackc/pgx/v5/pgxpool"
	"telemed.com/huduma/internal/domain"
	"telemed.com/huduma/internal/repository/sqlc"
)

type UserRepository interface {
	Create(ctx context.Context, user *domain.User) error
	GetByID(ctx context.Context, id string) (*domain.User, error)
	GetByEmail(ctx context.Context, email string) (*domain.User, error)
	ListByTenant(ctx context.Context, tenantID string) ([]*domain.User, error)
	Update(ctx context.Context, user *domain.User) error
	Delete(ctx context.Context, id string) error
	UpdateUserLastLogin(ctx context.Context, userID string) error
	GetUserWithTenant(ctx context.Context, userID string) (*domain.UserWithTenant, error)
	GetUserByEmailAndTenantWithTenant(ctx context.Context, email, tenantID string) (*domain.UserWithTenant, error)
}

type userRepository struct {
	queries *sqlc.Queries
	db      *pgxpool.Pool
}

func NewUserRepository(db *pgxpool.Pool) UserRepository {
	return &userRepository{
		queries: sqlc.New(db),
		db:      db,
	}
}

func (r *userRepository) Create(ctx context.Context, user *domain.User) error {
	result, err := r.queries.CreateUser(ctx, sqlc.CreateUserParams{
		ID:        stringToUUID(user.ID),
		Email:     user.Email,
		FirstName: user.FirstName,
		LastName:  user.LastName,
		Password:  user.Password,
		TenantID:  stringToUUID(user.TenantID),
	})
	if err != nil {
		return err
	}

	// Update user with values from database (including auto-generated timestamps)
	user.ID = uuidToString(result.ID)
	user.Email = result.Email
	user.FirstName = result.FirstName
	user.LastName = result.LastName
	user.Password = result.Password
	user.TenantID = uuidToString(result.TenantID)

	return nil
}

func (r *userRepository) GetByID(ctx context.Context, id string) (*domain.User, error) {
	result, err := r.queries.GetUserByID(ctx, stringToUUID(id))
	if err != nil {
		return nil, err
	}
	return &domain.User{
		ID:        uuidToString(result.ID),
		Email:     result.Email,
		FirstName: result.FirstName,
		LastName:  result.LastName,
		Password:  result.Password,
		TenantID:  uuidToString(result.TenantID),
	}, nil
}

func (r *userRepository) GetByEmail(ctx context.Context, email string) (*domain.User, error) {
	result, err := r.queries.GetUserByEmail(ctx, email)
	if err != nil {
		return nil, err
	}
	return &domain.User{
		ID:        uuidToString(result.ID),
		Email:     result.Email,
		FirstName: result.FirstName,
		LastName:  result.LastName,
		Password:  result.Password,
		TenantID:  uuidToString(result.TenantID),
	}, nil
}

func (r *userRepository) ListByTenant(ctx context.Context, tenantID string) ([]*domain.User, error) {
	results, err := r.queries.ListUsersByTenant(ctx, stringToUUID(tenantID))
	if err != nil {
		return nil, err
	}

	users := make([]*domain.User, len(results))
	for i, result := range results {
		users[i] = &domain.User{
			ID:        uuidToString(result.ID),
			Email:     result.Email,
			FirstName: result.FirstName,
			LastName:  result.LastName,
			Password:  result.Password,
			TenantID:  uuidToString(result.TenantID),
		}
	}
	return users, nil
}

func (r *userRepository) Update(ctx context.Context, user *domain.User) error {
	_, err := r.queries.UpdateUser(ctx, sqlc.UpdateUserParams{
		ID:        stringToUUID(user.ID),
		FirstName: user.FirstName,
		LastName:  user.LastName,
	})
	return err
}

func (r *userRepository) Delete(ctx context.Context, id string) error {
	return r.queries.DeleteUser(ctx, stringToUUID(id))
}

func (r *userRepository) UpdateUserLastLogin(ctx context.Context, userID string) error {
	return r.queries.UpdateUserLastLogin(ctx, stringToUUID(userID))
}

func (r *userRepository) GetUserWithTenant(ctx context.Context, userID string) (*domain.UserWithTenant, error) {
	result, err := r.queries.GetUserWithTenant(ctx, stringToUUID(userID))
	if err != nil {
		return nil, err
	}

	return &domain.UserWithTenant{
		User: &domain.User{
			ID:        uuidToString(result.ID),
			Email:     result.Email,
			FirstName: result.FirstName,
			LastName:  result.LastName,
			Password:  result.Password,
			TenantID:  uuidToString(result.TenantID),
		},
		TenantName:   result.TenantName,
		TenantSlug:   result.TenantSlug,
		TenantStatus: domain.TenantStatus(result.TenantStatus),
	}, nil
}

func (r *userRepository) GetUserByEmailAndTenantWithTenant(ctx context.Context, email, tenantID string) (*domain.UserWithTenant, error) {
	result, err := r.queries.GetUserByEmailAndTenantWithTenant(ctx, sqlc.GetUserByEmailAndTenantWithTenantParams{
		Email:    email,
		TenantID: stringToUUID(tenantID),
	})
	if err != nil {
		return nil, err
	}

	return &domain.UserWithTenant{
		User: &domain.User{
			ID:        uuidToString(result.ID),
			Email:     result.Email,
			FirstName: result.FirstName,
			LastName:  result.LastName,
			Password:  result.Password,
			TenantID:  uuidToString(result.TenantID),
		},
		TenantName:   result.TenantName,
		TenantSlug:   result.TenantSlug,
		TenantStatus: domain.TenantStatus(result.TenantStatus),
	}, nil
}
