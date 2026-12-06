package postgres

import (
	"context"
	"errors"
	"fmt"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/yehezkiel1086/jobboard/backend/internal/domain"
)

// ApplicationRepo implements domain.ApplicationRepository using PostgreSQL.
type ApplicationRepo struct {
	pool *pgxpool.Pool
}

// NewApplicationRepo creates an ApplicationRepo.
func NewApplicationRepo(pool *pgxpool.Pool) *ApplicationRepo {
	return &ApplicationRepo{pool: pool}
}

func (r *ApplicationRepo) Create(ctx context.Context, app *domain.Application) error {
	const q = `
		INSERT INTO applications (id, user_id, job_id, cover_letter, cv_stored_name, status, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
	`
	_, err := r.pool.Exec(ctx, q,
		app.ID, app.UserID, app.JobID, app.CoverLetter, app.CVStoredName,
		string(app.Status), app.CreatedAt, app.UpdatedAt,
	)
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			return fmt.Errorf("%w: already applied to this job", domain.ErrConflict)
		}
		return fmt.Errorf("insert application: %w", err)
	}
	return nil
}

func (r *ApplicationRepo) GetByID(ctx context.Context, id uuid.UUID) (*domain.Application, error) {
	const q = `
		SELECT id, user_id, job_id, cover_letter, cv_stored_name, status, created_at, updated_at
		FROM applications
		WHERE id = $1
	`
	var a domain.Application
	var status string
	err := r.pool.QueryRow(ctx, q, id).Scan(
		&a.ID, &a.UserID, &a.JobID, &a.CoverLetter, &a.CVStoredName,
		&status, &a.CreatedAt, &a.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, domain.ErrNotFound
		}
		return nil, fmt.Errorf("select application by id: %w", err)
	}
	a.Status = domain.ApplicationStatus(status)
	return &a, nil
}

func (r *ApplicationRepo) ListByUser(ctx context.Context, userID uuid.UUID) ([]domain.ApplicationWithJob, error) {
	const q = `
		SELECT a.id, a.user_id, a.job_id, a.cover_letter, a.cv_stored_name, a.status, a.created_at, a.updated_at,
		       j.title, j.company, j.location
		FROM applications a
		JOIN jobs j ON j.id = a.job_id
		WHERE a.user_id = $1
		ORDER BY a.created_at DESC
	`
	rows, err := r.pool.Query(ctx, q, userID)
	if err != nil {
		return nil, fmt.Errorf("list user applications: %w", err)
	}
	defer rows.Close()

	res := make([]domain.ApplicationWithJob, 0)
	for rows.Next() {
		var item domain.ApplicationWithJob
		var status string
		if err := rows.Scan(
			&item.ID, &item.UserID, &item.JobID, &item.CoverLetter, &item.CVStoredName,
			&status, &item.CreatedAt, &item.UpdatedAt,
			&item.JobTitle, &item.JobCompany, &item.JobLocation,
		); err != nil {
			return nil, fmt.Errorf("scan user application: %w", err)
		}
		item.Status = domain.ApplicationStatus(status)
		res = append(res, item)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate user applications: %w", err)
	}
	return res, nil
}

func (r *ApplicationRepo) ListByJob(ctx context.Context, jobID uuid.UUID) ([]domain.Application, error) {
	const q = `
		SELECT id, user_id, job_id, cover_letter, cv_stored_name, status, created_at, updated_at
		FROM applications
		WHERE job_id = $1
		ORDER BY created_at DESC
	`
	rows, err := r.pool.Query(ctx, q, jobID)
	if err != nil {
		return nil, fmt.Errorf("list job applications: %w", err)
	}
	defer rows.Close()

	res := make([]domain.Application, 0)
	for rows.Next() {
		var a domain.Application
		var status string
		if err := rows.Scan(
			&a.ID, &a.UserID, &a.JobID, &a.CoverLetter, &a.CVStoredName,
			&status, &a.CreatedAt, &a.UpdatedAt,
		); err != nil {
			return nil, fmt.Errorf("scan job application: %w", err)
		}
		a.Status = domain.ApplicationStatus(status)
		res = append(res, a)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate job applications: %w", err)
	}
	return res, nil
}

func (r *ApplicationRepo) UpdateStatus(ctx context.Context, id uuid.UUID, status domain.ApplicationStatus) error {
	const q = `UPDATE applications SET status = $2, updated_at = NOW() WHERE id = $1`
	tag, err := r.pool.Exec(ctx, q, id, string(status))
	if err != nil {
		return fmt.Errorf("update application status: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return domain.ErrNotFound
	}
	return nil
}

func (r *ApplicationRepo) Delete(ctx context.Context, id uuid.UUID) error {
	const q = `DELETE FROM applications WHERE id = $1`
	tag, err := r.pool.Exec(ctx, q, id)
	if err != nil {
		return fmt.Errorf("delete application: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return domain.ErrNotFound
	}
	return nil
}
