package domain

import (
	"context"
	"io"
	"time"

	"github.com/google/uuid"
)

// TokenClaims holds authenticated user identity claims.
type TokenClaims struct {
	UserID uuid.UUID
	Email  string
	Role   Role
}

// PasswordHasher abstracts password hashing and verification.
type PasswordHasher interface {
	Hash(password string) (string, error)
	Compare(hash, password string) error
}

// TokenService abstracts JWT generation and verification.
type TokenService interface {
	Generate(user *User) (string, error)
	Verify(token string) (*TokenClaims, error)
}

// Cache abstracts key-value caching.
type Cache interface {
	Get(ctx context.Context, key string) ([]byte, error)
	Set(ctx context.Context, key string, val []byte, ttl time.Duration) error
	Delete(ctx context.Context, keys ...string) error
	DeleteByPrefix(ctx context.Context, prefix string) error
	Ping(ctx context.Context) error
}

// EventPublisher abstracts domain event publishing.
type EventPublisher interface {
	Publish(ctx context.Context, routingKey string, payload any) error
	Ping(ctx context.Context) error
}

// FileStorage abstracts safe file persistence.
type FileStorage interface {
	Save(ctx context.Context, originalName string, contentType string, r io.Reader, maxBytes int64) (storedName string, size int64, err error)
	Open(ctx context.Context, storedName string) (io.ReadCloser, error)
	Delete(ctx context.Context, storedName string) error
}

// ComponentPinger checks the health of a backend dependency.
type ComponentPinger interface {
	Name() string
	Ping(ctx context.Context) error
}
