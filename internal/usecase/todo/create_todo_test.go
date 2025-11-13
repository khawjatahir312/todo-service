package todo

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	"go.uber.org/mock/gomock"

	"github.com/todo-service/internal/domain"
	"github.com/todo-service/internal/usecase/mocks"
)

func TestNewCreateTodoUseCaseValidation(t *testing.T) {
	t.Parallel()

	ctrl := gomock.NewController(t)
	t.Cleanup(ctrl.Finish)

	publisher := mocks.NewMockStreamPublisher(ctrl)
	repo := mocks.NewMockTodoRepository(ctrl)

	uCase, err := NewCreateTodoUseCase(nil, publisher, "todos")
	require.Error(t, err)
	require.Nil(t, uCase)

	uCase, err = NewCreateTodoUseCase(repo, nil, "todos")
	require.Error(t, err)
	require.Nil(t, uCase)

	uCase, err = NewCreateTodoUseCase(repo, publisher, "")
	require.Error(t, err)
	require.Nil(t, uCase)
}

func TestCreateTodoUseCaseExecuteSuccess(t *testing.T) {
	t.Parallel()

	ctrl := gomock.NewController(t)
	t.Cleanup(ctrl.Finish)

	repo := mocks.NewMockTodoRepository(ctrl)
	publisher := mocks.NewMockStreamPublisher(ctrl)

	uCase, err := NewCreateTodoUseCase(repo, publisher, "todos")
	require.NoError(t, err)

	fixedTime := time.Date(2025, 1, 2, 3, 4, 5, 0, time.UTC)
	uCase.withNow(func() time.Time { return fixedTime })

	input := CreateTodoInput{
		Description: "  Write tests  ",
		DueDate:     time.Date(2025, 2, 3, 4, 5, 6, 0, time.FixedZone("UTC+1", 3600)),
		FileID:      "file-123",
	}

	repo.EXPECT().Create(gomock.Any(), gomock.AssignableToTypeOf(domain.TodoItem{})).DoAndReturn(
		func(_ context.Context, todo domain.TodoItem) error {
			require.NotEmpty(t, todo.ID)
			require.Equal(t, "Write tests", todo.Description)
			require.Equal(t, input.DueDate.UTC(), todo.DueDate)
			require.Equal(t, "file-123", todo.FileID)
			require.Equal(t, fixedTime, todo.CreatedAt)
			require.Equal(t, fixedTime, todo.UpdatedAt)
			return nil
		},
	).Times(1)

	publisher.EXPECT().Publish(gomock.Any(), "todos", gomock.Any()).DoAndReturn(
		func(_ context.Context, stream string, values map[string]any) error {
			require.Equal(t, "todos", stream)
			require.Equal(t, "Write tests", values["description"])
			require.Equal(t, "file-123", values["file_id"])
			require.Equal(t, fixedTime.Format(time.RFC3339Nano), values["created_at"])
			return nil
		},
	).Times(1)

	output, err := uCase.Execute(context.Background(), input)
	require.NoError(t, err)
	require.Equal(t, "Write tests", output.Todo.Description)
	require.Equal(t, input.DueDate.UTC(), output.Todo.DueDate)
}

func TestCreateTodoUseCaseExecuteValidation(t *testing.T) {
	t.Parallel()

	ctrl := gomock.NewController(t)
	t.Cleanup(ctrl.Finish)

	repo := mocks.NewMockTodoRepository(ctrl)
	publisher := mocks.NewMockStreamPublisher(ctrl)

	uCase, err := NewCreateTodoUseCase(repo, publisher, "todos")
	require.NoError(t, err)

	_, err = uCase.Execute(context.Background(), CreateTodoInput{})
	require.Error(t, err)

	_, err = uCase.Execute(context.Background(), CreateTodoInput{Description: "Test"})
	require.Error(t, err)
}

func TestCreateTodoUseCaseRepositoryError(t *testing.T) {
	t.Parallel()

	ctrl := gomock.NewController(t)
	t.Cleanup(ctrl.Finish)

	repo := mocks.NewMockTodoRepository(ctrl)
	publisher := mocks.NewMockStreamPublisher(ctrl)

	uCase, err := NewCreateTodoUseCase(repo, publisher, "todos")
	require.NoError(t, err)

	repo.EXPECT().Create(gomock.Any(), gomock.AssignableToTypeOf(domain.TodoItem{})).Return(errors.New("db error"))

	_, err = uCase.Execute(context.Background(), CreateTodoInput{Description: "Test", DueDate: time.Now()})
	require.Error(t, err)
}

func TestCreateTodoUseCasePublisherError(t *testing.T) {
	t.Parallel()

	ctrl := gomock.NewController(t)
	t.Cleanup(ctrl.Finish)

	repo := mocks.NewMockTodoRepository(ctrl)
	publisher := mocks.NewMockStreamPublisher(ctrl)

	uCase, err := NewCreateTodoUseCase(repo, publisher, "todos")
	require.NoError(t, err)

	repo.EXPECT().Create(gomock.Any(), gomock.AssignableToTypeOf(domain.TodoItem{})).Return(nil)
	publisher.EXPECT().Publish(gomock.Any(), "todos", gomock.Any()).Return(errors.New("redis error"))

	_, err = uCase.Execute(context.Background(), CreateTodoInput{Description: "Test", DueDate: time.Now()})
	require.Error(t, err)
}
