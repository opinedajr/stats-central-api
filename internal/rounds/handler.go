package rounds

import (
	"errors"
	"net/http"
	"reflect"

	"github.com/gin-gonic/gin"
	"github.com/go-playground/validator/v10"
	"github.com/opinedajr/stats-central-api/internal/match"
	"github.com/opinedajr/stats-central-api/internal/shared/api"
	"github.com/opinedajr/stats-central-api/internal/shared/logger"
	"github.com/opinedajr/stats-central-api/internal/tournament"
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

func (h *Handler) Import(c *gin.Context) {
	defer func() { _ = c.Request.Body.Close() }()
	ctx := c.Request.Context()

	var input ImportRoundInput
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

	output, err := h.service.ImportRound(ctx, input)
	if err != nil {
		h.handleError(c, err)
		return
	}

	c.JSON(http.StatusCreated, api.Response[*ImportRoundOutput]{
		Data: output,
	})
}

func (h *Handler) Update(c *gin.Context) {
	defer func() { _ = c.Request.Body.Close() }()
	ctx := c.Request.Context()

	var input UpdateRoundInput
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

	output, err := h.service.UpdateRound(ctx, input)
	if err != nil {
		h.handleError(c, err)
		return
	}

	c.JSON(http.StatusOK, api.Response[*UpdateRoundOutput]{
		Data: output,
	})
}

func (h *Handler) List(c *gin.Context) {
	ctx := c.Request.Context()

	var input ListRoundMatchesInput
	if err := c.ShouldBindQuery(&input); err != nil {
		h.logger.Error(ctx, "invalid query params", "error", err)
		c.JSON(http.StatusBadRequest, api.Response[struct{}]{
			Error: &api.APIError{
				Code:    "VALIDATION_ERROR",
				Message: "Invalid query parameters",
				Details: queryParamDetails(err),
			},
		})
		return
	}

	outputs, err := h.service.ListRoundMatches(ctx, input)
	if err != nil {
		h.handleError(c, err)
		return
	}

	c.JSON(http.StatusOK, ListRoundMatchesResponse{
		Data: outputs,
	})
}

func (h *Handler) MethodNotAllowed(c *gin.Context) {
	c.JSON(http.StatusMethodNotAllowed, api.Response[struct{}]{
		Error: &api.APIError{
			Code:    "METHOD_NOT_ALLOWED",
			Message: "method not allowed",
		},
	})
}

func queryParamDetails(err error) map[string][]string {
	var validationErrors validator.ValidationErrors
	if !errors.As(err, &validationErrors) {
		return nil
	}

	inputType := reflect.TypeOf(ListRoundMatchesInput{})
	details := make(map[string][]string, len(validationErrors))
	for _, fieldError := range validationErrors {
		param := fieldError.Field()
		if structField, ok := inputType.FieldByName(fieldError.Field()); ok {
			if tag := structField.Tag.Get("form"); tag != "" {
				param = tag
			}
		}
		details[param] = append(details[param], validationMessage(fieldError))
	}
	return details
}

func validationMessage(fieldError validator.FieldError) string {
	switch fieldError.Tag() {
	case "required":
		return "is required"
	case "min":
		return "must be at least " + fieldError.Param()
	default:
		return "is invalid"
	}
}

func (h *Handler) handleError(c *gin.Context, err error) {
	ctx := c.Request.Context()

	switch {
	case errors.Is(err, tournament.ErrTournamentNotFound):
		c.JSON(http.StatusNotFound, api.Response[struct{}]{
			Error: &api.APIError{
				Code:    "TOURNAMENT_NOT_FOUND",
				Message: "tournament not found",
			},
		})
	case errors.Is(err, ErrTournamentMissingProvider):
		c.JSON(http.StatusBadRequest, api.Response[struct{}]{
			Error: &api.APIError{
				Code:    "TOURNAMENT_MISSING_PROVIDER",
				Message: "tournament missing provider configuration",
			},
		})
	case errors.Is(err, ErrTournamentSeasonMissing):
		c.JSON(http.StatusBadRequest, api.Response[struct{}]{
			Error: &api.APIError{
				Code:    "TOURNAMENT_SEASON_MISSING",
				Message: "tournament season not set",
			},
		})
	case errors.Is(err, ErrNoMatchesAvailable):
		c.JSON(http.StatusBadRequest, api.Response[struct{}]{
			Error: &api.APIError{
				Code:    "NO_MATCHES_AVAILABLE",
				Message: "no matches available",
			},
		})
	case errors.Is(err, ErrInvalidSeason):
		c.JSON(http.StatusBadRequest, api.Response[struct{}]{
			Error: &api.APIError{
				Code:    "VALIDATION_ERROR",
				Message: "invalid season",
				Details: map[string][]string{
					"season": {"is required"},
				},
			},
		})
	case errors.Is(err, match.ErrDatabaseError):
		h.logger.Error(ctx, "database error", "error", err)
		c.JSON(http.StatusInternalServerError, api.Response[struct{}]{
			Error: &api.APIError{
				Code:    "DATABASE_ERROR",
				Message: "database error",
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
