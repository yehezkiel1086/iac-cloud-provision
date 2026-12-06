package usecase

import (
	"context"
	"fmt"
	"io"
	"log/slog"

	"github.com/google/uuid"

	"github.com/yehezkiel1086/jobboard/backend/internal/domain"
)

// Allowed application status transitions:
//   - pending  -> reviewed | accepted | rejected
//   - reviewed -> accepted | rejected
//   - accepted -> (terminal; no further transitions)
//   - rejected -> (terminal; no further transitions)
var allowedStatusTransitions = map[domain.ApplicationStatus]map[domain.ApplicationStatus]bool{
	domain.StatusPending: {
		domain.StatusReviewed: true,
		domain.StatusAccepted: true,
		domain.StatusRejected: true,
	},
	domain.StatusReviewed: {
		domain.StatusAccepted: true,
		domain.StatusRejected: true,
	},
}

// AdminApplicationUsecase handles admin application review and CV downloads.
type AdminApplicationUsecase struct {
	apps    domain.ApplicationRepository
	storage domain.FileStorage
	events  domain.EventPublisher
	logger  *slog.Logger
}

// NewAdminApplicationUsecase creates an AdminApplicationUsecase.
func NewAdminApplicationUsecase(
	apps domain.ApplicationRepository,
	storage domain.FileStorage,
	events domain.EventPublisher,
	logger *slog.Logger,
) *AdminApplicationUsecase {
	return &AdminApplicationUsecase{
		apps:    apps,
		storage: storage,
		events:  events,
		logger:  logger,
	}
}

// UpdateStatus validates and applies an application status transition and emits application.status_changed.
func (u *AdminApplicationUsecase) UpdateStatus(ctx context.Context, appID uuid.UUID, next domain.ApplicationStatus) (*domain.Application, error) {
	app, err := u.apps.GetByID(ctx, appID)
	if err != nil {
		return nil, err
	}

	if app.Status == next {
		return app, nil
	}

	allowedNext, ok := allowedStatusTransitions[app.Status]
	if !ok || !allowedNext[next] {
		return nil, fmt.Errorf("%w: invalid status transition from %s to %s", domain.ErrValidation, app.Status, next)
	}

	if err := u.apps.UpdateStatus(ctx, appID, next); err != nil {
		return nil, err
	}

	prev := app.Status
	app.Status = next

	if u.events != nil {
		if err := u.events.Publish(ctx, "application.status_changed", map[string]any{
			"application_id": app.ID.String(),
			"job_id":         app.JobID.String(),
			"user_id":        app.UserID.String(),
			"from_status":    string(prev),
			"to_status":      string(next),
		}); err != nil && u.logger != nil {
			u.logger.Warn("failed to publish application.status_changed event", slog.Any("error", err))
		}
	}

	return app, nil
}

// GetCVForDownload opens the stored CV file for an application.
func (u *AdminApplicationUsecase) GetCVForDownload(ctx context.Context, appID uuid.UUID) (string, io.ReadCloser, error) {
	app, err := u.apps.GetByID(ctx, appID)
	if err != nil {
		return "", nil, err
	}
	if app.CVStoredName == "" {
		return "", nil, domain.ErrNotFound
	}
	if u.storage == nil {
		return "", nil, fmt.Errorf("%w: file storage not configured", domain.ErrInternal)
	}
	rc, err := u.storage.Open(ctx, app.CVStoredName)
	if err != nil {
		return "", nil, err
	}
	return app.CVStoredName, rc, nil
}
