package handler

import (
	"context"
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/todo-service/internal/domain"
	fileusecase "github.com/todo-service/internal/usecase/file"
)

type UploadFileExecutor interface {
	Execute(ctx context.Context, input fileusecase.UploadFileInput) (fileusecase.UploadFileOutput, error)
}

type UploadHandler struct {
	useCase UploadFileExecutor
}

func NewUploadHandler(useCase UploadFileExecutor) *UploadHandler {
	return &UploadHandler{useCase: useCase}
}

func (h *UploadHandler) Register(r gin.IRoutes) {
	r.POST("/upload", h.upload)
}

func (h *UploadHandler) upload(c *gin.Context) {
	fileHeader, err := c.FormFile("file")
	if err != nil {
		respondError(c, http.StatusBadRequest, err)
		return
	}

	uploadedFile, err := fileHeader.Open()
	if err != nil {
		respondError(c, http.StatusInternalServerError, err)
		return
	}
	defer uploadedFile.Close()

	input := fileusecase.UploadFileInput{
		ObjectName:  fileHeader.Filename,
		Reader:      uploadedFile,
		Size:        fileHeader.Size,
		ContentType: fileHeader.Header.Get("Content-Type"),
	}

	out, err := h.useCase.Execute(c.Request.Context(), input)
	if err != nil {
		switch err {
		case domain.ErrFileTooLarge:
			respondError(c, http.StatusRequestEntityTooLarge, err)
			return
		case domain.ErrUnsupportedMediaType:
			respondError(c, http.StatusUnsupportedMediaType, err)
			return
		case domain.ErrFileValidation:
			respondError(c, http.StatusBadRequest, err)
			return
		}
		respondError(c, http.StatusInternalServerError, err)
		return
	}

	respondJSON(c, http.StatusCreated, gin.H{"fileId": out.FileID})
}
