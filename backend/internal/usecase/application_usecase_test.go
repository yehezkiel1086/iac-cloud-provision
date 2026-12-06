package usecase

import (
	"bytes"
	"context"
	"errors"
	"io"
	"log/slog"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/yehezkiel1086/jobboard/backend/internal/domain"
)

type memAppRepo struct {
	apps map[uuid.UUID]domain.Application
}

func newMemAppRepo() *memAppRepo {
	return &memAppRepo{apps: make(map[uuid.UUID]domain.Application)}
}

func (r *memAppRepo) Create(_ context.Context, app *domain.Application) error {
	for _, existing := range r.apps {
		if existing.UserID == app.UserID && existing.JobID == app.JobID {
			return domain.ErrConflict
		}
	}
	r.apps[app.ID] = *app
	return nil
}

func (r *memAppRepo) GetByID(_ context.Context, id uuid.UUID) (*domain.Application, error) {
	a, ok := r.apps[id]
	if !ok {
		return nil, domain.ErrNotFound
	}
	return &a, nil
}

func (r *memAppRepo) ListByUser(_ context.Context, userID uuid.UUID) ([]domain.ApplicationWithJob, error) {
	var out []domain.ApplicationWithJob
	for _, a := range r.apps {
		if a.UserID == userID {
			out = append(out, domain.ApplicationWithJob{Application: a, JobTitle: "Go Dev"})
		}
	}
	return out, nil
}

func (r *memAppRepo) ListByJob(_ context.Context, _ uuid.UUID) ([]domain.Application, error) {
	return nil, nil
}

func (r *memAppRepo) UpdateStatus(_ context.Context, id uuid.UUID, status domain.ApplicationStatus) error {
	a, ok := r.apps[id]
	if !ok {
		return domain.ErrNotFound
	}
	a.Status = status
	r.apps[id] = a
	return nil
}

func (r *memAppRepo) Delete(_ context.Context, id uuid.UUID) error {
	if _, ok := r.apps[id]; !ok {
		return domain.ErrNotFound
	}
	delete(r.apps, id)
	return nil
}

type stubStorage struct {
	saved   []string
	deleted []string
}

func (s *stubStorage) Save(_ context.Context, _ string, _ string, _ io.Reader, _ int64) (string, int64, error) {
	name := uuid.NewString() + ".pdf"
	s.saved = append(s.saved, name)
	return name, 10, nil
}

func (s *stubStorage) Open(_ context.Context, _ string) (io.ReadCloser, error) {
	return io.NopCloser(bytes.NewReader(nil)), nil
}

func (s *stubStorage) Delete(_ context.Context, storedName string) error {
	s.deleted = append(s.deleted, storedName)
	return nil
}

type stubEvents struct {
	keys []string
	err  error
}

func (e *stubEvents) Publish(_ context.Context, routingKey string, _ any) error {
	e.keys = append(e.keys, routingKey)
	return e.err
}

func (e *stubEvents) Ping(_ context.Context) error { return nil }

func TestApplicationUsecase_ApplyAndWithdraw(t *testing.T) {
	jobRepo := newMemJobRepo()
	pubJobID := uuid.New()
	draftJobID := uuid.New()
	jobRepo.jobs[pubJobID] = domain.Job{ID: pubJobID, Title: "Go Dev", IsPublished: true}
	jobRepo.jobs[draftJobID] = domain.Job{ID: draftJobID, Title: "Draft", IsPublished: false}

	appRepo := newMemAppRepo()
	storage := &stubStorage{}
	events := &stubEvents{err: errors.New("broker down")}
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))

	uc := NewApplicationUsecase(appRepo, jobRepo, storage, events, 5, logger)
	userID := uuid.New()

	// Cannot apply to unpublished job
	_, err := uc.Apply(context.Background(), userID, draftJobID, "hi", nil)
	require.ErrorIs(t, err, domain.ErrNotFound)

	// Apply succeeds even if event publishing fails
	app, err := uc.Apply(context.Background(), userID, pubJobID, "Excited", &CVUpload{
		FileName: "cv.pdf",
		Reader:   bytes.NewBufferString("%PDF-1.4"),
	})
	require.NoError(t, err)
	assert.Equal(t, domain.StatusPending, app.Status)
	assert.Contains(t, events.keys, "application.created")

	// Duplicate application returns ErrConflict and deletes orphaned CV
	_, err = uc.Apply(context.Background(), userID, pubJobID, "Again", &CVUpload{
		FileName: "cv2.pdf",
		Reader:   bytes.NewBufferString("%PDF-1.4"),
	})
	require.ErrorIs(t, err, domain.ErrConflict)
	assert.Len(t, storage.deleted, 1)

	// ListMine returns 1
	mine, err := uc.ListMine(context.Background(), userID)
	require.NoError(t, err)
	require.Len(t, mine, 1)

	// Other user cannot withdraw
	err = uc.Withdraw(context.Background(), uuid.New(), app.ID)
	require.ErrorIs(t, err, domain.ErrForbidden)

	// Owner can withdraw pending application
	err = uc.Withdraw(context.Background(), userID, app.ID)
	require.NoError(t, err)
}

func TestApplicationUsecase_WithdrawNonPending(t *testing.T) {
	jobRepo := newMemJobRepo()
	appRepo := newMemAppRepo()
	userID := uuid.New()
	appID := uuid.New()
	appRepo.apps[appID] = domain.Application{
		ID:     appID,
		UserID: userID,
		JobID:  uuid.New(),
		Status: domain.StatusReviewed,
	}

	uc := NewApplicationUsecase(appRepo, jobRepo, nil, nil, 5, nil)
	err := uc.Withdraw(context.Background(), userID, appID)
	require.ErrorIs(t, err, domain.ErrConflict)
}
