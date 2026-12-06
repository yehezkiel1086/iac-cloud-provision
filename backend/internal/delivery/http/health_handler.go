package http

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/yehezkiel1086/jobboard/backend/internal/usecase"
)

// HealthHandler handles health check endpoints.
type HealthHandler struct {
	uc *usecase.HealthUsecase
}

// NewHealthHandler creates a HealthHandler.
func NewHealthHandler(uc *usecase.HealthUsecase) *HealthHandler {
	return &HealthHandler{uc: uc}
}

// Check returns the service and dependency health status.
func (h *HealthHandler) Check(c *gin.Context) {
	report := h.uc.Check(c.Request.Context())
	code := http.StatusOK
	if report.Status != "ok" {
		code = http.StatusServiceUnavailable
	}
	c.JSON(code, report)
}
