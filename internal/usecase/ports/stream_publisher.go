package ports

import "context"

//go:generate go run go.uber.org/mock/mockgen -destination=../mocks/mock_stream_publisher.go -package=mocks github.com/todo-service/internal/usecase/ports StreamPublisher

type StreamPublisher interface {
	Publish(ctx context.Context, stream string, values map[string]any) error
}
