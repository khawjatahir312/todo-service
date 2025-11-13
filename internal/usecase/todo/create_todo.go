package todo

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"

	"github.com/todo-service/internal/domain"
	"github.com/todo-service/internal/usecase/ports"
)

type CreateTodoInput struct {
	Description string
	DueDate     time.Time
	FileID      string
}

type CreateTodoOutput struct {
	Todo domain.TodoItem
}

type CreateTodoUseCase struct {
	repo       ports.TodoRepository
	publisher  ports.StreamPublisher
	streamName string
	now        func() time.Time
}

func NewCreateTodoUseCase(repo ports.TodoRepository, publisher ports.StreamPublisher, streamName string) (*CreateTodoUseCase, error) {
	if repo == nil {
		return nil, fmt.Errorf("repository is required")
	}
	if publisher == nil {
		return nil, fmt.Errorf("publisher is required")
	}
	if strings.TrimSpace(streamName) == "" {
		return nil, fmt.Errorf("stream name is required")
	}

	return &CreateTodoUseCase{
		repo:       repo,
		publisher:  publisher,
		streamName: strings.TrimSpace(streamName),
		now:        time.Now,
	}, nil
}

func (uc *CreateTodoUseCase) withNow(now func() time.Time) {
	if now != nil {
		uc.now = now
	}
}

func (uc *CreateTodoUseCase) Execute(ctx context.Context, input CreateTodoInput) (CreateTodoOutput, error) {
	description := strings.TrimSpace(input.Description)
	if description == "" {
		return CreateTodoOutput{}, fmt.Errorf("description is required")
	}

	if input.DueDate.IsZero() {
		return CreateTodoOutput{}, fmt.Errorf("due date is required")
	}

	now := uc.now().UTC()
	todo := domain.TodoItem{
		ID:          domain.TodoID(uuid.NewString()),
		Description: description,
		DueDate:     input.DueDate.UTC(),
		FileID:      strings.TrimSpace(input.FileID),
		CreatedAt:   now,
		UpdatedAt:   now,
	}

	if err := uc.repo.Create(ctx, todo); err != nil {
		return CreateTodoOutput{}, err
	}

	event := map[string]any{
		"id":          string(todo.ID),
		"description": todo.Description,
		"due_date":    todo.DueDate.Format(time.RFC3339Nano),
		"file_id":     todo.FileID,
		"created_at":  todo.CreatedAt.Format(time.RFC3339Nano),
	}

	if err := uc.publisher.Publish(ctx, uc.streamName, event); err != nil {
		return CreateTodoOutput{}, err
	}

	return CreateTodoOutput{Todo: todo}, nil
}
