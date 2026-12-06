package http

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/yehezkiel1086/jobboard/backend/internal/domain"
	"github.com/yehezkiel1086/jobboard/backend/internal/infrastructure"
	"github.com/yehezkiel1086/jobboard/backend/internal/usecase"
)

type stubUserRepo struct {
	byEmail map[string]*domain.User
	byID    map[uuid.UUID]*domain.User
}

func newStubUserRepo() *stubUserRepo {
	return &stubUserRepo{
		byEmail: make(map[string]*domain.User),
		byID:    make(map[uuid.UUID]*domain.User),
	}
}

func (r *stubUserRepo) Create(_ context.Context, user *domain.User) error {
	if _, ok := r.byEmail[user.Email]; ok {
		return domain.ErrEmailTaken
	}
	cp := *user
	r.byEmail[cp.Email] = &cp
	r.byID[cp.ID] = &cp
	return nil
}

func (r *stubUserRepo) GetByID(_ context.Context, id uuid.UUID) (*domain.User, error) {
	u, ok := r.byID[id]
	if !ok {
		return nil, domain.ErrNotFound
	}
	cp := *u
	return &cp, nil
}

func (r *stubUserRepo) GetByEmail(_ context.Context, email string) (*domain.User, error) {
	u, ok := r.byEmail[email]
	if !ok {
		return nil, domain.ErrNotFound
	}
	cp := *u
	return &cp, nil
}

func (r *stubUserRepo) ExistsAdmin(_ context.Context) (bool, error)   { return false, nil }
func (r *stubUserRepo) List(_ context.Context) ([]domain.User, error) { return nil, nil }
func (r *stubUserRepo) ListWithApplications(_ context.Context, _ domain.UserFilter) ([]domain.UserWithApplications, int, error) {
	return nil, 0, nil
}
func (r *stubUserRepo) GetByIDWithApplications(_ context.Context, _ uuid.UUID) (*domain.UserWithApplications, error) {
	return nil, domain.ErrNotFound
}
func (r *stubUserRepo) UpdateActive(_ context.Context, _ uuid.UUID, _ bool) error {
	return nil
}
func (r *stubUserRepo) Delete(_ context.Context, _ uuid.UUID) error { return nil }

func setupTestRouter() (*gin.Engine, *stubUserRepo, *infrastructure.JWTService) {
	gin.SetMode(gin.TestMode)
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	repo := newStubUserRepo()
	hasher := infrastructure.NewBcryptHasher()
	tokens := infrastructure.NewJWTService("test-secret", 15*time.Minute)

	healthHandler := NewHealthHandler(usecase.NewHealthUsecase())
	authHandler := NewAuthHandler(usecase.NewAuthUsecase(repo, hasher, tokens, 15*time.Minute))

	r := NewRouter(logger, tokens, healthHandler, authHandler, nil, nil, nil)
	r.GET("/api/v1/admin-test", AuthRequired(tokens), RequireRole(domain.RoleAdmin), func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"ok": true})
	})

	return r, repo, tokens
}

func TestAuthFlow_AndRoleMiddleware(t *testing.T) {
	r, repo, tokens := setupTestRouter()

	// 1. Register user -> 201
	regBody := `{"name":"Alice","email":"alice@example.com","password":"password123"}`
	req := httptest.NewRequest(http.MethodPost, "/api/v1/auth/register", bytes.NewBufferString(regBody))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	require.Equal(t, http.StatusCreated, w.Code)

	// 2. Duplicate register -> 409
	req = httptest.NewRequest(http.MethodPost, "/api/v1/auth/register", bytes.NewBufferString(regBody))
	req.Header.Set("Content-Type", "application/json")
	w = httptest.NewRecorder()
	r.ServeHTTP(w, req)
	require.Equal(t, http.StatusConflict, w.Code)

	// 3. Wrong password -> 401
	badLogin := `{"email":"alice@example.com","password":"wrongpassword"}`
	req = httptest.NewRequest(http.MethodPost, "/api/v1/auth/login", bytes.NewBufferString(badLogin))
	req.Header.Set("Content-Type", "application/json")
	w = httptest.NewRecorder()
	r.ServeHTTP(w, req)
	require.Equal(t, http.StatusUnauthorized, w.Code)

	// 4. Valid login -> 200
	goodLogin := `{"email":"alice@example.com","password":"password123"}`
	req = httptest.NewRequest(http.MethodPost, "/api/v1/auth/login", bytes.NewBufferString(goodLogin))
	req.Header.Set("Content-Type", "application/json")
	w = httptest.NewRecorder()
	r.ServeHTTP(w, req)
	require.Equal(t, http.StatusOK, w.Code)

	var authResp AuthResponse
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &authResp))
	assert.NotEmpty(t, authResp.AccessToken)
	assert.Equal(t, domain.RoleUser, authResp.User.Role)

	// 5. GET /api/v1/auth/me without token -> 401
	req = httptest.NewRequest(http.MethodGet, "/api/v1/auth/me", nil)
	w = httptest.NewRecorder()
	r.ServeHTTP(w, req)
	require.Equal(t, http.StatusUnauthorized, w.Code)

	// 6. GET /api/v1/auth/me with token -> 200
	req = httptest.NewRequest(http.MethodGet, "/api/v1/auth/me", nil)
	req.Header.Set("Authorization", "Bearer "+authResp.AccessToken)
	w = httptest.NewRecorder()
	r.ServeHTTP(w, req)
	require.Equal(t, http.StatusOK, w.Code)

	// 7. User token accessing admin route -> 403
	req = httptest.NewRequest(http.MethodGet, "/api/v1/admin-test", nil)
	req.Header.Set("Authorization", "Bearer "+authResp.AccessToken)
	w = httptest.NewRecorder()
	r.ServeHTTP(w, req)
	require.Equal(t, http.StatusForbidden, w.Code)

	// 8. Admin token accessing admin route -> 200
	admin := &domain.User{
		ID:       uuid.New(),
		Email:    "admin@example.com",
		Role:     domain.RoleAdmin,
		IsActive: true,
	}
	repo.byID[admin.ID] = admin
	adminToken, err := tokens.Generate(admin)
	require.NoError(t, err)

	req = httptest.NewRequest(http.MethodGet, "/api/v1/admin-test", nil)
	req.Header.Set("Authorization", "Bearer "+adminToken)
	w = httptest.NewRecorder()
	r.ServeHTTP(w, req)
	require.Equal(t, http.StatusOK, w.Code)
}
