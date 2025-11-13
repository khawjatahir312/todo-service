package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/todo-service/internal/domain"
)

const insertTodoQuery = `INSERT INTO todo_items (id, description, due_date, file_id, created_at, updated_at)
VALUES (?, ?, ?, ?, ?, ?)`

type MySQLTodoRepository struct {
	db *sql.DB
}

func NewMySQLTodoRepository(db *sql.DB) (*MySQLTodoRepository, error) {
	if db == nil {
		return nil, errors.New("db is required")
	}

	return &MySQLTodoRepository{db: db}, nil
}

func (r *MySQLTodoRepository) Create(ctx context.Context, todo domain.TodoItem) error {
	if todo.ID == "" {
		return fmt.Errorf("todo id is required")
	}

	_, err := r.db.ExecContext(
		ctx,
		insertTodoQuery,
		string(todo.ID),
		todo.Description,
		todo.DueDate,
		sql.NullString{String: todo.FileID, Valid: todo.FileID != ""},
		todo.CreatedAt,
		todo.UpdatedAt,
	)

	if err != nil {
		return fmt.Errorf("insert todo: %w", err)
	}

	return nil
}
