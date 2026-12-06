package usecase

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"

	"github.com/yehezkiel1086/jobboard/backend/internal/domain"
)

// LoginResult holds the issued access token and authenticated user.
type LoginResult struct {
	AccessToken string
	ExpiresIn   int64
	User        *domain.User
}

// AuthUsecase handles user registration, login, and profile retrieval.
type AuthUsecase struct {
	users    domain.UserRepository
	hasher   domain.PasswordHasher
	tokens   domain.TokenService
	tokenTTL time.Duration
}

// NewAuthUsecase creates an AuthUsecase.
func NewAuthUsecase(users domain.UserRepository, hasher domain.PasswordHasher, tokens domain.TokenService, tokenTTL time.Duration) *AuthUsecase {
	return &AuthUsecase{
		users:    users,
		hasher:   hasher,
		tokens:   tokens,
		tokenTTL: tokenTTL,
	}
}

// Register creates a new user account with role "user".
func (u *AuthUsecase) Register(ctx context.Context, name, email, password string) (*domain.User, error) {
	name = strings.TrimSpace(name)
	email = strings.TrimSpace(strings.ToLower(email))

	if name == "" || email == "" || len(password) < 8 {
		return nil, domain.ErrValidation
	}

	existing, err := u.users.GetByEmail(ctx, email)
	if err == nil && existing != nil {
		return nil, domain.ErrEmailTaken
	}
	if err != nil && !errors.Is(err, domain.ErrNotFound) {
		return nil, fmt.Errorf("check existing email: %w", err)
	}

	hash, err := u.hasher.Hash(password)
	if err != nil {
		return nil, fmt.Errorf("hash password: %w", err)
	}

	user := &domain.User{
		ID:           uuid.New(),
		Email:        email,
		Name:         name,
		PasswordHash: hash,
		Role:         domain.RoleUser,
		IsActive:     true,
		CreatedAt:    time.Now().UTC(),
	}

	if err := u.users.Create(ctx, user); err != nil {
		return nil, err
	}

	return user, nil
}

// Login authenticates a user by email and password and issues a JWT.
func (u *AuthUsecase) Login(ctx context.Context, email, password string) (*LoginResult, error) {
	email = strings.TrimSpace(strings.ToLower(email))

	user, err := u.users.GetByEmail(ctx, email)
	if err != nil {
		if errors.Is(err, domain.ErrNotFound) {
			return nil, domain.ErrInvalidCredentials
		}
		return nil, fmt.Errorf("lookup user by email: %w", err)
	}

	if err := u.hasher.Compare(user.PasswordHash, password); err != nil {
		return nil, domain.ErrInvalidCredentials
	}

	if !user.IsActive {
		return nil, domain.ErrUserInactive
	}

	token, err := u.tokens.Generate(user)
	if err != nil {
		return nil, fmt.Errorf("generate access token: %w", err)
	}

	return &LoginResult{
		AccessToken: token,
		ExpiresIn:   int64(u.tokenTTL.Seconds()),
		User:        user,
	}, nil
}

// Me returns the currently authenticated active user.
func (u *AuthUsecase) Me(ctx context.Context, userID uuid.UUID) (*domain.User, error) {
	user, err := u.users.GetByID(ctx, userID)
	if err != nil {
		return nil, err
	}
	if !user.IsActive {
		return nil, domain.ErrUserInactive
	}
	return user, nil
}
