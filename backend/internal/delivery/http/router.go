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
	jobHandler *JobHandler,
	appHandler *ApplicationHandler,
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

		if jobHandler != nil {
			jobs := v1.Group("/jobs")
			{
				jobs.GET("", jobHandler.List)
				jobs.GET("/:id", jobHandler.Get)
				if appHandler != nil {
					jobs.POST("/:id/apply", AuthRequired(tokens), RequireRole(domain.RoleUser), appHandler.Apply)
				}
			}
		}

		if appHandler != nil {
			me := v1.Group("/me", AuthRequired(tokens))
			{
				me.GET("/applications", appHandler.ListMine)
				me.DELETE("/applications/:id", appHandler.Withdraw)
			}
		}
	}

	return r
}
