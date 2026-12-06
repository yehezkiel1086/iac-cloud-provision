package usecase

import (
	"context"
	"fmt"
	"time"

	"github.com/yehezkiel1086/jobboard/backend/internal/domain"
)

// HealthReport represents the health check result for the service and its dependencies.
type HealthReport struct {
	Status     string            `json:"status"`
	Components map[string]string `json:"components"`
}

// HealthUsecase checks registered component pingers.
type HealthUsecase struct {
	pingers []domain.ComponentPinger
}

// NewHealthUsecase creates a HealthUsecase with the given component pingers.
func NewHealthUsecase(pingers ...domain.ComponentPinger) *HealthUsecase {
	return &HealthUsecase{pingers: pingers}
}

// Check pings all registered components and returns an aggregated HealthReport.
func (u *HealthUsecase) Check(ctx context.Context) HealthReport {
	report := HealthReport{
		Status:     "ok",
		Components: make(map[string]string, len(u.pingers)),
	}

	for _, p := range u.pingers {
		pingCtx, cancel := context.WithTimeout(ctx, 2*time.Second)
		err := p.Ping(pingCtx)
		cancel()

		if err != nil {
			report.Status = "degraded"
			report.Components[p.Name()] = fmt.Sprintf("error: %v", err)
		} else {
			report.Components[p.Name()] = "ok"
		}
	}

	return report
}
