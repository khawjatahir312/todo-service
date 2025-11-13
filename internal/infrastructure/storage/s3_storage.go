package storage

import (
	"context"
	"fmt"
	"io"
	"strings"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/s3"
	"github.com/google/uuid"

	"github.com/todo-service/internal/domain"
)

//go:generate go run go.uber.org/mock/mockgen -destination=./mocks/s3_client_mock.go -package=mocks github.com/todo-service/internal/infrastructure/storage S3Client

type S3Client interface {
	PutObject(ctx context.Context, params *s3.PutObjectInput, optFns ...func(*s3.Options)) (*s3.PutObjectOutput, error)
}

type S3Storage struct {
	client       S3Client
	bucket       string
	maxSize      int64
	allowedTypes map[string]struct{}
}

func NewS3Storage(client S3Client, bucket string, maxSize int64, allowedTypes []string) (*S3Storage, error) {
	if client == nil {
		return nil, fmt.Errorf("s3 client is required")
	}
	if strings.TrimSpace(bucket) == "" {
		return nil, fmt.Errorf("bucket name is required")
	}

	allowed := make(map[string]struct{}, len(allowedTypes))
	for _, t := range allowedTypes {
		if v := strings.TrimSpace(strings.ToLower(t)); v != "" {
			allowed[v] = struct{}{}
		}
	}

	return &S3Storage{
		client:       client,
		bucket:       bucket,
		maxSize:      maxSize,
		allowedTypes: allowed,
	}, nil
}

func (s *S3Storage) Upload(ctx context.Context, objectName string, data io.Reader, metadata domain.FileMetadata) (string, error) {
	if data == nil {
		return "", fmt.Errorf("data reader is required")
	}

	if metadata.Size < 0 {
		return "", fmt.Errorf("invalid file size")
	}

	if s.maxSize > 0 && metadata.Size > s.maxSize {
		return "", domain.ErrFileTooLarge
	}

	if len(s.allowedTypes) > 0 {
		contentType := strings.ToLower(strings.TrimSpace(metadata.ContentType))
		if contentType == "" {
			return "", domain.ErrFileValidation
		}
		if _, ok := s.allowedTypes[contentType]; !ok {
			return "", domain.ErrUnsupportedMediaType
		}
	}

	key := strings.TrimSpace(objectName)
	if key == "" {
		key = uuid.NewString()
	}

	input := &s3.PutObjectInput{
		Bucket: aws.String(s.bucket),
		Key:    aws.String(key),
		Body:   data,
	}

	if metadata.ContentType != "" {
		input.ContentType = aws.String(metadata.ContentType)
	}

	if metadata.Size > 0 {
		input.ContentLength = aws.Int64(metadata.Size)
	}

	if _, err := s.client.PutObject(ctx, input); err != nil {
		return "", fmt.Errorf("put object: %w", err)
	}

	return key, nil
}
