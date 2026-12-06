package infrastructure

import (
	"context"
	"log/slog"
)

// LoggingEventPublisher logs domain events until RabbitMQ publishing is wired in ISSUE-12.
type LoggingEventPublisher struct {
	logger *slog.Logger
}

// NewLoggingEventPublisher creates a LoggingEventPublisher.
func NewLoggingEventPublisher(logger *slog.Logger) *LoggingEventPublisher {
	return &LoggingEventPublisher{logger: logger}
}

func (p *LoggingEventPublisher) Publish(_ context.Context, routingKey string, payload any) error {
	p.logger.Info("domain event published", slog.String("routing_key", routingKey), slog.Any("payload", payload))
	return nil
}

func (p *LoggingEventPublisher) Ping(_ context.Context) error {
	return nil
}
