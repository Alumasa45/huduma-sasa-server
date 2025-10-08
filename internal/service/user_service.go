package service

import (
	"context"
	"errors"

	"telemed.com/huduma/internal/domain"
	"telemed.com/huduma/internal/repository"
)

var ErrUserAlreadyExists = errors.New("user with this email already exists")

type UserService struct {
	repo repository.UserRepository
}

func NewUserService(repo repository.UserRepository) *UserService {
	return &UserService{repo: repo}
}

func (s *UserService) RegisterUser(ctx context.Context, email, firstName, lastName, password, tenantID string) (*domain.User, error) {
	// Check if user already exists
	existingUser, err := s.repo.GetByEmail(ctx, email)
	if err == nil && existingUser != nil {
		return nil, ErrUserAlreadyExists
	}

	// Create new user
	user, err := domain.NewUser(email, firstName, lastName, password, tenantID)
	if err != nil {
		return nil, err
	}

	// Save user to repository
	if err := s.repo.Create(ctx, user); err != nil {
		return nil, err
	}

	return user, nil
}
