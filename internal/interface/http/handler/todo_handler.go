package handler

import (
	"context"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"

	todousecase "github.com/todo-service/internal/usecase/todo"
)

type TodoCreator interface {
	Execute(ctx context.Context, input todousecase.CreateTodoInput) (todousecase.CreateTodoOutput, error)
}

type TodoHandler struct {
	useCase TodoCreator
}

func NewTodoHandler(useCase TodoCreator) *TodoHandler {
	return &TodoHandler{useCase: useCase}
}

func (h *TodoHandler) Register(r gin.IRoutes) {
	r.POST("/todo", h.create)
}

type createTodoRequest struct {
	Description string    `json:"description" binding:"required,min=1,max=255"`
	DueDate     time.Time `json:"dueDate" binding:"required"`
	FileID      *string   `json:"fileId"`
}

func (h *TodoHandler) create(c *gin.Context) {
	var req createTodoRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		respondError(c, http.StatusBadRequest, err)
		return
	}

	fileID := ""
	if req.FileID != nil {
		fileID = *req.FileID
	}

	out, err := h.useCase.Execute(c.Request.Context(), todousecase.CreateTodoInput{
		Description: req.Description,
		DueDate:     req.DueDate,
		FileID:      fileID,
	})
	if err != nil {
		respondError(c, http.StatusInternalServerError, err)
		return
	}

	respondJSON(c, http.StatusCreated, out.Todo)
}
