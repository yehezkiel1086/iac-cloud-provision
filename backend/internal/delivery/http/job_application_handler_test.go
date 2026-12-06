package http

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"log/slog"
	"mime/multipart"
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

type stubJobRepo struct {
	jobs map[uuid.UUID]domain.Job
}

func (r *stubJobRepo) Create(_ context.Context, j *domain.Job) error { r.jobs[j.ID] = *j; return nil }
func (r *stubJobRepo) GetByID(_ context.Context, id uuid.UUID) (*domain.Job, error) {
	j, ok := r.jobs[id]
	if !ok {
		return nil, domain.ErrNotFound
	}
	return &j, nil
}
func (r *stubJobRepo) List(_ context.Context, filter domain.JobFilter) ([]domain.Job, int, error) {
	var out []domain.Job
	for _, j := range r.jobs {
		if filter.PublishedOnly && !j.IsPublished {
			continue
		}
		out = append(out, j)
	}
	return out, len(out), nil
}
func (r *stubJobRepo) Update(_ context.Context, _ *domain.Job) error { return nil }
func (r *stubJobRepo) Delete(_ context.Context, _ uuid.UUID) error   { return nil }
func (r *stubJobRepo) AddAttachment(_ context.Context, _ *domain.Attachment) error {
	return nil
}
func (r *stubJobRepo) ListAttachments(_ context.Context, _ uuid.UUID) ([]domain.Attachment, error) {
	return nil, nil
}
func (r *stubJobRepo) GetAttachmentByID(_ context.Context, _ uuid.UUID) (*domain.Attachment, error) {
	return nil, domain.ErrNotFound
}
func (r *stubJobRepo) DeleteAttachment(_ context.Context, _ uuid.UUID) error {
	return nil
}

type stubAppRepo struct {
	apps map[uuid.UUID]domain.Application
}

func (r *stubAppRepo) Create(_ context.Context, app *domain.Application) error {
	for _, existing := range r.apps {
		if existing.UserID == app.UserID && existing.JobID == app.JobID {
			return domain.ErrConflict
		}
	}
	r.apps[app.ID] = *app
	return nil
}
func (r *stubAppRepo) GetByID(_ context.Context, id uuid.UUID) (*domain.Application, error) {
	a, ok := r.apps[id]
	if !ok {
		return nil, domain.ErrNotFound
	}
	return &a, nil
}
func (r *stubAppRepo) ListByUser(_ context.Context, userID uuid.UUID) ([]domain.ApplicationWithJob, error) {
	var out []domain.ApplicationWithJob
	for _, a := range r.apps {
		if a.UserID == userID {
			out = append(out, domain.ApplicationWithJob{Application: a, JobTitle: "Backend Engineer"})
		}
	}
	return out, nil
}
func (r *stubAppRepo) ListByJob(_ context.Context, _ uuid.UUID) ([]domain.Application, error) {
	return nil, nil
}
func (r *stubAppRepo) UpdateStatus(_ context.Context, _ uuid.UUID, _ domain.ApplicationStatus) error {
	return nil
}
func (r *stubAppRepo) Delete(_ context.Context, id uuid.UUID) error {
	delete(r.apps, id)
	return nil
}

func TestJobsAndApplicationsHandlers(t *testing.T) {
	gin.SetMode(gin.TestMode)
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	tokens := infrastructure.NewJWTService("test-secret", 15*time.Minute)

	jobID := uuid.New()
	jobRepo := &stubJobRepo{
		jobs: map[uuid.UUID]domain.Job{
			jobID: {
				ID:             jobID,
				Title:          "Backend Engineer",
				Company:        "Acme",
				Location:       "Remote",
				EmploymentType: "full-time",
				IsPublished:    true,
			},
		},
	}
	appRepo := &stubAppRepo{apps: make(map[uuid.UUID]domain.Application)}
	storage, err := infrastructure.NewLocalFileStorage(t.TempDir())
	require.NoError(t, err)

	jobUC := usecase.NewJobUsecase(jobRepo, nil, logger)
	appUC := usecase.NewApplicationUsecase(appRepo, jobRepo, storage, infrastructure.NewLoggingEventPublisher(logger), 1, logger)

	r := NewRouter(
		logger,
		tokens,
		NewHealthHandler(usecase.NewHealthUsecase()),
		NewAuthHandler(usecase.NewAuthUsecase(newStubUserRepo(), infrastructure.NewBcryptHasher(), tokens, 15*time.Minute)),
		NewJobHandler(jobUC),
		NewApplicationHandler(appUC),
		nil,
	)

	// 1. Public list jobs
	req := httptest.NewRequest(http.MethodGet, "/api/v1/jobs", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	require.Equal(t, http.StatusOK, w.Code)

	// 2. Anonymous apply -> 401
	req = httptest.NewRequest(http.MethodPost, "/api/v1/jobs/"+jobID.String()+"/apply", nil)
	w = httptest.NewRecorder()
	r.ServeHTTP(w, req)
	require.Equal(t, http.StatusUnauthorized, w.Code)

	userToken, err := tokens.Generate(&domain.User{ID: uuid.New(), Email: "u@x.io", Role: domain.RoleUser})
	require.NoError(t, err)

	// 3. Invalid CV extension -> 415
	var badBuf bytes.Buffer
	mw := multipart.NewWriter(&badBuf)
	_ = mw.WriteField("cover_letter", "hi")
	fw, _ := mw.CreateFormFile("cv", "evil.exe")
	_, _ = fw.Write([]byte("MZ"))
	_ = mw.Close()

	req = httptest.NewRequest(http.MethodPost, "/api/v1/jobs/"+jobID.String()+"/apply", &badBuf)
	req.Header.Set("Authorization", "Bearer "+userToken)
	req.Header.Set("Content-Type", mw.FormDataContentType())
	w = httptest.NewRecorder()
	r.ServeHTTP(w, req)
	require.Equal(t, http.StatusUnsupportedMediaType, w.Code)

	// 4. Valid multipart apply with PDF -> 201
	var okBuf bytes.Buffer
	mw = multipart.NewWriter(&okBuf)
	_ = mw.WriteField("cover_letter", "Please hire me")
	fw, _ = mw.CreateFormFile("cv", "resume.pdf")
	_, _ = fw.Write([]byte("%PDF-1.4\n"))
	_ = mw.Close()

	req = httptest.NewRequest(http.MethodPost, "/api/v1/jobs/"+jobID.String()+"/apply", &okBuf)
	req.Header.Set("Authorization", "Bearer "+userToken)
	req.Header.Set("Content-Type", mw.FormDataContentType())
	w = httptest.NewRecorder()
	r.ServeHTTP(w, req)
	require.Equal(t, http.StatusCreated, w.Code)

	var appResp ApplicationResponse
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &appResp))
	assert.NotEmpty(t, appResp.CVStoredName)

	// 5. List mine -> 200
	req = httptest.NewRequest(http.MethodGet, "/api/v1/me/applications", nil)
	req.Header.Set("Authorization", "Bearer "+userToken)
	w = httptest.NewRecorder()
	r.ServeHTTP(w, req)
	require.Equal(t, http.StatusOK, w.Code)

	// 6. Withdraw pending -> 204
	req = httptest.NewRequest(http.MethodDelete, "/api/v1/me/applications/"+appResp.ID, nil)
	req.Header.Set("Authorization", "Bearer "+userToken)
	w = httptest.NewRecorder()
	r.ServeHTTP(w, req)
	require.Equal(t, http.StatusNoContent, w.Code)
}
