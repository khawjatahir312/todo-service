package messaging

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/redis/go-redis/v9"
	"github.com/stretchr/testify/require"
	"go.uber.org/mock/gomock"

	"github.com/todo-service/internal/infrastructure/messaging/mocks"
)

func TestNewRedisStreamPublisherValidation(t *testing.T) {
	t.Parallel()

	pub, err := NewRedisStreamPublisher(nil, 0, false)
	require.Error(t, err)
	require.Nil(t, pub)
}

func TestRedisStreamPublisherPublishSuccess(t *testing.T) {
	t.Parallel()

	ctrl := gomock.NewController(t)
	t.Cleanup(ctrl.Finish)

	client := mocks.NewMockRedisClient(ctrl)

	publisher, err := NewRedisStreamPublisher(client, 100, true)
	require.NoError(t, err)

	values := map[string]any{"id": "123", "description": "todo"}

	client.EXPECT().XAdd(gomock.Any(), gomock.AssignableToTypeOf(&redis.XAddArgs{})).DoAndReturn(
		func(_ context.Context, args *redis.XAddArgs) *redis.StringCmd {
			require.Equal(t, "todos", args.Stream)
			require.EqualValues(t, values, args.Values)
			require.Equal(t, int64(100), args.MaxLen)
			require.True(t, args.Approx)
			return redis.NewStringResult("123-0", nil)
		},
	)

	require.NoError(t, publisher.Publish(context.Background(), "todos", values))
}

func TestRedisStreamPublisherPublishValidatesInput(t *testing.T) {
	t.Parallel()

	ctrl := gomock.NewController(t)
	t.Cleanup(ctrl.Finish)

	client := mocks.NewMockRedisClient(ctrl)

	publisher, err := NewRedisStreamPublisher(client, 0, false)
	require.NoError(t, err)

	client.EXPECT().XAdd(gomock.Any(), gomock.Any()).Times(0)

	err = publisher.Publish(context.Background(), "", map[string]any{"foo": "bar"})
	require.Error(t, err)

	err = publisher.Publish(context.Background(), "todos", map[string]any{})
	require.Error(t, err)
}

func TestRedisStreamPublisherPublishPropagatesError(t *testing.T) {
	t.Parallel()

	ctrl := gomock.NewController(t)
	t.Cleanup(ctrl.Finish)

	client := mocks.NewMockRedisClient(ctrl)

	publisher, err := NewRedisStreamPublisher(client, 0, false)
	require.NoError(t, err)

	values := map[string]any{"id": "123"}
	pubErr := errors.New("redis down")

	client.EXPECT().XAdd(gomock.Any(), gomock.AssignableToTypeOf(&redis.XAddArgs{})).Return(redis.NewStringResult("", pubErr))

	err = publisher.Publish(context.Background(), "todos", values)
	require.Error(t, err)
	require.ErrorContains(t, err, "xadd")
	require.ErrorIs(t, err, pubErr)
}

type benchmarkRedisClient struct{}

func (benchmarkRedisClient) XAdd(ctx context.Context, a *redis.XAddArgs) *redis.StringCmd {
	return redis.NewStringResult("ok", nil)
}

func BenchmarkRedisStreamPublisherPublish(b *testing.B) {
	client := benchmarkRedisClient{}
	publisher, err := NewRedisStreamPublisher(client, 100, true)
	if err != nil {
		b.Fatalf("new publisher: %v", err)
	}

	payload := map[string]any{
		"id":          "123",
		"description": "Benchmark",
		"due_date":    time.Now().UTC().Format(time.RFC3339Nano),
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		if err := publisher.Publish(context.Background(), "todos", payload); err != nil {
			b.Fatalf("publish: %v", err)
		}
	}
}
