package domain

import "time"

type TodoID string

type TodoItem struct {
	ID          TodoID
	Description string
	DueDate     time.Time
	FileID      string
	CreatedAt   time.Time
	UpdatedAt   time.Time
}
