package methods

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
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
	selected  []*SelectedMatchOutput
	list      []*MethodOutput
	err       error
	listInput *ListMethodsInput
}

func (m *mockService) ApplyMethods(ctx context.Context, input ApplyMethodsInput) ([]*SelectedMatchOutput, error) {
	if m.err != nil {
		return nil, m.err
	}
	return m.selected, nil
}

func (m *mockService) ListMethods(ctx context.Context, input ListMethodsInput) ([]*MethodOutput, error) {
	inputCopy := input
	m.listInput = &inputCopy
	if m.err != nil {
		return nil, m.err
	}
	return m.list, nil
}

func setupTestRouter(handler *Handler) *gin.Engine {
	gin.SetMode(gin.TestMode)
	router := gin.New()
	router.GET("/v1/methods", handler.List)
	router.POST("/v1/methods", handler.MethodNotAllowed)
	router.PUT("/v1/methods", handler.MethodNotAllowed)
	router.DELETE("/v1/methods", handler.MethodNotAllowed)
	router.PATCH("/v1/methods", handler.MethodNotAllowed)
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

func TestHandler_List(t *testing.T) {
	t.Run("returns 200 with methods in data", func(t *testing.T) {
		is := assert.New(t)
		must := require.New(t)

		list := []*MethodOutput{{
			ID:        1,
			Type:      "pre-live",
			Name:      "BTTS baixo",
			AlertChat: "chat-2",
		}}
		handler := NewHandler(&mockService{list: list}, logger.NewLogger("info"))
		router := setupTestRouter(handler)

		req, _ := http.NewRequest("GET", "/v1/methods", nil)
		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)

		is.Equal(http.StatusOK, w.Code)

		var response ListMethodsResponse
		err := json.Unmarshal(w.Body.Bytes(), &response)
		must.NoError(err)

		is.Len(response.Data, 1)
		is.Equal(uint(1), response.Data[0].ID)
		is.Equal("pre-live", response.Data[0].Type)
		is.Equal("BTTS baixo", response.Data[0].Name)
		is.Equal("chat-2", response.Data[0].AlertChat)
	})

	t.Run("binds the type query param to the service input", func(t *testing.T) {
		is := assert.New(t)
		must := require.New(t)

		service := &mockService{list: []*MethodOutput{}}
		handler := NewHandler(service, logger.NewLogger("info"))
		router := setupTestRouter(handler)

		req, _ := http.NewRequest("GET", "/v1/methods?type=live", nil)
		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)

		must.Equal(http.StatusOK, w.Code)
		must.NotNil(service.listInput)
		is.Equal("live", service.listInput.Type)
	})

	t.Run("returns 200 with empty data array when there are no methods", func(t *testing.T) {
		is := assert.New(t)
		must := require.New(t)

		handler := NewHandler(&mockService{list: []*MethodOutput{}}, logger.NewLogger("info"))
		router := setupTestRouter(handler)

		req, _ := http.NewRequest("GET", "/v1/methods", nil)
		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)

		must.Equal(http.StatusOK, w.Code)
		is.Equal(`{"data":[]}`, w.Body.String())
	})

	t.Run("returns 400 with details for invalid type", func(t *testing.T) {
		is := assert.New(t)
		must := require.New(t)

		handler := NewHandler(&mockService{err: ErrInvalidMethodType}, logger.NewLogger("info"))
		router := setupTestRouter(handler)

		req, _ := http.NewRequest("GET", "/v1/methods?type=post-live", nil)
		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)

		is.Equal(http.StatusBadRequest, w.Code)

		var response api.Response[struct{}]
		err := json.Unmarshal(w.Body.Bytes(), &response)
		must.NoError(err)

		must.NotNil(response.Error)
		is.Equal("VALIDATION_ERROR", response.Error.Code)
		is.Contains(response.Error.Details, "type")
	})

	t.Run("returns 500 on database error", func(t *testing.T) {
		is := assert.New(t)
		must := require.New(t)

		handler := NewHandler(&mockService{err: ErrDatabaseError}, logger.NewLogger("info"))
		router := setupTestRouter(handler)

		req, _ := http.NewRequest("GET", "/v1/methods", nil)
		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)

		is.Equal(http.StatusInternalServerError, w.Code)

		var response api.Response[struct{}]
		err := json.Unmarshal(w.Body.Bytes(), &response)
		must.NoError(err)

		is.NotNil(response.Error)
		is.Equal("DATABASE_ERROR", response.Error.Code)
	})

	t.Run("returns 500 INTERNAL_ERROR on unexpected error", func(t *testing.T) {
		is := assert.New(t)
		must := require.New(t)

		handler := NewHandler(&mockService{err: errors.New("boom")}, logger.NewLogger("info"))
		router := setupTestRouter(handler)

		req, _ := http.NewRequest("GET", "/v1/methods", nil)
		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)

		is.Equal(http.StatusInternalServerError, w.Code)

		var response api.Response[struct{}]
		err := json.Unmarshal(w.Body.Bytes(), &response)
		must.NoError(err)

		is.NotNil(response.Error)
		is.Equal("INTERNAL_ERROR", response.Error.Code)
	})
}

func TestHandler_MethodNotAllowed(t *testing.T) {
	t.Run("returns 405 with METHOD_NOT_ALLOWED", func(t *testing.T) {
		is := assert.New(t)
		must := require.New(t)

		handler := NewHandler(&mockService{}, logger.NewLogger("info"))
		router := setupTestRouter(handler)

		req, _ := http.NewRequest("POST", "/v1/methods", nil)
		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)

		is.Equal(http.StatusMethodNotAllowed, w.Code)

		var response api.Response[struct{}]
		err := json.Unmarshal(w.Body.Bytes(), &response)
		must.NoError(err)

		is.NotNil(response.Error)
		is.Equal("METHOD_NOT_ALLOWED", response.Error.Code)
	})
}
