package usecase

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/yehezkiel1086/jobboard/backend/internal/domain"
)

type authMemRepo struct {
	byEmail map[string]*domain.User
	byID    map[uuid.UUID]*domain.User
}

func newAuthMemRepo() *authMemRepo {
	return &authMemRepo{
		byEmail: make(map[string]*domain.User),
		byID:    make(map[uuid.UUID]*domain.User),
	}
}

func (r *authMemRepo) Create(_ context.Context, user *domain.User) error {
	if _, ok := r.byEmail[user.Email]; ok {
		return domain.ErrEmailTaken
	}
	cp := *user
	r.byEmail[cp.Email] = &cp
	r.byID[cp.ID] = &cp
	return nil
}

func (r *authMemRepo) GetByID(_ context.Context, id uuid.UUID) (*domain.User, error) {
	u, ok := r.byID[id]
	if !ok {
		return nil, domain.ErrNotFound
	}
	cp := *u
	return &cp, nil
}

func (r *authMemRepo) GetByEmail(_ context.Context, email string) (*domain.User, error) {
	u, ok := r.byEmail[email]
	if !ok {
		return nil, domain.ErrNotFound
	}
	cp := *u
	return &cp, nil
}

func (r *authMemRepo) ExistsAdmin(_ context.Context) (bool, error)   { return false, nil }
func (r *authMemRepo) List(_ context.Context) ([]domain.User, error) { return nil, nil }
func (r *authMemRepo) ListWithApplications(_ context.Context, _ domain.UserFilter) ([]domain.UserWithApplications, int, error) {
	return nil, 0, nil
}
func (r *authMemRepo) GetByIDWithApplications(_ context.Context, _ uuid.UUID) (*domain.UserWithApplications, error) {
	return nil, domain.ErrNotFound
}
func (r *authMemRepo) UpdateActive(_ context.Context, _ uuid.UUID, _ bool) error {
	return nil
}
func (r *authMemRepo) Delete(_ context.Context, _ uuid.UUID) error { return nil }

type mockHasher struct{}

func (mockHasher) Hash(password string) (string, error) { return "hash:" + password, nil }
func (mockHasher) Compare(hash, password string) error {
	if hash != "hash:"+password {
		return errors.New("mismatch")
	}
	return nil
}

type mockTokenSvc struct{}

func (mockTokenSvc) Generate(user *domain.User) (string, error) {
	return "token:" + user.ID.String(), nil
}
func (mockTokenSvc) Verify(token string) (*domain.TokenClaims, error) {
	return nil, domain.ErrUnauthorized
}

func TestAuthUsecase_Register(t *testing.T) {
	tests := []struct {
		name     string
		seed     bool
		inName   string
		inEmail  string
		inPass   string
		wantErr  error
		wantRole domain.Role
	}{
		{
			name:     "registers new user with role user",
			inName:   "Alice",
			inEmail:  "Alice@Example.com",
			inPass:   "password123",
			wantRole: domain.RoleUser,
		},
		{
			name:    "rejects duplicate email",
			seed:    true,
			inName:  "Alice 2",
			inEmail: "alice@example.com",
			inPass:  "password123",
			wantErr: domain.ErrEmailTaken,
		},
		{
			name:    "rejects short password",
			inName:  "Alice",
			inEmail: "short@example.com",
			inPass:  "123",
			wantErr: domain.ErrValidation,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			repo := newAuthMemRepo()
			uc := NewAuthUsecase(repo, mockHasher{}, mockTokenSvc{}, 15*time.Minute)

			if tc.seed {
				_, err := uc.Register(context.Background(), "Alice", "alice@example.com", "password123")
				require.NoError(t, err)
			}

			user, err := uc.Register(context.Background(), tc.inName, tc.inEmail, tc.inPass)
			if tc.wantErr != nil {
				require.ErrorIs(t, err, tc.wantErr)
				return
			}
			require.NoError(t, err)
			assert.Equal(t, tc.wantRole, user.Role)
			assert.Equal(t, "alice@example.com", user.Email)
			assert.True(t, user.IsActive)
		})
	}
}

func TestAuthUsecase_Login(t *testing.T) {
	repo := newAuthMemRepo()
	uc := NewAuthUsecase(repo, mockHasher{}, mockTokenSvc{}, 15*time.Minute)

	activeUser, err := uc.Register(context.Background(), "Bob", "bob@example.com", "password123")
	require.NoError(t, err)

	inactiveUser := &domain.User{
		ID:           uuid.New(),
		Name:         "Inactive",
		Email:        "inactive@example.com",
		PasswordHash: "hash:password123",
		Role:         domain.RoleUser,
		IsActive:     false,
		CreatedAt:    time.Now().UTC(),
	}
	require.NoError(t, repo.Create(context.Background(), inactiveUser))

	tests := []struct {
		name    string
		email   string
		pass    string
		wantErr error
	}{
		{
			name:  "valid credentials",
			email: "bob@example.com",
			pass:  "password123",
		},
		{
			name:    "unknown email returns invalid credentials",
			email:   "nobody@example.com",
			pass:    "password123",
			wantErr: domain.ErrInvalidCredentials,
		},
		{
			name:    "wrong password returns invalid credentials",
			email:   "bob@example.com",
			pass:    "wrongpass",
			wantErr: domain.ErrInvalidCredentials,
		},
		{
			name:    "inactive user returns ErrUserInactive",
			email:   "inactive@example.com",
			pass:    "password123",
			wantErr: domain.ErrUserInactive,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			res, err := uc.Login(context.Background(), tc.email, tc.pass)
			if tc.wantErr != nil {
				require.ErrorIs(t, err, tc.wantErr)
				return
			}
			require.NoError(t, err)
			assert.Equal(t, "token:"+activeUser.ID.String(), res.AccessToken)
			assert.Equal(t, int64(900), res.ExpiresIn)
		})
	}
}

func TestAuthUsecase_Me(t *testing.T) {
	repo := newAuthMemRepo()
	uc := NewAuthUsecase(repo, mockHasher{}, mockTokenSvc{}, 15*time.Minute)

	user, err := uc.Register(context.Background(), "Carol", "carol@example.com", "password123")
	require.NoError(t, err)

	got, err := uc.Me(context.Background(), user.ID)
	require.NoError(t, err)
	assert.Equal(t, user.Email, got.Email)

	_, err = uc.Me(context.Background(), uuid.New())
	require.ErrorIs(t, err, domain.ErrNotFound)
}
