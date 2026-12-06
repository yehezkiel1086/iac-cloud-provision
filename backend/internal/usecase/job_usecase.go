package usecase

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"net/url"
	"time"

	"github.com/google/uuid"

	"github.com/yehezkiel1086/jobboard/backend/internal/domain"
)

const jobCacheTTL = 60 * time.Second

// JobListResult holds paginated job listings.
type JobListResult struct {
	Items    []domain.Job `json:"items"`
	Total    int          `json:"total"`
	Page     int          `json:"page"`
	PageSize int          `json:"page_size"`
}

// JobDetailResult holds a job listing and its attachment metadata.
type JobDetailResult struct {
	Job         domain.Job          `json:"job"`
	Attachments []domain.Attachment `json:"attachments"`
}

// JobUsecase handles public job listing queries with Redis caching.
type JobUsecase struct {
	jobs   domain.JobRepository
	cache  domain.Cache
	logger *slog.Logger
}

// NewJobUsecase creates a JobUsecase.
func NewJobUsecase(jobs domain.JobRepository, cache domain.Cache, logger *slog.Logger) *JobUsecase {
	return &JobUsecase{
		jobs:   jobs,
		cache:  cache,
		logger: logger,
	}
}

// List returns published jobs matching the filter, using a 60s cache when available.
func (u *JobUsecase) List(ctx context.Context, filter domain.JobFilter) (*JobListResult, error) {
	filter.PublishedOnly = true
	if filter.Page < 1 {
		filter.Page = 1
	}
	if filter.PageSize < 1 || filter.PageSize > 100 {
		filter.PageSize = 20
	}

	cacheKey := fmt.Sprintf("jobs:list:q=%s:loc=%s:type=%s:p=%d:ps=%d",
		url.QueryEscape(filter.Query),
		url.QueryEscape(filter.Location),
		url.QueryEscape(filter.EmploymentType),
		filter.Page,
		filter.PageSize,
	)

	if u.cache != nil {
		if raw, err := u.cache.Get(ctx, cacheKey); err == nil {
			var cached JobListResult
			if jsonErr := json.Unmarshal(raw, &cached); jsonErr == nil {
				if u.logger != nil {
					u.logger.Info("cache hit", slog.String("key", cacheKey))
				}
				return &cached, nil
			}
		}
	}

	items, total, err := u.jobs.List(ctx, filter)
	if err != nil {
		return nil, fmt.Errorf("list jobs: %w", err)
	}

	res := &JobListResult{
		Items:    items,
		Total:    total,
		Page:     filter.Page,
		PageSize: filter.PageSize,
	}

	if u.cache != nil {
		if raw, err := json.Marshal(res); err == nil {
			if setErr := u.cache.Set(ctx, cacheKey, raw, jobCacheTTL); setErr != nil && u.logger != nil {
				u.logger.Warn("failed to cache job list", slog.String("key", cacheKey), slog.Any("error", setErr))
			}
		}
	}

	return res, nil
}

// Get returns a published job and its attachments by ID, using a 60s cache when available.
func (u *JobUsecase) Get(ctx context.Context, id uuid.UUID) (*JobDetailResult, error) {
	cacheKey := "jobs:detail:" + id.String()

	if u.cache != nil {
		if raw, err := u.cache.Get(ctx, cacheKey); err == nil {
			var cached JobDetailResult
			if jsonErr := json.Unmarshal(raw, &cached); jsonErr == nil {
				if u.logger != nil {
					u.logger.Info("cache hit", slog.String("key", cacheKey))
				}
				return &cached, nil
			}
		}
	}

	job, err := u.jobs.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if !job.IsPublished {
		return nil, domain.ErrNotFound
	}

	atts, err := u.jobs.ListAttachments(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("list job attachments: %w", err)
	}

	res := &JobDetailResult{
		Job:         *job,
		Attachments: atts,
	}

	if u.cache != nil {
		if raw, err := json.Marshal(res); err == nil {
			if setErr := u.cache.Set(ctx, cacheKey, raw, jobCacheTTL); setErr != nil && u.logger != nil {
				u.logger.Warn("failed to cache job detail", slog.String("key", cacheKey), slog.Any("error", setErr))
			}
		}
	}

	return res, nil
}
