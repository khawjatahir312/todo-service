package handler

import (
	"bytes"
	"context"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"

	"github.com/todo-service/internal/domain"
	fileusecase "github.com/todo-service/internal/usecase/file"
)

type fakeUploadUseCase struct {
	out fileusecase.UploadFileOutput
	err error
}

func (f *fakeUploadUseCase) Execute(ctx context.Context, input fileusecase.UploadFileInput) (fileusecase.UploadFileOutput, error) {
	return f.out, f.err
}

func TestUploadHandlerSuccess(t *testing.T) {
	gin.SetMode(gin.TestMode)

	body := &bytes.Buffer{}
	writer := multipart.NewWriter(body)
	part, err := writer.CreateFormFile("file", "test.txt")
	require.NoError(t, err)
	_, err = part.Write([]byte("hello"))
	require.NoError(t, err)
	require.NoError(t, writer.Close())

	req := httptest.NewRequest(http.MethodPost, "/upload", body)
	req.Header.Set("Content-Type", writer.FormDataContentType())

	recorder := httptest.NewRecorder()
	r := gin.New()

	h := NewUploadHandler(&fakeUploadUseCase{out: fileusecase.UploadFileOutput{FileID: "file-1"}})
	h.Register(r)

	r.ServeHTTP(recorder, req)

	require.Equal(t, http.StatusCreated, recorder.Code)
	require.Contains(t, recorder.Body.String(), "file-1")
}

func TestUploadHandlerValidationError(t *testing.T) {
	gin.SetMode(gin.TestMode)

	req := httptest.NewRequest(http.MethodPost, "/upload", bytes.NewBuffer(nil))
	recorder := httptest.NewRecorder()

	r := gin.New()
	h := NewUploadHandler(&fakeUploadUseCase{})
	h.Register(r)

	r.ServeHTTP(recorder, req)

	require.Equal(t, http.StatusBadRequest, recorder.Code)
}

func TestUploadHandlerDomainErrors(t *testing.T) {
	gin.SetMode(gin.TestMode)

	body := &bytes.Buffer{}
	writer := multipart.NewWriter(body)
	part, err := writer.CreateFormFile("file", "test.txt")
	require.NoError(t, err)
	_, err = part.Write([]byte("hello"))
	require.NoError(t, err)
	require.NoError(t, writer.Close())

	req := httptest.NewRequest(http.MethodPost, "/upload", body)
	req.Header.Set("Content-Type", writer.FormDataContentType())

	tests := []struct {
		name     string
		err      error
		expected int
	}{
		{"too large", domain.ErrFileTooLarge, http.StatusRequestEntityTooLarge},
		{"unsupported", domain.ErrUnsupportedMediaType, http.StatusUnsupportedMediaType},
		{"validation", domain.ErrFileValidation, http.StatusBadRequest},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			recorder := httptest.NewRecorder()
			r := gin.New()

			h := NewUploadHandler(&fakeUploadUseCase{err: tt.err})
			h.Register(r)

			r.ServeHTTP(recorder, req)

			require.Equal(t, tt.expected, recorder.Code)
		})
	}
}
