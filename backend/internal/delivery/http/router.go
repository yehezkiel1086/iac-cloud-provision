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
	adminHandler *AdminHandler,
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

		if adminHandler != nil {
			v1.GET("/files/jobs/:attId", adminHandler.DownloadJobAttachment)

			admin := v1.Group("/admin", AuthRequired(tokens), RequireRole(domain.RoleAdmin))
			{
				admin.GET("/jobs", adminHandler.ListJobs)
				admin.POST("/jobs", adminHandler.CreateJob)
				admin.PUT("/jobs/:id", adminHandler.UpdateJob)
				admin.DELETE("/jobs/:id", adminHandler.DeleteJob)
				admin.PATCH("/jobs/:id/publish", adminHandler.PublishJob)
				admin.POST("/jobs/:id/attachments", adminHandler.UploadJobAttachment)
				admin.DELETE("/jobs/:id/attachments/:attId", adminHandler.DeleteJobAttachment)

				admin.GET("/users", adminHandler.ListUsers)
				admin.GET("/users/:id", adminHandler.GetUser)
				admin.PATCH("/users/:id/status", adminHandler.UpdateUserStatus)
				admin.DELETE("/users/:id", adminHandler.DeleteUser)

				admin.PATCH("/applications/:id/status", adminHandler.UpdateApplicationStatus)
				admin.GET("/applications/:id/cv", adminHandler.DownloadApplicationCV)
			}
		}
	}

	return r
}
