package handler

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"

	"github.com/todo-service/internal/domain"
	todousecase "github.com/todo-service/internal/usecase/todo"
)

type fakeTodoUseCase struct {
	out todousecase.CreateTodoOutput
	err error
}

func (f *fakeTodoUseCase) Execute(ctx context.Context, input todousecase.CreateTodoInput) (todousecase.CreateTodoOutput, error) {
	return f.out, f.err
}

func TestTodoHandlerSuccess(t *testing.T) {
	gin.SetMode(gin.TestMode)

	todo := domain.TodoItem{
		ID:          "id",
		Description: "Test",
		DueDate:     time.Now().UTC().Truncate(time.Second),
	}

	uc := &fakeTodoUseCase{out: todousecase.CreateTodoOutput{Todo: todo}}
	h := NewTodoHandler(uc)

	r := gin.New()
	h.Register(r)

	payload := map[string]any{
		"description": "Test",
		"dueDate":     todo.DueDate.Format(time.RFC3339),
	}

	body, err := json.Marshal(payload)
	require.NoError(t, err)

	req := httptest.NewRequest(http.MethodPost, "/todo", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")

	recorder := httptest.NewRecorder()
	r.ServeHTTP(recorder, req)

	require.Equal(t, http.StatusCreated, recorder.Code)
	require.Contains(t, recorder.Body.String(), "Test")
}

func TestTodoHandlerValidationError(t *testing.T) {
	gin.SetMode(gin.TestMode)

	r := gin.New()
	h := NewTodoHandler(&fakeTodoUseCase{})
	h.Register(r)

	req := httptest.NewRequest(http.MethodPost, "/todo", bytes.NewBufferString("{}"))
	req.Header.Set("Content-Type", "application/json")

	recorder := httptest.NewRecorder()
	r.ServeHTTP(recorder, req)

	require.Equal(t, http.StatusBadRequest, recorder.Code)
}

func TestTodoHandlerUseCaseError(t *testing.T) {
	gin.SetMode(gin.TestMode)

	r := gin.New()
	h := NewTodoHandler(&fakeTodoUseCase{err: errors.New("failed")})
	h.Register(r)

	payload := map[string]any{
		"description": "Test",
		"dueDate":     time.Now().UTC().Format(time.RFC3339),
	}

	body, err := json.Marshal(payload)
	require.NoError(t, err)

	req := httptest.NewRequest(http.MethodPost, "/todo", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")

	recorder := httptest.NewRecorder()
	r.ServeHTTP(recorder, req)

	require.Equal(t, http.StatusInternalServerError, recorder.Code)
}
