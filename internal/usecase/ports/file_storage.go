package ports

import (
	"context"
	"io"

	"github.com/todo-service/internal/domain"
)

//go:generate go run go.uber.org/mock/mockgen -destination=../mocks/mock_file_storage.go -package=mocks github.com/todo-service/internal/usecase/ports FileStorage

type FileStorage interface {
	Upload(ctx context.Context, objectName string, data io.Reader, metadata domain.FileMetadata) (string, error)
}
