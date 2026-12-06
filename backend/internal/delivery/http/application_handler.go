package http

import (
	"errors"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"github.com/yehezkiel1086/jobboard/backend/internal/domain"
	"github.com/yehezkiel1086/jobboard/backend/internal/usecase"
)

// ApplicationResponse represents a job application in API responses.
type ApplicationResponse struct {
	ID           string                   `json:"id"`
	UserID       string                   `json:"user_id"`
	JobID        string                   `json:"job_id"`
	CoverLetter  string                   `json:"cover_letter"`
	CVStoredName string                   `json:"cv_stored_name,omitempty"`
	Status       domain.ApplicationStatus `json:"status"`
	CreatedAt    time.Time                `json:"created_at"`
	UpdatedAt    time.Time                `json:"updated_at"`
}

// MyApplicationResponse includes job summary fields for /me/applications.
type MyApplicationResponse struct {
	ApplicationResponse
	JobTitle    string `json:"job_title"`
	JobCompany  string `json:"job_company"`
	JobLocation string `json:"job_location"`
}

// ApplicationHandler handles user job application endpoints.
type ApplicationHandler struct {
	uc *usecase.ApplicationUsecase
}

// NewApplicationHandler creates an ApplicationHandler.
func NewApplicationHandler(uc *usecase.ApplicationUsecase) *ApplicationHandler {
	return &ApplicationHandler{uc: uc}
}

// Apply submits a job application (multipart form with optional CV).
func (h *ApplicationHandler) Apply(c *gin.Context) {
	userID, ok := currentUserID(c)
	if !ok {
		RespondError(c, domain.ErrUnauthorized)
		return
	}

	jobID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		RespondError(c, domain.ErrValidation)
		return
	}

	coverLetter := c.PostForm("cover_letter")

	var cvUpload *usecase.CVUpload
	fileHeader, err := c.FormFile("cv")
	if err != nil && !errors.Is(err, http.ErrMissingFile) {
		c.JSON(http.StatusBadRequest, errorResponse{Error: "invalid multipart upload"})
		return
	}
	if fileHeader != nil {
		f, openErr := fileHeader.Open()
		if openErr != nil {
			c.JSON(http.StatusBadRequest, errorResponse{Error: "failed to read uploaded file"})
			return
		}
		defer func() {
			_ = f.Close()
		}()
		cvUpload = &usecase.CVUpload{
			FileName:    fileHeader.Filename,
			ContentType: fileHeader.Header.Get("Content-Type"),
			Reader:      f,
		}
	}

	app, err := h.uc.Apply(c.Request.Context(), userID, jobID, coverLetter, cvUpload)
	if err != nil {
		RespondError(c, err)
		return
	}

	c.JSON(http.StatusCreated, toApplicationResponse(app))
}

// ListMine returns the current user's applications.
func (h *ApplicationHandler) ListMine(c *gin.Context) {
	userID, ok := currentUserID(c)
	if !ok {
		RespondError(c, domain.ErrUnauthorized)
		return
	}

	apps, err := h.uc.ListMine(c.Request.Context(), userID)
	if err != nil {
		RespondError(c, err)
		return
	}

	res := make([]MyApplicationResponse, 0, len(apps))
	for i := range apps {
		res = append(res, MyApplicationResponse{
			ApplicationResponse: toApplicationResponse(&apps[i].Application),
			JobTitle:            apps[i].JobTitle,
			JobCompany:          apps[i].JobCompany,
			JobLocation:         apps[i].JobLocation,
		})
	}

	c.JSON(http.StatusOK, gin.H{"items": res})
}

// Withdraw deletes a pending application belonging to the current user.
func (h *ApplicationHandler) Withdraw(c *gin.Context) {
	userID, ok := currentUserID(c)
	if !ok {
		RespondError(c, domain.ErrUnauthorized)
		return
	}

	appID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		RespondError(c, domain.ErrValidation)
		return
	}

	if err := h.uc.Withdraw(c.Request.Context(), userID, appID); err != nil {
		RespondError(c, err)
		return
	}

	c.Status(http.StatusNoContent)
}

func toApplicationResponse(a *domain.Application) ApplicationResponse {
	return ApplicationResponse{
		ID:           a.ID.String(),
		UserID:       a.UserID.String(),
		JobID:        a.JobID.String(),
		CoverLetter:  a.CoverLetter,
		CVStoredName: a.CVStoredName,
		Status:       a.Status,
		CreatedAt:    a.CreatedAt,
		UpdatedAt:    a.UpdatedAt,
	}
}
