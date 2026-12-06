package http

import (
	"log/slog"

	"github.com/gin-gonic/gin"

	"github.com/yehezkiel1086/jobboard/backend/internal/domain"
)

// NewRouter builds the Gin router with middleware and versioned API routes.
func NewRouter(
	logger *slog.Logger,
	tokens domain.TokenService,
	healthHandler *HealthHandler,
	authHandler *AuthHandler,
) *gin.Engine {
	r := gin.New()
	r.Use(RequestID())
	r.Use(StructuredLogger(logger))
	r.Use(gin.Recovery())

	v1 := r.Group("/api/v1")
	{
		v1.GET("/health", healthHandler.Check)

		auth := v1.Group("/auth")
		{
			auth.POST("/register", authHandler.Register)
			auth.POST("/login", authHandler.Login)
			auth.GET("/me", AuthRequired(tokens), authHandler.Me)
		}
	}

	return r
}
