package messaging

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/redis/go-redis/v9"
)

//go:generate go run go.uber.org/mock/mockgen -destination=./mocks/redis_client_mock.go -package=mocks github.com/todo-service/internal/infrastructure/messaging RedisClient

type RedisClient interface {
	XAdd(ctx context.Context, a *redis.XAddArgs) *redis.StringCmd
}

type RedisStreamPublisher struct {
	client RedisClient
	maxLen int64
	approx bool
}

func NewRedisStreamPublisher(client RedisClient, maxLen int64, approximate bool) (*RedisStreamPublisher, error) {
	if client == nil {
		return nil, errors.New("redis client is required")
	}

	return &RedisStreamPublisher{
		client: client,
		maxLen: maxLen,
		approx: approximate,
	}, nil
}

func (p *RedisStreamPublisher) Publish(ctx context.Context, stream string, values map[string]any) error {
	if strings.TrimSpace(stream) == "" {
		return fmt.Errorf("stream name is required")
	}

	if len(values) == 0 {
		return fmt.Errorf("values must not be empty")
	}

	args := &redis.XAddArgs{
		Stream: stream,
		Values: values,
	}

	if p.maxLen > 0 {
		args.MaxLen = p.maxLen
		args.Approx = p.approx
	}

	cmd := p.client.XAdd(ctx, args)
	if cmd == nil {
		return fmt.Errorf("xadd returned nil command")
	}

	if _, err := cmd.Result(); err != nil {
		return fmt.Errorf("xadd: %w", err)
	}

	return nil
}
