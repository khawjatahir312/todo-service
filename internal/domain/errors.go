package domain

import "errors"

var (
	ErrFileTooLarge         = errors.New("file too large")
	ErrUnsupportedMediaType = errors.New("unsupported media type")
	ErrFileValidation       = errors.New("file validation error")
)
