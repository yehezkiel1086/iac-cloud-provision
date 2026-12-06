package http

import (
	"log/slog"

	"github.com/gin-gonic/gin"
)

// NewRouter builds the Gin router with middleware and versioned API routes.
func NewRouter(logger *slog.Logger, healthHandler *HealthHandler) *gin.Engine {
	r := gin.New()
	r.Use(RequestID())
	r.Use(StructuredLogger(logger))
	r.Use(gin.Recovery())

	v1 := r.Group("/api/v1")
	{
		v1.GET("/health", healthHandler.Check)
	}

	return r
}
