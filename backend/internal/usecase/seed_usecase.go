package usecase

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"

	"github.com/yehezkiel1086/jobboard/backend/internal/domain"
)

// SeedUsecase handles idempotent startup seeding of the initial admin account.
type SeedUsecase struct {
	users  domain.UserRepository
	hasher domain.PasswordHasher
}

// NewSeedUsecase creates a SeedUsecase.
func NewSeedUsecase(users domain.UserRepository, hasher domain.PasswordHasher) *SeedUsecase {
	return &SeedUsecase{
		users:  users,
		hasher: hasher,
	}
}

// SeedAdmin creates an admin user if email is non-empty and no admin user exists yet.
func (u *SeedUsecase) SeedAdmin(ctx context.Context, email, password string) error {
	email = strings.TrimSpace(strings.ToLower(email))
	if email == "" {
		return nil
	}

	exists, err := u.users.ExistsAdmin(ctx)
	if err != nil {
		return fmt.Errorf("check existing admin: %w", err)
	}
	if exists {
		return nil
	}

	hash, err := u.hasher.Hash(password)
	if err != nil {
		return fmt.Errorf("hash admin seed password: %w", err)
	}

	admin := &domain.User{
		ID:           uuid.New(),
		Email:        email,
		Name:         "Admin",
		PasswordHash: hash,
		Role:         domain.RoleAdmin,
		IsActive:     true,
		CreatedAt:    time.Now().UTC(),
	}

	if err := u.users.Create(ctx, admin); err != nil {
		return fmt.Errorf("create seed admin: %w", err)
	}

	return nil
}
