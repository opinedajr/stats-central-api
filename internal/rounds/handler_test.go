package rounds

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
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

type MockServiceForHandler struct {
	mock.Mock
}

func (m *MockServiceForHandler) ImportRound(ctx context.Context, input ImportRoundInput) (*ImportRoundOutput, error) {
	args := m.Called(ctx, input)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*ImportRoundOutput), args.Error(1)
}

func (m *MockServiceForHandler) UpdateRound(ctx context.Context, input UpdateRoundInput) (*UpdateRoundOutput, error) {
	args := m.Called(ctx, input)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*UpdateRoundOutput), args.Error(1)
}

func newTestHandler(service Service) *Handler {
	return NewHandler(service, logger.NewLogger("error"))
}

func performRequest(handler *Handler, method string, path string, body any) *httptest.ResponseRecorder {
	gin.SetMode(gin.TestMode)
	router := gin.New()

	if method == http.MethodPost {
		router.POST(path, handler.Import)
	} else {
		router.PUT(path, handler.Update)
	}

	var buf *bytes.Buffer
	if body != nil {
		data, _ := json.Marshal(body)
		buf = bytes.NewBuffer(data)
	} else {
		buf = bytes.NewBuffer(nil)
	}

	recorder := httptest.NewRecorder()
	req := httptest.NewRequest(method, path, buf)
	req.Header.Set("Content-Type", "application/json")
	router.ServeHTTP(recorder, req)

	return recorder
}

func TestHandler_Import(t *testing.T) {
	t.Run("returns created with output on success", func(t *testing.T) {
		is := assert.New(t)
		must := require.New(t)

		service := new(MockServiceForHandler)
		service.On("ImportRound", mock.Anything, ImportRoundInput{TournamentID: 7, Round: 17}).
			Return(&ImportRoundOutput{TournamentID: 7, Round: 17, ImportedMatches: 2}, nil)

		recorder := performRequest(newTestHandler(service), http.MethodPost, "/v1/rounds", map[string]any{
			"tournament_id": 7,
			"round":         17,
		})

		is.Equal(http.StatusCreated, recorder.Code)

		var response api.Response[*ImportRoundOutput]
		must.NoError(json.Unmarshal(recorder.Body.Bytes(), &response))
		must.NotNil(response.Data)
		is.Equal(2, response.Data.ImportedMatches)
	})

	t.Run("returns bad request on invalid body", func(t *testing.T) {
		is := assert.New(t)

		recorder := performRequest(newTestHandler(new(MockServiceForHandler)), http.MethodPost, "/v1/rounds", map[string]any{
			"tournament_id": 0,
		})

		is.Equal(http.StatusBadRequest, recorder.Code)
	})

	t.Run("returns not found when tournament does not exist", func(t *testing.T) {
		is := assert.New(t)

		service := new(MockServiceForHandler)
		service.On("ImportRound", mock.Anything, ImportRoundInput{TournamentID: 99, Round: 17}).
			Return(nil, ErrTournamentMissingProvider)

		recorder := performRequest(newTestHandler(service), http.MethodPost, "/v1/rounds", map[string]any{
			"tournament_id": 99,
			"round":         17,
		})

		is.Equal(http.StatusBadRequest, recorder.Code)
	})
}

func TestHandler_Update(t *testing.T) {
	t.Run("returns ok with output on success", func(t *testing.T) {
		is := assert.New(t)
		must := require.New(t)

		service := new(MockServiceForHandler)
		service.On("UpdateRound", mock.Anything, UpdateRoundInput{TournamentID: 7}).
			Return(&UpdateRoundOutput{TournamentID: 7, UpdatedMatches: 3}, nil)

		recorder := performRequest(newTestHandler(service), http.MethodPut, "/v1/rounds/update", map[string]any{
			"tournament_id": 7,
		})

		is.Equal(http.StatusOK, recorder.Code)

		var response api.Response[*UpdateRoundOutput]
		must.NoError(json.Unmarshal(recorder.Body.Bytes(), &response))
		must.NotNil(response.Data)
		is.Equal(3, response.Data.UpdatedMatches)
	})

	t.Run("returns bad request when no matches available", func(t *testing.T) {
		is := assert.New(t)

		service := new(MockServiceForHandler)
		service.On("UpdateRound", mock.Anything, UpdateRoundInput{TournamentID: 7}).
			Return(nil, ErrNoMatchesAvailable)

		recorder := performRequest(newTestHandler(service), http.MethodPut, "/v1/rounds/update", map[string]any{
			"tournament_id": 7,
		})

		is.Equal(http.StatusBadRequest, recorder.Code)
	})

	t.Run("returns bad request on invalid body", func(t *testing.T) {
		is := assert.New(t)

		recorder := performRequest(newTestHandler(new(MockServiceForHandler)), http.MethodPut, "/v1/rounds/update", map[string]any{})

		is.Equal(http.StatusBadRequest, recorder.Code)
	})
}
