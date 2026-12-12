package rounds

import (
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"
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
