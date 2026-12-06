package infrastructure

import (
	"context"
	"net"
	"time"

	amqp "github.com/rabbitmq/amqp091-go"
	"github.com/redis/go-redis/v9"
)

// RedisPinger implements domain.ComponentPinger for Redis.
type RedisPinger struct {
	client *redis.Client
}

// NewRedisPinger creates a Redis health pinger.
func NewRedisPinger(addr, password string) *RedisPinger {
	client := redis.NewClient(&redis.Options{
		Addr:     addr,
		Password: password,
	})
	return &RedisPinger{client: client}
}

// Name returns the component name.
func (p *RedisPinger) Name() string {
	return "redis"
}

// Ping checks Redis connectivity.
func (p *RedisPinger) Ping(ctx context.Context) error {
	return p.client.Ping(ctx).Err()
}

// Close closes the underlying Redis client.
func (p *RedisPinger) Close() error {
	return p.client.Close()
}

// RabbitMQPinger implements domain.ComponentPinger for RabbitMQ.
type RabbitMQPinger struct {
	url string
}

// NewRabbitMQPinger creates a RabbitMQ health pinger.
func NewRabbitMQPinger(url string) *RabbitMQPinger {
	return &RabbitMQPinger{url: url}
}

// Name returns the component name.
func (p *RabbitMQPinger) Name() string {
	return "rabbitmq"
}

// Ping checks RabbitMQ connectivity by opening and closing a connection.
func (p *RabbitMQPinger) Ping(ctx context.Context) error {
	deadline, ok := ctx.Deadline()
	timeout := 2 * time.Second
	if ok {
		if d := time.Until(deadline); d > 0 {
			timeout = d
		}
	}

	conn, err := amqp.DialConfig(p.url, amqp.Config{
		Dial: func(network, addr string) (net.Conn, error) {
			return net.DialTimeout(network, addr, timeout)
		},
	})
	if err != nil {
		return err
	}
	return conn.Close()
}
