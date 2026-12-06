package http

import (
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"github.com/yehezkiel1086/jobboard/backend/internal/domain"
	"github.com/yehezkiel1086/jobboard/backend/internal/usecase"
)

// JobResponse represents a job listing in API responses.
type JobResponse struct {
	ID             string    `json:"id"`
	Title          string    `json:"title"`
	Company        string    `json:"company"`
	Location       string    `json:"location"`
	Description    string    `json:"description"`
	EmploymentType string    `json:"employment_type"`
	SalaryRange    string    `json:"salary_range"`
	IsPublished    bool      `json:"is_published"`
	CreatedBy      string    `json:"created_by"`
	CreatedAt      time.Time `json:"created_at"`
	UpdatedAt      time.Time `json:"updated_at"`
}

// AttachmentResponse represents job attachment metadata.
type AttachmentResponse struct {
	ID          string    `json:"id"`
	JobID       string    `json:"job_id"`
	FileName    string    `json:"file_name"`
	ContentType string    `json:"content_type"`
	Size        int64     `json:"size"`
	CreatedAt   time.Time `json:"created_at"`
}

// JobListResponse represents a paginated list of jobs.
type JobListResponse struct {
	Items    []JobResponse `json:"items"`
	Total    int           `json:"total"`
	Page     int           `json:"page"`
	PageSize int           `json:"page_size"`
}

// JobDetailResponse represents a job with its attachments.
type JobDetailResponse struct {
	JobResponse
	Attachments []AttachmentResponse `json:"attachments"`
}

// JobHandler handles public job listing endpoints.
type JobHandler struct {
	uc *usecase.JobUsecase
}

// NewJobHandler creates a JobHandler.
func NewJobHandler(uc *usecase.JobUsecase) *JobHandler {
	return &JobHandler{uc: uc}
}

// List returns published jobs filtered by query parameters.
func (h *JobHandler) List(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "20"))

	res, err := h.uc.List(c.Request.Context(), domain.JobFilter{
		Query:          c.Query("query"),
		Location:       c.Query("location"),
		EmploymentType: c.Query("type"),
		Page:           page,
		PageSize:       pageSize,
	})
	if err != nil {
		RespondError(c, err)
		return
	}

	items := make([]JobResponse, 0, len(res.Items))
	for i := range res.Items {
		items = append(items, toJobResponse(&res.Items[i]))
	}

	c.JSON(http.StatusOK, JobListResponse{
		Items:    items,
		Total:    res.Total,
		Page:     res.Page,
		PageSize: res.PageSize,
	})
}

// Get returns a published job and its attachment metadata.
func (h *JobHandler) Get(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		RespondError(c, domain.ErrValidation)
		return
	}

	res, err := h.uc.Get(c.Request.Context(), id)
	if err != nil {
		RespondError(c, err)
		return
	}

	atts := make([]AttachmentResponse, 0, len(res.Attachments))
	for _, a := range res.Attachments {
		atts = append(atts, AttachmentResponse{
			ID:          a.ID.String(),
			JobID:       a.JobID.String(),
			FileName:    a.FileName,
			ContentType: a.ContentType,
			Size:        a.Size,
			CreatedAt:   a.CreatedAt,
		})
	}

	c.JSON(http.StatusOK, JobDetailResponse{
		JobResponse: toJobResponse(&res.Job),
		Attachments: atts,
	})
}

func toJobResponse(j *domain.Job) JobResponse {
	return JobResponse{
		ID:             j.ID.String(),
		Title:          j.Title,
		Company:        j.Company,
		Location:       j.Location,
		Description:    j.Description,
		EmploymentType: j.EmploymentType,
		SalaryRange:    j.SalaryRange,
		IsPublished:    j.IsPublished,
		CreatedBy:      j.CreatedBy.String(),
		CreatedAt:      j.CreatedAt,
		UpdatedAt:      j.UpdatedAt,
	}
}
