package postgres

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/yehezkiel1086/jobboard/backend/internal/domain"
)

// UserRepo implements domain.UserRepository using PostgreSQL.
type UserRepo struct {
	pool *pgxpool.Pool
}

// NewUserRepo creates a UserRepo.
func NewUserRepo(pool *pgxpool.Pool) *UserRepo {
	return &UserRepo{pool: pool}
}

func (r *UserRepo) Create(ctx context.Context, user *domain.User) error {
	const q = `
		INSERT INTO users (id, email, name, password_hash, role, is_active, created_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7)
	`
	_, err := r.pool.Exec(ctx, q, user.ID, user.Email, user.Name, user.PasswordHash, string(user.Role), user.IsActive, user.CreatedAt)
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			return domain.ErrEmailTaken
		}
		return fmt.Errorf("insert user: %w", err)
	}
	return nil
}

func (r *UserRepo) GetByID(ctx context.Context, id uuid.UUID) (*domain.User, error) {
	const q = `
		SELECT id, email, name, password_hash, role, is_active, created_at
		FROM users
		WHERE id = $1
	`
	var u domain.User
	var role string
	err := r.pool.QueryRow(ctx, q, id).Scan(&u.ID, &u.Email, &u.Name, &u.PasswordHash, &role, &u.IsActive, &u.CreatedAt)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, domain.ErrNotFound
		}
		return nil, fmt.Errorf("select user by id: %w", err)
	}
	u.Role = domain.Role(role)
	return &u, nil
}

func (r *UserRepo) GetByEmail(ctx context.Context, email string) (*domain.User, error) {
	const q = `
		SELECT id, email, name, password_hash, role, is_active, created_at
		FROM users
		WHERE email = $1
	`
	var u domain.User
	var role string
	err := r.pool.QueryRow(ctx, q, email).Scan(&u.ID, &u.Email, &u.Name, &u.PasswordHash, &role, &u.IsActive, &u.CreatedAt)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, domain.ErrNotFound
		}
		return nil, fmt.Errorf("select user by email: %w", err)
	}
	u.Role = domain.Role(role)
	return &u, nil
}

func (r *UserRepo) ExistsAdmin(ctx context.Context) (bool, error) {
	const q = `SELECT EXISTS(SELECT 1 FROM users WHERE role = 'admin')`
	var exists bool
	if err := r.pool.QueryRow(ctx, q).Scan(&exists); err != nil {
		return false, fmt.Errorf("check admin existence: %w", err)
	}
	return exists, nil
}

func (r *UserRepo) List(ctx context.Context) ([]domain.User, error) {
	const q = `
		SELECT id, email, name, password_hash, role, is_active, created_at
		FROM users
		ORDER BY created_at DESC
	`
	rows, err := r.pool.Query(ctx, q)
	if err != nil {
		return nil, fmt.Errorf("list users: %w", err)
	}
	defer rows.Close()

	var users []domain.User
	for rows.Next() {
		var u domain.User
		var role string
		if err := rows.Scan(&u.ID, &u.Email, &u.Name, &u.PasswordHash, &role, &u.IsActive, &u.CreatedAt); err != nil {
			return nil, fmt.Errorf("scan user: %w", err)
		}
		u.Role = domain.Role(role)
		users = append(users, u)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate users: %w", err)
	}
	return users, nil
}

func (r *UserRepo) UpdateActive(ctx context.Context, id uuid.UUID, active bool) error {
	const q = `UPDATE users SET is_active = $2 WHERE id = $1`
	tag, err := r.pool.Exec(ctx, q, id, active)
	if err != nil {
		return fmt.Errorf("update user active: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return domain.ErrNotFound
	}
	return nil
}

func (r *UserRepo) Delete(ctx context.Context, id uuid.UUID) error {
	const q = `DELETE FROM users WHERE id = $1`
	tag, err := r.pool.Exec(ctx, q, id)
	if err != nil {
		return fmt.Errorf("delete user: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return domain.ErrNotFound
	}
	return nil
}

func (r *UserRepo) ListWithApplications(ctx context.Context, filter domain.UserFilter) ([]domain.UserWithApplications, int, error) {
	var where []string
	var args []any

	if q := strings.TrimSpace(filter.Query); q != "" {
		args = append(args, "%"+q+"%")
		idx := len(args)
		where = append(where, fmt.Sprintf("(name ILIKE $%d OR email ILIKE $%d)", idx, idx))
	}
	if role := strings.TrimSpace(filter.Role); role != "" {
		args = append(args, role)
		where = append(where, fmt.Sprintf("role = $%d", len(args)))
	}

	whereClause := ""
	if len(where) > 0 {
		whereClause = "WHERE " + strings.Join(where, " AND ")
	}

	var total int
	countSQL := fmt.Sprintf("SELECT COUNT(*) FROM users %s", whereClause)
	if err := r.pool.QueryRow(ctx, countSQL, args...).Scan(&total); err != nil {
		return nil, 0, fmt.Errorf("count users: %w", err)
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
		SELECT id, email, name, password_hash, role, is_active, created_at
		FROM users
		%s
		ORDER BY created_at DESC
		LIMIT $%d OFFSET $%d
	`, whereClause, len(args)-1, len(args))

	rows, err := r.pool.Query(ctx, listSQL, args...)
	if err != nil {
		return nil, 0, fmt.Errorf("list users with filter: %w", err)
	}
	defer rows.Close()

	users := make([]domain.UserWithApplications, 0)
	userIDs := make([]uuid.UUID, 0)
	idxByID := make(map[uuid.UUID]int)

	for rows.Next() {
		var u domain.User
		var role string
		if err := rows.Scan(&u.ID, &u.Email, &u.Name, &u.PasswordHash, &role, &u.IsActive, &u.CreatedAt); err != nil {
			return nil, 0, fmt.Errorf("scan user: %w", err)
		}
		u.Role = domain.Role(role)
		idxByID[u.ID] = len(users)
		userIDs = append(userIDs, u.ID)
		users = append(users, domain.UserWithApplications{
			User:         u,
			Applications: []domain.UserApplicationSummary{},
		})
	}
	if err := rows.Err(); err != nil {
		return nil, 0, fmt.Errorf("iterate users: %w", err)
	}

	if len(userIDs) == 0 {
		return users, total, nil
	}

	const appSQL = `
		SELECT a.id, a.user_id, a.job_id, j.title, j.company, a.status, a.cv_stored_name, a.created_at
		FROM applications a
		JOIN jobs j ON j.id = a.job_id
		WHERE a.user_id = ANY($1)
		ORDER BY a.created_at DESC
	`
	appRows, err := r.pool.Query(ctx, appSQL, userIDs)
	if err != nil {
		return nil, 0, fmt.Errorf("batch load user applications: %w", err)
	}
	defer appRows.Close()

	for appRows.Next() {
		var userID uuid.UUID
		var sum domain.UserApplicationSummary
		var status string
		if err := appRows.Scan(&sum.ApplicationID, &userID, &sum.JobID, &sum.JobTitle, &sum.JobCompany, &status, &sum.CVStoredName, &sum.CreatedAt); err != nil {
			return nil, 0, fmt.Errorf("scan user application summary: %w", err)
		}
		sum.Status = domain.ApplicationStatus(status)
		if idx, ok := idxByID[userID]; ok {
			users[idx].Applications = append(users[idx].Applications, sum)
		}
	}
	if err := appRows.Err(); err != nil {
		return nil, 0, fmt.Errorf("iterate user application summaries: %w", err)
	}

	return users, total, nil
}

func (r *UserRepo) GetByIDWithApplications(ctx context.Context, id uuid.UUID) (*domain.UserWithApplications, error) {
	u, err := r.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}

	const appSQL = `
		SELECT a.id, a.job_id, j.title, j.company, a.status, a.cv_stored_name, a.created_at
		FROM applications a
		JOIN jobs j ON j.id = a.job_id
		WHERE a.user_id = $1
		ORDER BY a.created_at DESC
	`
	rows, err := r.pool.Query(ctx, appSQL, id)
	if err != nil {
		return nil, fmt.Errorf("load user applications: %w", err)
	}
	defer rows.Close()

	apps := make([]domain.UserApplicationSummary, 0)
	for rows.Next() {
		var sum domain.UserApplicationSummary
		var status string
		if err := rows.Scan(&sum.ApplicationID, &sum.JobID, &sum.JobTitle, &sum.JobCompany, &status, &sum.CVStoredName, &sum.CreatedAt); err != nil {
			return nil, fmt.Errorf("scan user application summary: %w", err)
		}
		sum.Status = domain.ApplicationStatus(status)
		apps = append(apps, sum)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate user applications: %w", err)
	}

	return &domain.UserWithApplications{
		User:         *u,
		Applications: apps,
	}, nil
}
