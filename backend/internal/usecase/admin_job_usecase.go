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

// JobInput holds fields for creating or updating a job listing.
type JobInput struct {
	Title          string
	Company        string
	Location       string
	Description    string
	EmploymentType string
	SalaryRange    string
	IsPublished    bool
}

// AttachmentUpload holds an uploaded job attachment stream.
type AttachmentUpload struct {
	FileName    string
	ContentType string
	Reader      io.Reader
}

// AdminJobUsecase handles admin job CRUD, attachments, and cache invalidation.
type AdminJobUsecase struct {
	jobs       domain.JobRepository
	cache      domain.Cache
	storage    domain.FileStorage
	events     domain.EventPublisher
	maxUploadB int64
	logger     *slog.Logger
}

// NewAdminJobUsecase creates an AdminJobUsecase.
func NewAdminJobUsecase(
	jobs domain.JobRepository,
	cache domain.Cache,
	storage domain.FileStorage,
	events domain.EventPublisher,
	maxUploadMB int64,
	logger *slog.Logger,
) *AdminJobUsecase {
	return &AdminJobUsecase{
		jobs:       jobs,
		cache:      cache,
		storage:    storage,
		events:     events,
		maxUploadB: maxUploadMB * 1024 * 1024,
		logger:     logger,
	}
}

func (u *AdminJobUsecase) invalidateCache(ctx context.Context) {
	if u.cache == nil {
		return
	}
	if err := u.cache.DeleteByPrefix(ctx, "jobs:"); err != nil && u.logger != nil {
		u.logger.Warn("failed to invalidate jobs cache", slog.Any("error", err))
	}
}

// Create creates a new job listing and invalidates job cache.
func (u *AdminJobUsecase) Create(ctx context.Context, adminID uuid.UUID, in JobInput) (*domain.Job, error) {
	if strings.TrimSpace(in.Title) == "" || strings.TrimSpace(in.Company) == "" ||
		strings.TrimSpace(in.Location) == "" || strings.TrimSpace(in.Description) == "" ||
		strings.TrimSpace(in.EmploymentType) == "" {
		return nil, domain.ErrValidation
	}

	now := time.Now().UTC()
	job := &domain.Job{
		ID:             uuid.New(),
		Title:          strings.TrimSpace(in.Title),
		Company:        strings.TrimSpace(in.Company),
		Location:       strings.TrimSpace(in.Location),
		Description:    strings.TrimSpace(in.Description),
		EmploymentType: strings.TrimSpace(in.EmploymentType),
		SalaryRange:    strings.TrimSpace(in.SalaryRange),
		IsPublished:    in.IsPublished,
		CreatedBy:      adminID,
		CreatedAt:      now,
		UpdatedAt:      now,
	}

	if err := u.jobs.Create(ctx, job); err != nil {
		return nil, err
	}

	u.invalidateCache(ctx)

	if u.events != nil {
		if err := u.events.Publish(ctx, "job.created", map[string]any{
			"job_id":       job.ID.String(),
			"title":        job.Title,
			"is_published": job.IsPublished,
			"created_by":   adminID.String(),
		}); err != nil && u.logger != nil {
			u.logger.Warn("failed to publish job.created event", slog.Any("error", err))
		}
	}

	return job, nil
}

// ListAll returns all jobs (including unpublished) for admin views.
func (u *AdminJobUsecase) ListAll(ctx context.Context, filter domain.JobFilter) (*JobListResult, error) {
	filter.PublishedOnly = false
	if filter.Page < 1 {
		filter.Page = 1
	}
	if filter.PageSize < 1 || filter.PageSize > 100 {
		filter.PageSize = 20
	}
	items, total, err := u.jobs.List(ctx, filter)
	if err != nil {
		return nil, err
	}
	return &JobListResult{
		Items:    items,
		Total:    total,
		Page:     filter.Page,
		PageSize: filter.PageSize,
	}, nil
}

// Update updates an existing job listing and invalidates job cache.
func (u *AdminJobUsecase) Update(ctx context.Context, id uuid.UUID, in JobInput) (*domain.Job, error) {
	job, err := u.jobs.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}

	if strings.TrimSpace(in.Title) == "" || strings.TrimSpace(in.Company) == "" ||
		strings.TrimSpace(in.Location) == "" || strings.TrimSpace(in.Description) == "" ||
		strings.TrimSpace(in.EmploymentType) == "" {
		return nil, domain.ErrValidation
	}

	job.Title = strings.TrimSpace(in.Title)
	job.Company = strings.TrimSpace(in.Company)
	job.Location = strings.TrimSpace(in.Location)
	job.Description = strings.TrimSpace(in.Description)
	job.EmploymentType = strings.TrimSpace(in.EmploymentType)
	job.SalaryRange = strings.TrimSpace(in.SalaryRange)
	job.IsPublished = in.IsPublished
	job.UpdatedAt = time.Now().UTC()

	if err := u.jobs.Update(ctx, job); err != nil {
		return nil, err
	}

	u.invalidateCache(ctx)
	return job, nil
}

// Publish sets a job's published flag and invalidates job cache.
func (u *AdminJobUsecase) Publish(ctx context.Context, id uuid.UUID, published bool) (*domain.Job, error) {
	job, err := u.jobs.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}
	job.IsPublished = published
	job.UpdatedAt = time.Now().UTC()

	if err := u.jobs.Update(ctx, job); err != nil {
		return nil, err
	}

	u.invalidateCache(ctx)
	return job, nil
}

// Delete deletes a job listing and invalidates job cache.
func (u *AdminJobUsecase) Delete(ctx context.Context, id uuid.UUID) error {
	if err := u.jobs.Delete(ctx, id); err != nil {
		return err
	}
	u.invalidateCache(ctx)
	return nil
}

// AddAttachment uploads and attaches a file to a job listing.
func (u *AdminJobUsecase) AddAttachment(ctx context.Context, jobID uuid.UUID, up AttachmentUpload) (*domain.Attachment, error) {
	if _, err := u.jobs.GetByID(ctx, jobID); err != nil {
		return nil, err
	}
	if u.storage == nil {
		return nil, fmt.Errorf("%w: file storage not configured", domain.ErrInternal)
	}

	storedName, size, err := u.storage.Save(ctx, up.FileName, up.ContentType, up.Reader, u.maxUploadB)
	if err != nil {
		return nil, err
	}

	att := &domain.Attachment{
		ID:          uuid.New(),
		JobID:       jobID,
		FileName:    up.FileName,
		StoredName:  storedName,
		ContentType: up.ContentType,
		Size:        size,
		CreatedAt:   time.Now().UTC(),
	}

	if err := u.jobs.AddAttachment(ctx, att); err != nil {
		_ = u.storage.Delete(ctx, storedName)
		return nil, err
	}

	u.invalidateCache(ctx)
	return att, nil
}

// DeleteAttachment removes a job attachment from DB and storage.
func (u *AdminJobUsecase) DeleteAttachment(ctx context.Context, jobID, attID uuid.UUID) error {
	att, err := u.jobs.GetAttachmentByID(ctx, attID)
	if err != nil {
		return err
	}
	if att.JobID != jobID {
		return domain.ErrNotFound
	}
	if err := u.jobs.DeleteAttachment(ctx, attID); err != nil {
		return err
	}
	if u.storage != nil {
		_ = u.storage.Delete(ctx, att.StoredName)
	}
	u.invalidateCache(ctx)
	return nil
}

// GetAttachmentForDownload returns attachment metadata and stream if accessible to caller.
func (u *AdminJobUsecase) GetAttachmentForDownload(ctx context.Context, attID uuid.UUID, isAdmin bool) (*domain.Attachment, io.ReadCloser, error) {
	att, err := u.jobs.GetAttachmentByID(ctx, attID)
	if err != nil {
		return nil, nil, err
	}
	job, err := u.jobs.GetByID(ctx, att.JobID)
	if err != nil {
		return nil, nil, err
	}
	if !job.IsPublished && !isAdmin {
		return nil, nil, domain.ErrForbidden
	}
	if u.storage == nil {
		return nil, nil, fmt.Errorf("%w: file storage not configured", domain.ErrInternal)
	}
	rc, err := u.storage.Open(ctx, att.StoredName)
	if err != nil {
		return nil, nil, err
	}
	return att, rc, nil
}
