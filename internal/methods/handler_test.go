package methods

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/opinedajr/stats-central-api/internal/shared/api"
	"github.com/opinedajr/stats-central-api/internal/shared/logger"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type mockService struct {
	selected []*SelectedMatchOutput
	err      error
}

func (m *mockService) ApplyMethods(ctx context.Context, input ApplyMethodsInput) ([]*SelectedMatchOutput, error) {
	if m.err != nil {
		return nil, m.err
	}
	return m.selected, nil
}

func setupTestRouter(handler *Handler) *gin.Engine {
	gin.SetMode(gin.TestMode)
	router := gin.New()
	router.POST("/v1/methods/apply", handler.Apply)
	return router
}

func TestHandler_Apply(t *testing.T) {
	t.Run("returns 200 with selected matches on success", func(t *testing.T) {
		is := assert.New(t)
		must := require.New(t)

		selected := []*SelectedMatchOutput{{
			MatchID:      77,
			TournamentID: 8,
			Season:       "2024",
			Round:        12,
			HomeTeamID:   100,
			AwayTeamID:   200,
			Score:        0.9,
			RoboJogos:    []RoboJogoOutput{},
		}}
		handler := NewHandler(&mockService{selected: selected}, logger.NewLogger("info"))
		router := setupTestRouter(handler)

		body := `{"method_id": 1, "tournament_id": 8, "season": "2024", "round": 12}`
		req, _ := http.NewRequest("POST", "/v1/methods/apply", bytes.NewBufferString(body))
		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)

		is.Equal(http.StatusOK, w.Code)

		var response api.Response[[]*SelectedMatchOutput]
		err := json.Unmarshal(w.Body.Bytes(), &response)
		must.NoError(err)

		is.NotNil(response.Data)
		is.Len(response.Data, 1)
		is.Equal(uint(77), response.Data[0].MatchID)
		is.Equal(0.9, response.Data[0].Score)
	})

	t.Run("returns 400 for invalid request body", func(t *testing.T) {
		is := assert.New(t)
		must := require.New(t)

		handler := NewHandler(&mockService{}, logger.NewLogger("info"))
		router := setupTestRouter(handler)

		req, _ := http.NewRequest("POST", "/v1/methods/apply", bytes.NewBufferString(`{"tournament_id": 8}`))
		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)

		is.Equal(http.StatusBadRequest, w.Code)

		var response api.Response[struct{}]
		err := json.Unmarshal(w.Body.Bytes(), &response)
		must.NoError(err)

		is.NotNil(response.Error)
		is.Equal("VALIDATION_ERROR", response.Error.Code)
	})

	t.Run("returns 404 when method does not exist", func(t *testing.T) {
		is := assert.New(t)
		must := require.New(t)

		handler := NewHandler(&mockService{err: ErrMethodNotFound}, logger.NewLogger("info"))
		router := setupTestRouter(handler)

		body := `{"method_id": 99, "tournament_id": 8, "season": "2024", "round": 12}`
		req, _ := http.NewRequest("POST", "/v1/methods/apply", bytes.NewBufferString(body))
		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)

		is.Equal(http.StatusNotFound, w.Code)

		var response api.Response[struct{}]
		err := json.Unmarshal(w.Body.Bytes(), &response)
		must.NoError(err)

		is.NotNil(response.Error)
		is.Equal("METHOD_NOT_FOUND", response.Error.Code)
	})

	t.Run("returns 500 on database error", func(t *testing.T) {
		is := assert.New(t)
		must := require.New(t)

		handler := NewHandler(&mockService{err: ErrDatabaseError}, logger.NewLogger("info"))
		router := setupTestRouter(handler)

		body := `{"method_id": 1, "tournament_id": 8, "season": "2024", "round": 12}`
		req, _ := http.NewRequest("POST", "/v1/methods/apply", bytes.NewBufferString(body))
		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)

		is.Equal(http.StatusInternalServerError, w.Code)

		var response api.Response[struct{}]
		err := json.Unmarshal(w.Body.Bytes(), &response)
		must.NoError(err)

		is.NotNil(response.Error)
		is.Equal("DATABASE_ERROR", response.Error.Code)
	})
}
