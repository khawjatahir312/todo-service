package storage

import (
	"bytes"
	"context"
	"errors"
	"io"
	"testing"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/s3"
	"go.uber.org/mock/gomock"

	"github.com/stretchr/testify/require"
	"github.com/todo-service/internal/domain"
	"github.com/todo-service/internal/infrastructure/storage/mocks"
)

func TestS3StorageUploadSuccess(t *testing.T) {
	t.Parallel()

	ctrl := gomock.NewController(t)
	t.Cleanup(ctrl.Finish)

	client := mocks.NewMockS3Client(ctrl)

	storage, err := NewS3Storage(client, "bucket", int64(10*1024*1024), []string{"image/png"})
	require.NoError(t, err)

	payload := []byte("test-content")
	metadata := domain.FileMetadata{Size: int64(len(payload)), ContentType: "image/png"}

	client.EXPECT().PutObject(gomock.Any(), gomock.AssignableToTypeOf(&s3.PutObjectInput{}), gomock.Any()).DoAndReturn(
		func(_ context.Context, input *s3.PutObjectInput, _ ...func(*s3.Options)) (*s3.PutObjectOutput, error) {
			require.Equal(t, "bucket", aws.ToString(input.Bucket))
			require.NotEmpty(t, aws.ToString(input.Key))
			require.Equal(t, "image/png", aws.ToString(input.ContentType))
			require.Equal(t, metadata.Size, aws.ToInt64(input.ContentLength))

			got, err := io.ReadAll(input.Body)
			require.NoError(t, err)
			require.Equal(t, payload, got)

			return &s3.PutObjectOutput{}, nil
		},
	)

	key, err := storage.Upload(context.Background(), "", bytes.NewReader(payload), metadata)
	require.NoError(t, err)
	require.NotEmpty(t, key)
}

func TestS3StorageUploadTooLarge(t *testing.T) {
	t.Parallel()

	ctrl := gomock.NewController(t)
	t.Cleanup(ctrl.Finish)

	client := mocks.NewMockS3Client(ctrl)

	storage, err := NewS3Storage(client, "bucket", 10, []string{"image/png"})
	require.NoError(t, err)

	_, err = storage.Upload(context.Background(), "", bytes.NewReader(make([]byte, 11)), domain.FileMetadata{Size: 11, ContentType: "image/png"})
	require.ErrorIs(t, err, domain.ErrFileTooLarge)
}

func TestS3StorageUploadUnsupportedType(t *testing.T) {
	t.Parallel()

	ctrl := gomock.NewController(t)
	t.Cleanup(ctrl.Finish)

	client := mocks.NewMockS3Client(ctrl)

	storage, err := NewS3Storage(client, "bucket", 10, []string{"image/png"})
	require.NoError(t, err)

	_, err = storage.Upload(context.Background(), "", bytes.NewReader([]byte("content")), domain.FileMetadata{Size: 7, ContentType: "text/plain"})
	require.ErrorIs(t, err, domain.ErrUnsupportedMediaType)
}

func TestS3StorageUploadMissingContentType(t *testing.T) {
	t.Parallel()

	ctrl := gomock.NewController(t)
	t.Cleanup(ctrl.Finish)

	client := mocks.NewMockS3Client(ctrl)

	storage, err := NewS3Storage(client, "bucket", 10, []string{"image/png"})
	require.NoError(t, err)

	_, err = storage.Upload(context.Background(), "", bytes.NewReader([]byte("content")), domain.FileMetadata{Size: 7})
	require.ErrorIs(t, err, domain.ErrFileValidation)
}

func TestS3StorageUploadPropagatesError(t *testing.T) {
	t.Parallel()

	ctrl := gomock.NewController(t)
	t.Cleanup(ctrl.Finish)

	client := mocks.NewMockS3Client(ctrl)

	storage, err := NewS3Storage(client, "bucket", 10, []string{"image/png"})
	require.NoError(t, err)

	uploadErr := errors.New("s3 down")

	client.EXPECT().PutObject(gomock.Any(), gomock.AssignableToTypeOf(&s3.PutObjectInput{}), gomock.Any()).Return(nil, uploadErr)

	_, err = storage.Upload(context.Background(), "file-name", bytes.NewReader([]byte("content")), domain.FileMetadata{Size: 7, ContentType: "image/png"})
	require.Error(t, err)
	require.ErrorContains(t, err, "put object")
	require.ErrorIs(t, err, uploadErr)
}

func TestNewS3StorageValidation(t *testing.T) {
	t.Parallel()

	ctrl := gomock.NewController(t)
	t.Cleanup(ctrl.Finish)

	client := mocks.NewMockS3Client(ctrl)

	_, err := NewS3Storage(nil, "bucket", 0, nil)
	require.Error(t, err)

	_, err = NewS3Storage(client, "", 0, nil)
	require.Error(t, err)
}

type benchmarkS3Client struct{}

func (benchmarkS3Client) PutObject(ctx context.Context, params *s3.PutObjectInput, optFns ...func(*s3.Options)) (*s3.PutObjectOutput, error) {
	if params.Body != nil {
		_, _ = io.Copy(io.Discard, params.Body)
	}
	return &s3.PutObjectOutput{}, nil
}

func BenchmarkS3StorageUpload(b *testing.B) {
	client := benchmarkS3Client{}
	storage, err := NewS3Storage(client, "bucket", int64(10*1024*1024), []string{"image/png"})
	if err != nil {
		b.Fatalf("new storage: %v", err)
	}

	payload := bytes.Repeat([]byte("a"), 1024)
	metadata := domain.FileMetadata{Size: int64(len(payload)), ContentType: "image/png"}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		reader := bytes.NewReader(payload)
		if _, err := storage.Upload(context.Background(), "", reader, metadata); err != nil {
			b.Fatalf("upload: %v", err)
		}
	}
}
