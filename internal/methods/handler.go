package methods

import (
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/opinedajr/stats-central-api/internal/shared/api"
	"github.com/opinedajr/stats-central-api/internal/shared/logger"
)

type Handler struct {
	service Service
	logger  logger.Logger
}

func NewHandler(service Service, logger logger.Logger) *Handler {
	return &Handler{
		service: service,
		logger:  logger,
	}
}

func (h *Handler) List(c *gin.Context) {
	ctx := c.Request.Context()

	var input ListMethodsInput
	if err := c.ShouldBindQuery(&input); err != nil {
		h.logger.Error(ctx, "invalid query params", "error", err)
		c.JSON(http.StatusBadRequest, api.Response[struct{}]{
			Error: &api.APIError{
				Code:    "VALIDATION_ERROR",
				Message: "Invalid query parameters",
			},
		})
		return
	}

	outputs, err := h.service.ListMethods(ctx, input)
	if err != nil {
		h.handleError(c, err)
		return
	}

	c.JSON(http.StatusOK, ListMethodsResponse{
		Data: outputs,
	})
}

func (h *Handler) Apply(c *gin.Context) {
	defer func() { _ = c.Request.Body.Close() }()
	ctx := c.Request.Context()

	var input ApplyMethodsInput
	if err := c.ShouldBindJSON(&input); err != nil {
		h.logger.Error(ctx, "invalid request body", "error", err)
		c.JSON(http.StatusBadRequest, api.Response[struct{}]{
			Error: &api.APIError{
				Code:    "VALIDATION_ERROR",
				Message: "Invalid request body",
			},
		})
		return
	}

	selected, err := h.service.ApplyMethods(ctx, input)
	if err != nil {
		h.handleError(c, err)
		return
	}

	c.JSON(http.StatusOK, api.Response[[]*SelectedMatchOutput]{
		Data: selected,
	})
}

func (h *Handler) handleError(c *gin.Context, err error) {
	ctx := c.Request.Context()

	switch {
	case errors.Is(err, ErrInvalidMethodType):
		c.JSON(http.StatusBadRequest, api.Response[struct{}]{
			Error: &api.APIError{
				Code:    "VALIDATION_ERROR",
				Message: "invalid method type",
				Details: map[string][]string{
					"type": {"must be one of: pre-live, live"},
				},
			},
		})
	case errors.Is(err, ErrMethodNotFound):
		c.JSON(http.StatusNotFound, api.Response[struct{}]{
			Error: &api.APIError{
				Code:    "METHOD_NOT_FOUND",
				Message: "method not found",
			},
		})
	case errors.Is(err, ErrDatabaseError):
		h.logger.Error(ctx, "database error", "error", err)
		c.JSON(http.StatusInternalServerError, api.Response[struct{}]{
			Error: &api.APIError{
				Code:    "DATABASE_ERROR",
				Message: "database error",
			},
		})
	default:
		h.logger.Error(ctx, "unexpected error", "error", err)
		c.JSON(http.StatusInternalServerError, api.Response[struct{}]{
			Error: &api.APIError{
				Code:    "INTERNAL_ERROR",
				Message: "An unexpected error occurred",
			},
		})
	}
}

func (h *Handler) MethodNotAllowed(c *gin.Context) {
	c.JSON(http.StatusMethodNotAllowed, api.Response[struct{}]{
		Error: &api.APIError{
			Code:    "METHOD_NOT_ALLOWED",
			Message: "method not allowed",
		},
	})
}
