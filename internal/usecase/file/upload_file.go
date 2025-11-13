package file

import (
	"context"
	"fmt"
	"io"
	"strings"

	"github.com/todo-service/internal/domain"
	"github.com/todo-service/internal/usecase/ports"
)

type UploadFileInput struct {
	ObjectName  string
	Reader      io.Reader
	Size        int64
	ContentType string
}

type UploadFileOutput struct {
	FileID string
}

type UploadFileUseCase struct {
	storage ports.FileStorage
}

func NewUploadFileUseCase(storage ports.FileStorage) (*UploadFileUseCase, error) {
	if storage == nil {
		return nil, fmt.Errorf("storage is required")
	}

	return &UploadFileUseCase{storage: storage}, nil
}

func (uc *UploadFileUseCase) Execute(ctx context.Context, input UploadFileInput) (UploadFileOutput, error) {
	if input.Reader == nil {
		return UploadFileOutput{}, fmt.Errorf("reader is required")
	}

	contentType := strings.TrimSpace(input.ContentType)
	if contentType == "" {
		return UploadFileOutput{}, fmt.Errorf("content type is required")
	}

	metadata := domain.FileMetadata{
		Size:        input.Size,
		ContentType: contentType,
	}

	fileID, err := uc.storage.Upload(ctx, strings.TrimSpace(input.ObjectName), input.Reader, metadata)
	if err != nil {
		return UploadFileOutput{}, err
	}

	return UploadFileOutput{FileID: fileID}, nil
}
