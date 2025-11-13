package file

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
	"go.uber.org/mock/gomock"

	"github.com/todo-service/internal/domain"
	"github.com/todo-service/internal/usecase/mocks"
)

func TestNewUploadFileUseCaseValidation(t *testing.T) {
	t.Parallel()

	uc, err := NewUploadFileUseCase(nil)
	require.Error(t, err)
	require.Nil(t, uc)
}

func TestUploadFileUseCaseExecuteSuccess(t *testing.T) {
	t.Parallel()

	ctrl := gomock.NewController(t)
	t.Cleanup(ctrl.Finish)

	storage := mocks.NewMockFileStorage(ctrl)

	uc, err := NewUploadFileUseCase(storage)
	require.NoError(t, err)

	input := UploadFileInput{
		ObjectName:  "todo.txt",
		Reader:      strings.NewReader("hello"),
		Size:        5,
		ContentType: "text/plain",
	}

	storage.EXPECT().Upload(gomock.Any(), "todo.txt", gomock.Any(), domain.FileMetadata{Size: 5, ContentType: "text/plain"}).Return("file-id", nil)

	out, err := uc.Execute(context.Background(), input)
	require.NoError(t, err)
	require.Equal(t, "file-id", out.FileID)
}

func TestUploadFileUseCaseExecuteValidatesInput(t *testing.T) {
	t.Parallel()

	ctrl := gomock.NewController(t)
	t.Cleanup(ctrl.Finish)

	storage := mocks.NewMockFileStorage(ctrl)

	uc, err := NewUploadFileUseCase(storage)
	require.NoError(t, err)

	_, err = uc.Execute(context.Background(), UploadFileInput{})
	require.Error(t, err)

	_, err = uc.Execute(context.Background(), UploadFileInput{Reader: strings.NewReader("data")})
	require.Error(t, err)
}

func TestUploadFileUseCaseExecutePropagatesError(t *testing.T) {
	t.Parallel()

	ctrl := gomock.NewController(t)
	t.Cleanup(ctrl.Finish)

	storage := mocks.NewMockFileStorage(ctrl)

	uc, err := NewUploadFileUseCase(storage)
	require.NoError(t, err)

	storage.EXPECT().Upload(gomock.Any(), "", gomock.Any(), domain.FileMetadata{Size: 5, ContentType: "text/plain"}).Return("", errors.New("upload failed"))

	_, err = uc.Execute(context.Background(), UploadFileInput{Reader: strings.NewReader("hello"), Size: 5, ContentType: "text/plain"})
	require.Error(t, err)
}
