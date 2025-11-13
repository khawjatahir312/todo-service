package integration

import (
	"bytes"
	"context"
	"encoding/json"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"

	"github.com/todo-service/internal/domain"
	"github.com/todo-service/internal/interface/http/handler"
	fileusecase "github.com/todo-service/internal/usecase/file"
	todousecase "github.com/todo-service/internal/usecase/todo"
)

type recordingUploadUseCase struct {
	inputs []fileusecase.UploadFileInput
	out    fileusecase.UploadFileOutput
	err    error
}

func (r *recordingUploadUseCase) Execute(ctx context.Context, input fileusecase.UploadFileInput) (fileusecase.UploadFileOutput, error) {
	r.inputs = append(r.inputs, input)
	if r.err != nil {
		return fileusecase.UploadFileOutput{}, r.err
	}
	return r.out, nil
}

type recordingTodoUseCase struct {
	inputs []todousecase.CreateTodoInput
	out    todousecase.CreateTodoOutput
	err    error
}

func (r *recordingTodoUseCase) Execute(ctx context.Context, input todousecase.CreateTodoInput) (todousecase.CreateTodoOutput, error) {
	r.inputs = append(r.inputs, input)
	if r.err != nil {
		return todousecase.CreateTodoOutput{}, r.err
	}
	return r.out, nil
}

func setupRouter(upload handler.UploadFileExecutor, todo handler.TodoCreator) *gin.Engine {
	r := gin.New()
	r.Use(gin.Recovery())

	r.GET("/healthz", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "ok"})
	})

	api := r.Group("/api/v1")
	handler.NewUploadHandler(upload).Register(api)
	handler.NewTodoHandler(todo).Register(api)

	return r
}

func TestIntegrationUploadAndCreateTodo(t *testing.T) {
	gin.SetMode(gin.TestMode)

	uploadStub := &recordingUploadUseCase{
		out: fileusecase.UploadFileOutput{FileID: "file-123"},
	}

	now := time.Date(2025, 3, 4, 5, 6, 7, 0, time.UTC)
	todoStub := &recordingTodoUseCase{
		out: todousecase.CreateTodoOutput{Todo: domain.TodoItem{
			ID:          "todo-1",
			Description: "Integration test",
			DueDate:     now,
			FileID:      "file-123",
			CreatedAt:   now,
			UpdatedAt:   now,
		}},
	}

	r := setupRouter(uploadStub, todoStub)

	// Upload file request
	uploadBody := &bytes.Buffer{}
	writer := multipart.NewWriter(uploadBody)
	part, err := writer.CreateFormFile("file", "todo.txt")
	require.NoError(t, err)
	_, err = part.Write([]byte("hello world"))
	require.NoError(t, err)
	require.NoError(t, writer.Close())

	uploadReq := httptest.NewRequest(http.MethodPost, "/api/v1/upload", uploadBody)
	uploadReq.Header.Set("Content-Type", writer.FormDataContentType())

	uploadRecorder := httptest.NewRecorder()
	r.ServeHTTP(uploadRecorder, uploadReq)

	require.Equal(t, http.StatusCreated, uploadRecorder.Code)
	require.Contains(t, uploadRecorder.Body.String(), "file-123")
	require.Len(t, uploadStub.inputs, 1)
	require.Equal(t, "todo.txt", uploadStub.inputs[0].ObjectName)

	// Create todo request
	payload := map[string]any{
		"description": "Integration test",
		"dueDate":     now.Format(time.RFC3339),
		"fileId":      "file-123",
	}
	body, err := json.Marshal(payload)
	require.NoError(t, err)

	todoReq := httptest.NewRequest(http.MethodPost, "/api/v1/todo", bytes.NewReader(body))
	todoReq.Header.Set("Content-Type", "application/json")

	todoRecorder := httptest.NewRecorder()
	r.ServeHTTP(todoRecorder, todoReq)

	require.Equal(t, http.StatusCreated, todoRecorder.Code)
	require.Contains(t, todoRecorder.Body.String(), "Integration test")
	require.Len(t, todoStub.inputs, 1)
	require.Equal(t, "Integration test", todoStub.inputs[0].Description)
	require.Equal(t, "file-123", todoStub.inputs[0].FileID)
}
