package repository

import (
	"context"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/stretchr/testify/require"

	"github.com/todo-service/internal/domain"
)

func TestNewMySQLTodoRepositoryValidation(t *testing.T) {
	t.Parallel()

	repo, err := NewMySQLTodoRepository(nil)
	require.Error(t, err)
	require.Nil(t, repo)
}

func TestMySQLTodoRepositoryCreateSuccess(t *testing.T) {
	t.Parallel()

	db, mock, err := sqlmock.New()
	require.NoError(t, err)
	t.Cleanup(func() {
		_ = db.Close()
	})

	repo, err := NewMySQLTodoRepository(db)
	require.NoError(t, err)

	todo := domain.TodoItem{
		ID:          domain.TodoID("1234"),
		Description: "Test todo",
		DueDate:     time.Now().UTC().Truncate(time.Second),
		FileID:      "file-1",
		CreatedAt:   time.Now().UTC().Truncate(time.Second),
		UpdatedAt:   time.Now().UTC().Truncate(time.Second),
	}

	mock.ExpectExec("INSERT INTO todo_items").
		WithArgs(
			string(todo.ID),
			todo.Description,
			todo.DueDate,
			sqlmock.AnyArg(),
			todo.CreatedAt,
			todo.UpdatedAt,
		).
		WillReturnResult(sqlmock.NewResult(1, 1))

	require.NoError(t, repo.Create(context.Background(), todo))
	require.NoError(t, mock.ExpectationsWereMet())
}

func TestMySQLTodoRepositoryCreateRequiresID(t *testing.T) {
	t.Parallel()

	db, mock, err := sqlmock.New()
	require.NoError(t, err)
	t.Cleanup(func() {
		_ = db.Close()
	})

	repo, err := NewMySQLTodoRepository(db)
	require.NoError(t, err)

	err = repo.Create(context.Background(), domain.TodoItem{})
	require.Error(t, err)
	require.Contains(t, err.Error(), "todo id is required")
	require.NoError(t, mock.ExpectationsWereMet())
}

func BenchmarkMySQLTodoRepositoryCreate(b *testing.B) {
	db, mock, err := sqlmock.New()
	if err != nil {
		b.Fatalf("sqlmock: %v", err)
	}
	defer db.Close()

	repo, err := NewMySQLTodoRepository(db)
	if err != nil {
		b.Fatalf("new repository: %v", err)
	}

	now := time.Now().UTC().Truncate(time.Second)
	todo := domain.TodoItem{
		ID:          domain.TodoID("bench-id"),
		Description: "Benchmark todo",
		DueDate:     now,
		FileID:      "file-id",
		CreatedAt:   now,
		UpdatedAt:   now,
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		mock.ExpectExec("INSERT INTO todo_items").
			WithArgs(
				string(todo.ID),
				todo.Description,
				todo.DueDate,
				sqlmock.AnyArg(),
				todo.CreatedAt,
				todo.UpdatedAt,
			).
			WillReturnResult(sqlmock.NewResult(1, 1))

		if err := repo.Create(context.Background(), todo); err != nil {
			b.Fatalf("create: %v", err)
		}
	}

	if err := mock.ExpectationsWereMet(); err != nil {
		b.Fatalf("expectations: %v", err)
	}
}
