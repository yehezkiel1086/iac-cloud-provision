package usecase

import (
	"context"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/yehezkiel1086/jobboard/backend/internal/domain"
)

type memUserRepo struct {
	users []domain.User
}

func (m *memUserRepo) Create(_ context.Context, user *domain.User) error {
	m.users = append(m.users, *user)
	return nil
}

func (m *memUserRepo) GetByID(_ context.Context, _ uuid.UUID) (*domain.User, error) {
	return nil, domain.ErrNotFound
}

func (m *memUserRepo) GetByEmail(_ context.Context, _ string) (*domain.User, error) {
	return nil, domain.ErrNotFound
}

func (m *memUserRepo) ExistsAdmin(_ context.Context) (bool, error) {
	for _, u := range m.users {
		if u.Role == domain.RoleAdmin {
			return true, nil
		}
	}
	return false, nil
}

func (m *memUserRepo) List(_ context.Context) ([]domain.User, error) {
	return m.users, nil
}

func (m *memUserRepo) ListWithApplications(_ context.Context, _ domain.UserFilter) ([]domain.UserWithApplications, int, error) {
	return nil, 0, nil
}

func (m *memUserRepo) GetByIDWithApplications(_ context.Context, _ uuid.UUID) (*domain.UserWithApplications, error) {
	return nil, domain.ErrNotFound
}

func (m *memUserRepo) UpdateActive(_ context.Context, _ uuid.UUID, _ bool) error {
	return nil
}

func (m *memUserRepo) Delete(_ context.Context, _ uuid.UUID) error {
	return nil
}

type stubHasher struct{}

func (stubHasher) Hash(password string) (string, error) { return "hashed:" + password, nil }
func (stubHasher) Compare(hash, password string) error  { return nil }

func TestSeedUsecase_SeedAdmin(t *testing.T) {
	t.Run("skips when email is empty", func(t *testing.T) {
		repo := &memUserRepo{}
		uc := NewSeedUsecase(repo, stubHasher{})

		err := uc.SeedAdmin(context.Background(), "", "secret")
		require.NoError(t, err)
		assert.Empty(t, repo.users)
	})

	t.Run("creates admin once and is idempotent", func(t *testing.T) {
		repo := &memUserRepo{}
		uc := NewSeedUsecase(repo, stubHasher{})

		err := uc.SeedAdmin(context.Background(), "Admin@Example.com", "secret123")
		require.NoError(t, err)
		require.Len(t, repo.users, 1)
		assert.Equal(t, "admin@example.com", repo.users[0].Email)
		assert.Equal(t, domain.RoleAdmin, repo.users[0].Role)
		assert.True(t, repo.users[0].IsActive)

		err = uc.SeedAdmin(context.Background(), "Admin@Example.com", "secret123")
		require.NoError(t, err)
		assert.Len(t, repo.users, 1)
	})
}
