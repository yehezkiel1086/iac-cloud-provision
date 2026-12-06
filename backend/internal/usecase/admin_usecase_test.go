package usecase

import (
	"bytes"
	"context"
	"io"
	"log/slog"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/yehezkiel1086/jobboard/backend/internal/domain"
)

type adminUserRepo struct {
	*authMemRepo
}

func (r *adminUserRepo) UpdateActive(_ context.Context, id uuid.UUID, active bool) error {
	u, ok := r.byID[id]
	if !ok {
		return domain.ErrNotFound
	}
	u.IsActive = active
	return nil
}

func (r *adminUserRepo) Delete(_ context.Context, id uuid.UUID) error {
	u, ok := r.byID[id]
	if !ok {
		return domain.ErrNotFound
	}
	delete(r.byID, id)
	delete(r.byEmail, u.Email)
	return nil
}

func TestAdminJobUsecase_CRUDAndCacheInvalidation(t *testing.T) {
	repo := newMemJobRepo()
	cache := newMemCache()
	cache.store["jobs:list:q=:loc=:type=:p=1:ps=20"] = []byte(`{"items":[]}`)
	storage := &stubStorage{}
	events := &stubEvents{}
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))

	uc := NewAdminJobUsecase(repo, cache, storage, events, 5, logger)
	adminID := uuid.New()

	job, err := uc.Create(context.Background(), adminID, JobInput{
		Title:          "Platform Engineer",
		Company:        "CloudCorp",
		Location:       "Remote",
		Description:    "Build infra",
		EmploymentType: "full-time",
		IsPublished:    false,
	})
	require.NoError(t, err)
	assert.Empty(t, cache.store)
	assert.Contains(t, events.keys, "job.created")

	// Attachment upload + download permission check
	att, err := uc.AddAttachment(context.Background(), job.ID, AttachmentUpload{
		FileName:    "jd.pdf",
		ContentType: "application/pdf",
		Reader:      bytes.NewBufferString("%PDF-1.4"),
	})
	require.NoError(t, err)

	// Unpublished job attachment is forbidden for non-admin
	_, _, err = uc.GetAttachmentForDownload(context.Background(), att.ID, false)
	require.ErrorIs(t, err, domain.ErrForbidden)

	// Publish makes attachment accessible publicly
	_, err = uc.Publish(context.Background(), job.ID, true)
	require.NoError(t, err)

	_, rc, err := uc.GetAttachmentForDownload(context.Background(), att.ID, false)
	require.NoError(t, err)
	require.NoError(t, rc.Close())
}

func TestAdminUserUsecase_SelfGuards(t *testing.T) {
	repo := &adminUserRepo{authMemRepo: newAuthMemRepo()}
	adminID := uuid.New()
	otherID := uuid.New()
	require.NoError(t, repo.Create(context.Background(), &domain.User{ID: adminID, Email: "admin@x.io", Role: domain.RoleAdmin, IsActive: true}))
	require.NoError(t, repo.Create(context.Background(), &domain.User{ID: otherID, Email: "user@x.io", Role: domain.RoleUser, IsActive: true}))

	events := &stubEvents{}
	uc := NewAdminUserUsecase(repo, events, nil)

	// Cannot deactivate self
	err := uc.UpdateStatus(context.Background(), adminID, adminID, false)
	require.ErrorIs(t, err, domain.ErrForbidden)

	// Cannot delete self
	err = uc.Delete(context.Background(), adminID, adminID)
	require.ErrorIs(t, err, domain.ErrForbidden)

	// Can deactivate other user and emits event
	err = uc.UpdateStatus(context.Background(), adminID, otherID, false)
	require.NoError(t, err)
	assert.Contains(t, events.keys, "user.status_changed")

	// Can delete other user
	err = uc.Delete(context.Background(), adminID, otherID)
	require.NoError(t, err)
}

func TestAdminApplicationUsecase_StatusTransitions(t *testing.T) {
	repo := newMemAppRepo()
	appID := uuid.New()
	repo.apps[appID] = domain.Application{
		ID:     appID,
		UserID: uuid.New(),
		JobID:  uuid.New(),
		Status: domain.StatusPending,
	}
	events := &stubEvents{}
	uc := NewAdminApplicationUsecase(repo, &stubStorage{}, events, nil)

	// pending -> reviewed
	app, err := uc.UpdateStatus(context.Background(), appID, domain.StatusReviewed)
	require.NoError(t, err)
	assert.Equal(t, domain.StatusReviewed, app.Status)
	assert.Contains(t, events.keys, "application.status_changed")

	// reviewed -> accepted
	app, err = uc.UpdateStatus(context.Background(), appID, domain.StatusAccepted)
	require.NoError(t, err)
	assert.Equal(t, domain.StatusAccepted, app.Status)

	// accepted -> rejected (terminal, disallowed)
	_, err = uc.UpdateStatus(context.Background(), appID, domain.StatusRejected)
	require.ErrorIs(t, err, domain.ErrValidation)
}
