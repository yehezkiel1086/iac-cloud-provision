package infrastructure

import (
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/yehezkiel1086/jobboard/backend/internal/domain"
)

func TestJWTService_GenerateAndVerify(t *testing.T) {
	svc := NewJWTService("test-secret-key", 15*time.Minute)
	user := &domain.User{
		ID:    uuid.New(),
		Email: "user@example.com",
		Role:  domain.RoleAdmin,
	}

	token, err := svc.Generate(user)
	require.NoError(t, err)
	require.NotEmpty(t, token)

	claims, err := svc.Verify(token)
	require.NoError(t, err)
	assert.Equal(t, user.ID, claims.UserID)
	assert.Equal(t, user.Email, claims.Email)
	assert.Equal(t, domain.RoleAdmin, claims.Role)

	wrongSvc := NewJWTService("different-secret", 15*time.Minute)
	_, err = wrongSvc.Verify(token)
	require.ErrorIs(t, err, domain.ErrUnauthorized)

	expiredSvc := NewJWTService("test-secret-key", -1*time.Minute)
	expiredToken, err := expiredSvc.Generate(user)
	require.NoError(t, err)
	_, err = svc.Verify(expiredToken)
	require.ErrorIs(t, err, domain.ErrUnauthorized)
}
