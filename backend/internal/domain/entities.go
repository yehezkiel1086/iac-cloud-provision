package domain

import (
	"time"

	"github.com/google/uuid"
)

// Role represents a user's authorization role.
type Role string

const (
	RoleUser  Role = "user"
	RoleAdmin Role = "admin"
)

// ApplicationStatus represents the review state of a job application.
type ApplicationStatus string

const (
	StatusPending  ApplicationStatus = "pending"
	StatusReviewed ApplicationStatus = "reviewed"
	StatusAccepted ApplicationStatus = "accepted"
	StatusRejected ApplicationStatus = "rejected"
)

// User represents a registered account.
type User struct {
	ID           uuid.UUID
	Email        string
	Name         string
	PasswordHash string
	Role         Role
	IsActive     bool
	CreatedAt    time.Time
}

// Job represents a job listing.
type Job struct {
	ID             uuid.UUID
	Title          string
	Company        string
	Location       string
	Description    string
	EmploymentType string
	SalaryRange    string
	IsPublished    bool
	CreatedBy      uuid.UUID
	CreatedAt      time.Time
	UpdatedAt      time.Time
}

// Attachment represents a file attached to a job listing.
type Attachment struct {
	ID          uuid.UUID
	JobID       uuid.UUID
	FileName    string
	StoredName  string
	ContentType string
	Size        int64
	CreatedAt   time.Time
}

// Application represents a user's application to a job listing.
type Application struct {
	ID           uuid.UUID
	UserID       uuid.UUID
	JobID        uuid.UUID
	CoverLetter  string
	CVStoredName string
	Status       ApplicationStatus
	CreatedAt    time.Time
	UpdatedAt    time.Time
}

// ApplicationWithJob includes summary details of the associated job listing.
type ApplicationWithJob struct {
	Application
	JobTitle    string
	JobCompany  string
	JobLocation string
}

// UserApplicationSummary summarizes an application owned by a user for admin views.
type UserApplicationSummary struct {
	ApplicationID uuid.UUID
	JobID         uuid.UUID
	JobTitle      string
	JobCompany    string
	Status        ApplicationStatus
	CVStoredName  string
	CreatedAt     time.Time
}

// UserWithApplications pairs a user with all of their job applications.
type UserWithApplications struct {
	User
	Applications []UserApplicationSummary
}
