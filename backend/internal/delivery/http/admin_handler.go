package http

import (
	"fmt"
	"io"
	"net/http"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"github.com/yehezkiel1086/jobboard/backend/internal/domain"
	"github.com/yehezkiel1086/jobboard/backend/internal/usecase"
)

// JobUpsertRequest represents the payload to create or update a job.
type JobUpsertRequest struct {
	Title          string `json:"title" binding:"required,min=1,max=200"`
	Company        string `json:"company" binding:"required,min=1,max=150"`
	Location       string `json:"location" binding:"required,min=1,max=150"`
	Description    string `json:"description" binding:"required,min=1"`
	EmploymentType string `json:"employment_type" binding:"required,min=1,max=50"`
	SalaryRange    string `json:"salary_range"`
	IsPublished    bool   `json:"is_published"`
}

// PublishJobRequest toggles a job's published state.
type PublishJobRequest struct {
	IsPublished bool `json:"is_published"`
}

// UpdateUserStatusRequest toggles a user's active state.
type UpdateUserStatusRequest struct {
	IsActive bool `json:"is_active"`
}

// UpdateApplicationStatusRequest updates an application's review status.
type UpdateApplicationStatusRequest struct {
	Status domain.ApplicationStatus `json:"status" binding:"required,oneof=pending reviewed accepted rejected"`
}

// AdminUserApplicationResponse summarizes an application under a user.
type AdminUserApplicationResponse struct {
	ApplicationID string                   `json:"application_id"`
	JobID         string                   `json:"job_id"`
	JobTitle      string                   `json:"job_title"`
	JobCompany    string                   `json:"job_company"`
	Status        domain.ApplicationStatus `json:"status"`
	CVStoredName  string                   `json:"cv_stored_name,omitempty"`
	CreatedAt     time.Time                `json:"created_at"`
}

// AdminUserResponse pairs a user profile with their applications.
type AdminUserResponse struct {
	UserResponse
	Applications []AdminUserApplicationResponse `json:"applications"`
}

// AdminUserListResponse is a paginated list of users with their applications.
type AdminUserListResponse struct {
	Items    []AdminUserResponse `json:"items"`
	Total    int                 `json:"total"`
	Page     int                 `json:"page"`
	PageSize int                 `json:"page_size"`
}

// AdminHandler handles admin-only endpoints and attachment downloads.
type AdminHandler struct {
	jobs   *usecase.AdminJobUsecase
	users  *usecase.AdminUserUsecase
	apps   *usecase.AdminApplicationUsecase
	tokens domain.TokenService
}

// NewAdminHandler creates an AdminHandler.
func NewAdminHandler(
	jobs *usecase.AdminJobUsecase,
	users *usecase.AdminUserUsecase,
	apps *usecase.AdminApplicationUsecase,
	tokens domain.TokenService,
) *AdminHandler {
	return &AdminHandler{
		jobs:   jobs,
		users:  users,
		apps:   apps,
		tokens: tokens,
	}
}

func (h *AdminHandler) ListJobs(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "20"))

	res, err := h.jobs.ListAll(c.Request.Context(), domain.JobFilter{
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

func (h *AdminHandler) CreateJob(c *gin.Context) {
	adminID, ok := currentUserID(c)
	if !ok {
		RespondError(c, domain.ErrUnauthorized)
		return
	}

	var req JobUpsertRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, errorResponse{Error: err.Error()})
		return
	}

	job, err := h.jobs.Create(c.Request.Context(), adminID, usecase.JobInput{
		Title:          req.Title,
		Company:        req.Company,
		Location:       req.Location,
		Description:    req.Description,
		EmploymentType: req.EmploymentType,
		SalaryRange:    req.SalaryRange,
		IsPublished:    req.IsPublished,
	})
	if err != nil {
		RespondError(c, err)
		return
	}

	c.JSON(http.StatusCreated, toJobResponse(job))
}

func (h *AdminHandler) UpdateJob(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		RespondError(c, domain.ErrValidation)
		return
	}

	var req JobUpsertRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, errorResponse{Error: err.Error()})
		return
	}

	job, err := h.jobs.Update(c.Request.Context(), id, usecase.JobInput{
		Title:          req.Title,
		Company:        req.Company,
		Location:       req.Location,
		Description:    req.Description,
		EmploymentType: req.EmploymentType,
		SalaryRange:    req.SalaryRange,
		IsPublished:    req.IsPublished,
	})
	if err != nil {
		RespondError(c, err)
		return
	}

	c.JSON(http.StatusOK, toJobResponse(job))
}

func (h *AdminHandler) DeleteJob(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		RespondError(c, domain.ErrValidation)
		return
	}
	if err := h.jobs.Delete(c.Request.Context(), id); err != nil {
		RespondError(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}

func (h *AdminHandler) PublishJob(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		RespondError(c, domain.ErrValidation)
		return
	}

	var req PublishJobRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, errorResponse{Error: err.Error()})
		return
	}

	job, err := h.jobs.Publish(c.Request.Context(), id, req.IsPublished)
	if err != nil {
		RespondError(c, err)
		return
	}

	c.JSON(http.StatusOK, toJobResponse(job))
}

func (h *AdminHandler) UploadJobAttachment(c *gin.Context) {
	jobID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		RespondError(c, domain.ErrValidation)
		return
	}

	fh, err := c.FormFile("file")
	if err != nil {
		c.JSON(http.StatusBadRequest, errorResponse{Error: "file field is required"})
		return
	}
	f, err := fh.Open()
	if err != nil {
		c.JSON(http.StatusBadRequest, errorResponse{Error: "failed to open uploaded file"})
		return
	}
	defer func() { _ = f.Close() }()

	att, err := h.jobs.AddAttachment(c.Request.Context(), jobID, usecase.AttachmentUpload{
		FileName:    fh.Filename,
		ContentType: fh.Header.Get("Content-Type"),
		Reader:      f,
	})
	if err != nil {
		RespondError(c, err)
		return
	}

	c.JSON(http.StatusCreated, AttachmentResponse{
		ID:          att.ID.String(),
		JobID:       att.JobID.String(),
		FileName:    att.FileName,
		ContentType: att.ContentType,
		Size:        att.Size,
		CreatedAt:   att.CreatedAt,
	})
}

func (h *AdminHandler) DeleteJobAttachment(c *gin.Context) {
	jobID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		RespondError(c, domain.ErrValidation)
		return
	}
	attID, err := uuid.Parse(c.Param("attId"))
	if err != nil {
		RespondError(c, domain.ErrValidation)
		return
	}
	if err := h.jobs.DeleteAttachment(c.Request.Context(), jobID, attID); err != nil {
		RespondError(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}

func (h *AdminHandler) DownloadJobAttachment(c *gin.Context) {
	attID, err := uuid.Parse(c.Param("attId"))
	if err != nil {
		RespondError(c, domain.ErrValidation)
		return
	}

	isAdmin := h.isAdminRequest(c)
	att, rc, err := h.jobs.GetAttachmentForDownload(c.Request.Context(), attID, isAdmin)
	if err != nil {
		RespondError(c, err)
		return
	}
	defer func() { _ = rc.Close() }()

	ct := att.ContentType
	if ct == "" {
		ct = "application/octet-stream"
	}
	c.Header("Content-Disposition", fmt.Sprintf(`attachment; filename="%s"`, filepath.Base(att.FileName)))
	c.Header("Content-Type", ct)
	c.Status(http.StatusOK)
	_, _ = io.Copy(c.Writer, rc)
}

func (h *AdminHandler) isAdminRequest(c *gin.Context) bool {
	if h.tokens == nil {
		return false
	}
	parts := strings.SplitN(c.GetHeader("Authorization"), " ", 2)
	if len(parts) != 2 || !strings.EqualFold(parts[0], "Bearer") {
		return false
	}
	claims, err := h.tokens.Verify(strings.TrimSpace(parts[1]))
	if err != nil {
		return false
	}
	return claims.Role == domain.RoleAdmin
}

func (h *AdminHandler) ListUsers(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "20"))

	res, err := h.users.List(c.Request.Context(), domain.UserFilter{
		Query:    c.Query("query"),
		Role:     c.Query("role"),
		Page:     page,
		PageSize: pageSize,
	})
	if err != nil {
		RespondError(c, err)
		return
	}

	items := make([]AdminUserResponse, 0, len(res.Items))
	for i := range res.Items {
		items = append(items, toAdminUserResponse(&res.Items[i]))
	}
	c.JSON(http.StatusOK, AdminUserListResponse{
		Items:    items,
		Total:    res.Total,
		Page:     res.Page,
		PageSize: res.PageSize,
	})
}

func (h *AdminHandler) GetUser(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		RespondError(c, domain.ErrValidation)
		return
	}
	u, err := h.users.Get(c.Request.Context(), id)
	if err != nil {
		RespondError(c, err)
		return
	}
	c.JSON(http.StatusOK, toAdminUserResponse(u))
}

func (h *AdminHandler) UpdateUserStatus(c *gin.Context) {
	actorID, ok := currentUserID(c)
	if !ok {
		RespondError(c, domain.ErrUnauthorized)
		return
	}
	targetID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		RespondError(c, domain.ErrValidation)
		return
	}

	var req UpdateUserStatusRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, errorResponse{Error: err.Error()})
		return
	}

	if err := h.users.UpdateStatus(c.Request.Context(), actorID, targetID, req.IsActive); err != nil {
		RespondError(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}

func (h *AdminHandler) DeleteUser(c *gin.Context) {
	actorID, ok := currentUserID(c)
	if !ok {
		RespondError(c, domain.ErrUnauthorized)
		return
	}
	targetID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		RespondError(c, domain.ErrValidation)
		return
	}
	if err := h.users.Delete(c.Request.Context(), actorID, targetID); err != nil {
		RespondError(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}

func (h *AdminHandler) UpdateApplicationStatus(c *gin.Context) {
	appID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		RespondError(c, domain.ErrValidation)
		return
	}
	var req UpdateApplicationStatusRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, errorResponse{Error: err.Error()})
		return
	}
	app, err := h.apps.UpdateStatus(c.Request.Context(), appID, req.Status)
	if err != nil {
		RespondError(c, err)
		return
	}
	c.JSON(http.StatusOK, toApplicationResponse(app))
}

func (h *AdminHandler) DownloadApplicationCV(c *gin.Context) {
	appID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		RespondError(c, domain.ErrValidation)
		return
	}
	storedName, rc, err := h.apps.GetCVForDownload(c.Request.Context(), appID)
	if err != nil {
		RespondError(c, err)
		return
	}
	defer func() { _ = rc.Close() }()

	c.Header("Content-Disposition", fmt.Sprintf(`attachment; filename="%s"`, filepath.Base(storedName)))
	c.Header("Content-Type", "application/octet-stream")
	c.Status(http.StatusOK)
	_, _ = io.Copy(c.Writer, rc)
}

func toAdminUserResponse(u *domain.UserWithApplications) AdminUserResponse {
	apps := make([]AdminUserApplicationResponse, 0, len(u.Applications))
	for _, a := range u.Applications {
		apps = append(apps, AdminUserApplicationResponse{
			ApplicationID: a.ApplicationID.String(),
			JobID:         a.JobID.String(),
			JobTitle:      a.JobTitle,
			JobCompany:    a.JobCompany,
			Status:        a.Status,
			CVStoredName:  a.CVStoredName,
			CreatedAt:     a.CreatedAt,
		})
	}
	return AdminUserResponse{
		UserResponse: toUserResponse(&u.User),
		Applications: apps,
	}
}
