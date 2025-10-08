package domain

import (
	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"
)

type User struct {
	ID        string `json:"id"`
	Email     string `json:"email"`
	FirstName string `json:"first_name"`
	LastName  string `json:"last_name"`
	Password  string `json:"-"`
	TenantID  string `json:"tenant_id"`
}

type UserWithTenant struct {
	User         *User        `json:"user"`
	TenantName   string       `json:"tenant_name"`
	TenantSlug   string       `json:"tenant_slug"`
	TenantStatus TenantStatus `json:"tenant_status"`
}

func NewUser(email, first_name, last_name, password, tenant_id string) (*User, error) {
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return nil, err
	}
	return &User{
		ID:        uuid.New().String(),
		Email:     email,
		FirstName: first_name,
		LastName:  last_name,
		TenantID:  tenant_id,
		Password:  string(hashedPassword),
	}, nil
}
