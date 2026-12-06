package infrastructure

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"sync"
	"time"

	amqp "github.com/rabbitmq/amqp091-go"
)

const (
	EventsExchange     = "jobboard.events"
	EventsLoggerQueue  = "jobboard.events.logger"
	amqpReconnectDelay = 3 * time.Second
)

// RabbitMQEventPublisher publishes domain events to the jobboard.events topic exchange.
type RabbitMQEventPublisher struct {
	url    string
	logger *slog.Logger

	mu   sync.Mutex
	conn *amqp.Connection
	ch   *amqp.Channel
}

// NewRabbitMQEventPublisher creates a RabbitMQEventPublisher.
func NewRabbitMQEventPublisher(url string, logger *slog.Logger) *RabbitMQEventPublisher {
	return &RabbitMQEventPublisher{
		url:    url,
		logger: logger,
	}
}

func (p *RabbitMQEventPublisher) ensureChannel() (*amqp.Channel, error) {
	if p.conn != nil && !p.conn.IsClosed() && p.ch != nil && !p.ch.IsClosed() {
		return p.ch, nil
	}
	p.closeLocked()

	conn, err := amqp.Dial(p.url)
	if err != nil {
		return nil, fmt.Errorf("dial rabbitmq: %w", err)
	}
	ch, err := conn.Channel()
	if err != nil {
		_ = conn.Close()
		return nil, fmt.Errorf("open rabbitmq channel: %w", err)
	}
	if err := ch.ExchangeDeclare(
		EventsExchange,
		"topic",
		true,  // durable
		false, // auto-deleted
		false, // internal
		false, // no-wait
		nil,
	); err != nil {
		_ = ch.Close()
		_ = conn.Close()
		return nil, fmt.Errorf("declare exchange %s: %w", EventsExchange, err)
	}

	p.conn = conn
	p.ch = ch
	return p.ch, nil
}

func (p *RabbitMQEventPublisher) closeLocked() {
	if p.ch != nil {
		_ = p.ch.Close()
		p.ch = nil
	}
	if p.conn != nil {
		_ = p.conn.Close()
		p.conn = nil
	}
}

// Close closes the RabbitMQ channel and connection.
func (p *RabbitMQEventPublisher) Close() {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.closeLocked()
}

// Publish marshals payload as JSON and publishes it to jobboard.events with routingKey.
func (p *RabbitMQEventPublisher) Publish(ctx context.Context, routingKey string, payload any) error {
	body, err := json.Marshal(payload)
	if err != nil {
		return fmt.Errorf("marshal event payload: %w", err)
	}

	p.mu.Lock()
	defer p.mu.Unlock()

	for attempt := 0; attempt < 2; attempt++ {
		ch, err := p.ensureChannel()
		if err != nil {
			return err
		}

		pubErr := ch.PublishWithContext(
			ctx,
			EventsExchange,
			routingKey,
			false,
			false,
			amqp.Publishing{
				ContentType:  "application/json",
				DeliveryMode: amqp.Persistent,
				Timestamp:    time.Now().UTC(),
				Body:         body,
			},
		)
		if pubErr == nil {
			return nil
		}
		p.closeLocked()
		err = pubErr
	}

	return fmt.Errorf("publish event %s: %w", routingKey, err)
}

// Ping verifies RabbitMQ connectivity and exchange readiness.
func (p *RabbitMQEventPublisher) Ping(_ context.Context) error {
	p.mu.Lock()
	defer p.mu.Unlock()
	_, err := p.ensureChannel()
	return err
}

// StartConsumer subscribes to all events on jobboard.events and logs them until ctx is cancelled.
func (p *RabbitMQEventPublisher) StartConsumer(ctx context.Context) {
	for {
		if ctx.Err() != nil {
			return
		}
		if err := p.consumeOnce(ctx); err != nil && ctx.Err() == nil && p.logger != nil {
			p.logger.Warn("rabbitmq consumer disconnected, reconnecting", slog.Any("error", err))
		}
		select {
		case <-ctx.Done():
			return
		case <-time.After(amqpReconnectDelay):
		}
	}
}

func (p *RabbitMQEventPublisher) consumeOnce(ctx context.Context) error {
	conn, err := amqp.Dial(p.url)
	if err != nil {
		return err
	}
	defer func() { _ = conn.Close() }()

	ch, err := conn.Channel()
	if err != nil {
		return err
	}
	defer func() { _ = ch.Close() }()

	if err := ch.ExchangeDeclare(EventsExchange, "topic", true, false, false, false, nil); err != nil {
		return err
	}

	q, err := ch.QueueDeclare(EventsLoggerQueue, true, false, false, false, nil)
	if err != nil {
		return err
	}

	if err := ch.QueueBind(q.Name, "#", EventsExchange, false, nil); err != nil {
		return err
	}

	msgs, err := ch.Consume(q.Name, "jobboard-event-logger", false, false, false, false, nil)
	if err != nil {
		return err
	}

	if p.logger != nil {
		p.logger.Info("rabbitmq event consumer started", slog.String("queue", q.Name))
	}

	for {
		select {
		case <-ctx.Done():
			return nil
		case msg, ok := <-msgs:
			if !ok {
				return fmt.Errorf("delivery channel closed")
			}
			if p.logger != nil {
				p.logger.Info("rabbitmq event received",
					slog.String("routing_key", msg.RoutingKey),
					slog.String("payload", string(msg.Body)),
				)
			}
			_ = msg.Ack(false)
		}
	}
}
