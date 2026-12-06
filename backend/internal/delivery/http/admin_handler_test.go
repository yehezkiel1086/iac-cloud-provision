package http

import (
	"bytes"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/stretchr/testify/require"

	"github.com/yehezkiel1086/jobboard/backend/internal/domain"
	"github.com/yehezkiel1086/jobboard/backend/internal/infrastructure"
	"github.com/yehezkiel1086/jobboard/backend/internal/usecase"
)

func TestAdminRoutes_RoleGuards(t *testing.T) {
	gin.SetMode(gin.TestMode)
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	tokens := infrastructure.NewJWTService("test-secret", 15*time.Minute)

	jobRepo := &stubJobRepo{jobs: make(map[uuid.UUID]domain.Job)}
	appRepo := &stubAppRepo{apps: make(map[uuid.UUID]domain.Application)}
	userRepo := newStubUserRepo()
	storage, err := infrastructure.NewLocalFileStorage(t.TempDir())
	require.NoError(t, err)
	events := infrastructure.NewLoggingEventPublisher(logger)

	adminHandler := NewAdminHandler(
		usecase.NewAdminJobUsecase(jobRepo, nil, storage, events, 5, logger),
		usecase.NewAdminUserUsecase(userRepo, events, logger),
		usecase.NewAdminApplicationUsecase(appRepo, storage, events, logger),
		tokens,
	)

	r := NewRouter(
		logger,
		tokens,
		NewHealthHandler(usecase.NewHealthUsecase()),
		NewAuthHandler(usecase.NewAuthUsecase(userRepo, infrastructure.NewBcryptHasher(), tokens, 15*time.Minute)),
		NewJobHandler(usecase.NewJobUsecase(jobRepo, nil, logger)),
		NewApplicationHandler(usecase.NewApplicationUsecase(appRepo, jobRepo, storage, events, 5, logger)),
		adminHandler,
	)

	userToken, err := tokens.Generate(&domain.User{ID: uuid.New(), Email: "u@x.io", Role: domain.RoleUser})
	require.NoError(t, err)
	adminToken, err := tokens.Generate(&domain.User{ID: uuid.New(), Email: "a@x.io", Role: domain.RoleAdmin})
	require.NoError(t, err)

	// Anonymous -> 401
	req := httptest.NewRequest(http.MethodGet, "/api/v1/admin/users", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	require.Equal(t, http.StatusUnauthorized, w.Code)

	// Non-admin -> 403
	req = httptest.NewRequest(http.MethodGet, "/api/v1/admin/users", nil)
	req.Header.Set("Authorization", "Bearer "+userToken)
	w = httptest.NewRecorder()
	r.ServeHTTP(w, req)
	require.Equal(t, http.StatusForbidden, w.Code)

	// Admin create job -> 201
	body := `{"title":"SRE","company":"Acme","location":"Remote","description":"Run k8s","employment_type":"full-time","is_published":true}`
	req = httptest.NewRequest(http.MethodPost, "/api/v1/admin/jobs", bytes.NewBufferString(body))
	req.Header.Set("Authorization", "Bearer "+adminToken)
	req.Header.Set("Content-Type", "application/json")
	w = httptest.NewRecorder()
	r.ServeHTTP(w, req)
	require.Equal(t, http.StatusCreated, w.Code)
}
