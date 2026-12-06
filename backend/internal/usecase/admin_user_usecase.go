package usecase

import (
	"context"
	"fmt"
	"log/slog"

	"github.com/google/uuid"

	"github.com/yehezkiel1086/jobboard/backend/internal/domain"
)

// UserListResult holds paginated users with their applications.
type UserListResult struct {
	Items    []domain.UserWithApplications
	Total    int
	Page     int
	PageSize int
}

// AdminUserUsecase handles admin user management operations.
type AdminUserUsecase struct {
	users  domain.UserRepository
	events domain.EventPublisher
	logger *slog.Logger
}

// NewAdminUserUsecase creates an AdminUserUsecase.
func NewAdminUserUsecase(users domain.UserRepository, events domain.EventPublisher, logger *slog.Logger) *AdminUserUsecase {
	return &AdminUserUsecase{
		users:  users,
		events: events,
		logger: logger,
	}
}

// List returns paginated users along with their job applications.
func (u *AdminUserUsecase) List(ctx context.Context, filter domain.UserFilter) (*UserListResult, error) {
	if filter.Page < 1 {
		filter.Page = 1
	}
	if filter.PageSize < 1 || filter.PageSize > 100 {
		filter.PageSize = 20
	}

	items, total, err := u.users.ListWithApplications(ctx, filter)
	if err != nil {
		return nil, err
	}

	return &UserListResult{
		Items:    items,
		Total:    total,
		Page:     filter.Page,
		PageSize: filter.PageSize,
	}, nil
}

// Get returns a single user along with their job applications.
func (u *AdminUserUsecase) Get(ctx context.Context, id uuid.UUID) (*domain.UserWithApplications, error) {
	return u.users.GetByIDWithApplications(ctx, id)
}

// UpdateStatus activates or deactivates a user account (preventing self-deactivation).
func (u *AdminUserUsecase) UpdateStatus(ctx context.Context, actorID, targetID uuid.UUID, active bool) error {
	if actorID == targetID && !active {
		return fmt.Errorf("%w: cannot deactivate your own account", domain.ErrForbidden)
	}

	if err := u.users.UpdateActive(ctx, targetID, active); err != nil {
		return err
	}

	if u.events != nil {
		if err := u.events.Publish(ctx, "user.status_changed", map[string]any{
			"user_id":   targetID.String(),
			"is_active": active,
			"actor_id":  actorID.String(),
		}); err != nil && u.logger != nil {
			u.logger.Warn("failed to publish user.status_changed event", slog.Any("error", err))
		}
	}

	return nil
}

// Delete removes a user account (preventing self-deletion).
func (u *AdminUserUsecase) Delete(ctx context.Context, actorID, targetID uuid.UUID) error {
	if actorID == targetID {
		return fmt.Errorf("%w: cannot delete your own account", domain.ErrForbidden)
	}
	return u.users.Delete(ctx, targetID)
}
