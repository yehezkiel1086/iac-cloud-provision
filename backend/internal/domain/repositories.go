package domain

import (
	"context"

	"github.com/google/uuid"
)

// UserFilter specifies query filters and pagination for listing users.
type UserFilter struct {
	Query    string
	Role     string
	Page     int
	PageSize int
}

// UserRepository defines persistence operations for users.
type UserRepository interface {
	Create(ctx context.Context, user *User) error
	GetByID(ctx context.Context, id uuid.UUID) (*User, error)
	GetByEmail(ctx context.Context, email string) (*User, error)
	ExistsAdmin(ctx context.Context) (bool, error)
	List(ctx context.Context) ([]User, error)
	ListWithApplications(ctx context.Context, filter UserFilter) ([]UserWithApplications, int, error)
	GetByIDWithApplications(ctx context.Context, id uuid.UUID) (*UserWithApplications, error)
	UpdateActive(ctx context.Context, id uuid.UUID, active bool) error
	Delete(ctx context.Context, id uuid.UUID) error
}

// JobFilter specifies query filters and pagination for listing jobs.
type JobFilter struct {
	PublishedOnly  bool
	Query          string
	Location       string
	EmploymentType string
	Page           int
	PageSize       int
}

// JobRepository defines persistence operations for job listings and attachments.
type JobRepository interface {
	Create(ctx context.Context, job *Job) error
	GetByID(ctx context.Context, id uuid.UUID) (*Job, error)
	List(ctx context.Context, filter JobFilter) ([]Job, int, error)
	Update(ctx context.Context, job *Job) error
	Delete(ctx context.Context, id uuid.UUID) error
	AddAttachment(ctx context.Context, att *Attachment) error
	ListAttachments(ctx context.Context, jobID uuid.UUID) ([]Attachment, error)
	GetAttachmentByID(ctx context.Context, id uuid.UUID) (*Attachment, error)
	DeleteAttachment(ctx context.Context, id uuid.UUID) error
}

// ApplicationRepository defines persistence operations for job applications.
type ApplicationRepository interface {
	Create(ctx context.Context, app *Application) error
	GetByID(ctx context.Context, id uuid.UUID) (*Application, error)
	ListByUser(ctx context.Context, userID uuid.UUID) ([]ApplicationWithJob, error)
	ListByJob(ctx context.Context, jobID uuid.UUID) ([]Application, error)
	UpdateStatus(ctx context.Context, id uuid.UUID, status ApplicationStatus) error
	Delete(ctx context.Context, id uuid.UUID) error
}
