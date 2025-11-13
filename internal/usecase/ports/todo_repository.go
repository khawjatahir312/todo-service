package ports

import (
	"context"

	"github.com/todo-service/internal/domain"
)

//go:generate go run go.uber.org/mock/mockgen -destination=../mocks/mock_todo_repository.go -package=mocks github.com/todo-service/internal/usecase/ports TodoRepository

type TodoRepository interface {
	Create(ctx context.Context, todo domain.TodoItem) error
}
