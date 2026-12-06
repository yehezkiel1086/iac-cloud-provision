package postgres

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/yehezkiel1086/jobboard/backend/internal/domain"
)

// JobRepo implements domain.JobRepository using PostgreSQL.
type JobRepo struct {
	pool *pgxpool.Pool
}

// NewJobRepo creates a JobRepo.
func NewJobRepo(pool *pgxpool.Pool) *JobRepo {
	return &JobRepo{pool: pool}
}

func (r *JobRepo) Create(ctx context.Context, job *domain.Job) error {
	const q = `
		INSERT INTO jobs (id, title, company, location, description, employment_type, salary_range, is_published, created_by, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11)
	`
	_, err := r.pool.Exec(ctx, q,
		job.ID, job.Title, job.Company, job.Location, job.Description,
		job.EmploymentType, job.SalaryRange, job.IsPublished, job.CreatedBy,
		job.CreatedAt, job.UpdatedAt,
	)
	if err != nil {
		return fmt.Errorf("insert job: %w", err)
	}
	return nil
}

func (r *JobRepo) GetByID(ctx context.Context, id uuid.UUID) (*domain.Job, error) {
	const q = `
		SELECT id, title, company, location, description, employment_type, salary_range, is_published, created_by, created_at, updated_at
		FROM jobs
		WHERE id = $1
	`
	var j domain.Job
	err := r.pool.QueryRow(ctx, q, id).Scan(
		&j.ID, &j.Title, &j.Company, &j.Location, &j.Description,
		&j.EmploymentType, &j.SalaryRange, &j.IsPublished, &j.CreatedBy,
		&j.CreatedAt, &j.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, domain.ErrNotFound
		}
		return nil, fmt.Errorf("select job by id: %w", err)
	}
	return &j, nil
}

func (r *JobRepo) List(ctx context.Context, filter domain.JobFilter) ([]domain.Job, int, error) {
	var where []string
	var args []any

	if filter.PublishedOnly {
		where = append(where, "is_published = TRUE")
	}
	if q := strings.TrimSpace(filter.Query); q != "" {
		args = append(args, "%"+q+"%")
		idx := len(args)
		where = append(where, fmt.Sprintf("(title ILIKE $%d OR company ILIKE $%d OR description ILIKE $%d)", idx, idx, idx))
	}
	if loc := strings.TrimSpace(filter.Location); loc != "" {
		args = append(args, "%"+loc+"%")
		where = append(where, fmt.Sprintf("location ILIKE $%d", len(args)))
	}
	if empType := strings.TrimSpace(filter.EmploymentType); empType != "" {
		args = append(args, empType)
		where = append(where, fmt.Sprintf("employment_type = $%d", len(args)))
	}

	whereClause := ""
	if len(where) > 0 {
		whereClause = "WHERE " + strings.Join(where, " AND ")
	}

	countSQL := fmt.Sprintf("SELECT COUNT(*) FROM jobs %s", whereClause)
	var total int
	if err := r.pool.QueryRow(ctx, countSQL, args...).Scan(&total); err != nil {
		return nil, 0, fmt.Errorf("count jobs: %w", err)
	}

	page := filter.Page
	if page < 1 {
		page = 1
	}
	pageSize := filter.PageSize
	if pageSize < 1 {
		pageSize = 20
	}
	offset := (page - 1) * pageSize

	args = append(args, pageSize, offset)
	listSQL := fmt.Sprintf(`
		SELECT id, title, company, location, description, employment_type, salary_range, is_published, created_by, created_at, updated_at
		FROM jobs
		%s
		ORDER BY created_at DESC
		LIMIT $%d OFFSET $%d
	`, whereClause, len(args)-1, len(args))

	rows, err := r.pool.Query(ctx, listSQL, args...)
	if err != nil {
		return nil, 0, fmt.Errorf("list jobs: %w", err)
	}
	defer rows.Close()

	jobs := make([]domain.Job, 0)
	for rows.Next() {
		var j domain.Job
		if err := rows.Scan(
			&j.ID, &j.Title, &j.Company, &j.Location, &j.Description,
			&j.EmploymentType, &j.SalaryRange, &j.IsPublished, &j.CreatedBy,
			&j.CreatedAt, &j.UpdatedAt,
		); err != nil {
			return nil, 0, fmt.Errorf("scan job: %w", err)
		}
		jobs = append(jobs, j)
	}
	if err := rows.Err(); err != nil {
		return nil, 0, fmt.Errorf("iterate jobs: %w", err)
	}

	return jobs, total, nil
}

func (r *JobRepo) Update(ctx context.Context, job *domain.Job) error {
	const q = `
		UPDATE jobs
		SET title = $2, company = $3, location = $4, description = $5,
		    employment_type = $6, salary_range = $7, is_published = $8, updated_at = $9
		WHERE id = $1
	`
	tag, err := r.pool.Exec(ctx, q,
		job.ID, job.Title, job.Company, job.Location, job.Description,
		job.EmploymentType, job.SalaryRange, job.IsPublished, job.UpdatedAt,
	)
	if err != nil {
		return fmt.Errorf("update job: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return domain.ErrNotFound
	}
	return nil
}

func (r *JobRepo) Delete(ctx context.Context, id uuid.UUID) error {
	const q = `DELETE FROM jobs WHERE id = $1`
	tag, err := r.pool.Exec(ctx, q, id)
	if err != nil {
		return fmt.Errorf("delete job: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return domain.ErrNotFound
	}
	return nil
}

func (r *JobRepo) AddAttachment(ctx context.Context, att *domain.Attachment) error {
	const q = `
		INSERT INTO job_attachments (id, job_id, file_name, stored_name, content_type, size, created_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7)
	`
	_, err := r.pool.Exec(ctx, q, att.ID, att.JobID, att.FileName, att.StoredName, att.ContentType, att.Size, att.CreatedAt)
	if err != nil {
		return fmt.Errorf("insert attachment: %w", err)
	}
	return nil
}

func (r *JobRepo) ListAttachments(ctx context.Context, jobID uuid.UUID) ([]domain.Attachment, error) {
	const q = `
		SELECT id, job_id, file_name, stored_name, content_type, size, created_at
		FROM job_attachments
		WHERE job_id = $1
		ORDER BY created_at ASC
	`
	rows, err := r.pool.Query(ctx, q, jobID)
	if err != nil {
		return nil, fmt.Errorf("list attachments: %w", err)
	}
	defer rows.Close()

	atts := make([]domain.Attachment, 0)
	for rows.Next() {
		var a domain.Attachment
		if err := rows.Scan(&a.ID, &a.JobID, &a.FileName, &a.StoredName, &a.ContentType, &a.Size, &a.CreatedAt); err != nil {
			return nil, fmt.Errorf("scan attachment: %w", err)
		}
		atts = append(atts, a)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate attachments: %w", err)
	}
	return atts, nil
}

func (r *JobRepo) GetAttachmentByID(ctx context.Context, id uuid.UUID) (*domain.Attachment, error) {
	const q = `
		SELECT id, job_id, file_name, stored_name, content_type, size, created_at
		FROM job_attachments
		WHERE id = $1
	`
	var a domain.Attachment
	err := r.pool.QueryRow(ctx, q, id).Scan(&a.ID, &a.JobID, &a.FileName, &a.StoredName, &a.ContentType, &a.Size, &a.CreatedAt)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, domain.ErrNotFound
		}
		return nil, fmt.Errorf("select attachment by id: %w", err)
	}
	return &a, nil
}

func (r *JobRepo) DeleteAttachment(ctx context.Context, id uuid.UUID) error {
	const q = `DELETE FROM job_attachments WHERE id = $1`
	tag, err := r.pool.Exec(ctx, q, id)
	if err != nil {
		return fmt.Errorf("delete attachment: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return domain.ErrNotFound
	}
	return nil
}
