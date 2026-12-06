package usecase

import (
	"context"
	"fmt"
	"io"
	"log/slog"
	"strings"
	"time"

	"github.com/google/uuid"

	"github.com/yehezkiel1086/jobboard/backend/internal/domain"
)

// CVUpload holds an optional uploaded CV stream.
type CVUpload struct {
	FileName    string
	ContentType string
	Reader      io.Reader
}

// ApplicationUsecase handles user job applications.
type ApplicationUsecase struct {
	apps       domain.ApplicationRepository
	jobs       domain.JobRepository
	storage    domain.FileStorage
	events     domain.EventPublisher
	maxUploadB int64
	logger     *slog.Logger
}

// NewApplicationUsecase creates an ApplicationUsecase.
func NewApplicationUsecase(
	apps domain.ApplicationRepository,
	jobs domain.JobRepository,
	storage domain.FileStorage,
	events domain.EventPublisher,
	maxUploadMB int64,
	logger *slog.Logger,
) *ApplicationUsecase {
	return &ApplicationUsecase{
		apps:       apps,
		jobs:       jobs,
		storage:    storage,
		events:     events,
		maxUploadB: maxUploadMB * 1024 * 1024,
		logger:     logger,
	}
}

// Apply submits a job application for a published job.
func (u *ApplicationUsecase) Apply(ctx context.Context, userID, jobID uuid.UUID, coverLetter string, cv *CVUpload) (*domain.Application, error) {
	job, err := u.jobs.GetByID(ctx, jobID)
	if err != nil {
		return nil, err
	}
	if !job.IsPublished {
		return nil, domain.ErrNotFound
	}

	var storedName string
	if cv != nil {
		if u.storage == nil {
			return nil, fmt.Errorf("%w: file storage not configured", domain.ErrInternal)
		}
		name, _, err := u.storage.Save(ctx, cv.FileName, cv.ContentType, cv.Reader, u.maxUploadB)
		if err != nil {
			return nil, err
		}
		storedName = name
	}

	now := time.Now().UTC()
	app := &domain.Application{
		ID:           uuid.New(),
		UserID:       userID,
		JobID:        jobID,
		CoverLetter:  strings.TrimSpace(coverLetter),
		CVStoredName: storedName,
		Status:       domain.StatusPending,
		CreatedAt:    now,
		UpdatedAt:    now,
	}

	if err := u.apps.Create(ctx, app); err != nil {
		if storedName != "" && u.storage != nil {
			_ = u.storage.Delete(ctx, storedName)
		}
		return nil, err
	}

	if u.events != nil {
		payload := map[string]any{
			"application_id": app.ID.String(),
			"user_id":        app.UserID.String(),
			"job_id":         app.JobID.String(),
			"created_at":     app.CreatedAt,
		}
		if pubErr := u.events.Publish(ctx, "application.created", payload); pubErr != nil && u.logger != nil {
			u.logger.Warn("failed to publish application.created event", slog.Any("error", pubErr))
		}
	}

	return app, nil
}

// ListMine returns all applications submitted by userID along with job summaries.
func (u *ApplicationUsecase) ListMine(ctx context.Context, userID uuid.UUID) ([]domain.ApplicationWithJob, error) {
	return u.apps.ListByUser(ctx, userID)
}

// Withdraw removes a pending application owned by userID.
func (u *ApplicationUsecase) Withdraw(ctx context.Context, userID, appID uuid.UUID) error {
	app, err := u.apps.GetByID(ctx, appID)
	if err != nil {
		return err
	}
	if app.UserID != userID {
		return domain.ErrForbidden
	}
	if app.Status != domain.StatusPending {
		return fmt.Errorf("%w: only pending applications can be withdrawn", domain.ErrConflict)
	}

	if err := u.apps.Delete(ctx, appID); err != nil {
		return err
	}

	if app.CVStoredName != "" && u.storage != nil {
		_ = u.storage.Delete(ctx, app.CVStoredName)
	}
	return nil
}
