package usecase

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
)

type stubPinger struct {
	name string
	err  error
}

func (s stubPinger) Name() string                 { return s.name }
func (s stubPinger) Ping(_ context.Context) error { return s.err }

func TestHealthUsecase_Check(t *testing.T) {
	tests := []struct {
		name           string
		pingers        []stubPinger
		expectedStatus string
	}{
		{
			name: "all components ok",
			pingers: []stubPinger{
				{name: "postgres"},
				{name: "redis"},
				{name: "rabbitmq"},
			},
			expectedStatus: "ok",
		},
		{
			name: "one component failing marks degraded",
			pingers: []stubPinger{
				{name: "postgres"},
				{name: "redis", err: errors.New("connection refused")},
				{name: "rabbitmq"},
			},
			expectedStatus: "degraded",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			pingers := make([]interface {
				Name() string
				Ping(context.Context) error
			}, 0, len(tc.pingers))
			_ = pingers
			uc := &HealthUsecase{}
			for _, p := range tc.pingers {
				uc.pingers = append(uc.pingers, p)
			}

			report := uc.Check(context.Background())
			assert.Equal(t, tc.expectedStatus, report.Status)
			assert.Len(t, report.Components, len(tc.pingers))
		})
	}
}
