package rounds

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/opinedajr/stats-central-api/internal/match"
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

func (m *MockServiceForHandler) ListRoundMatches(ctx context.Context, input ListRoundMatchesInput) ([]*RoundMatchOutput, error) {
	args := m.Called(ctx, input)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*RoundMatchOutput), args.Error(1)
}

func newTestHandler(service Service) *Handler {
	return NewHandler(service, logger.NewLogger("error"))
}

func performRequest(handler *Handler, method string, path string, body any) *httptest.ResponseRecorder {
	gin.SetMode(gin.TestMode)
	router := gin.New()

	routePath := path
	if idx := strings.Index(path, "?"); idx != -1 {
		routePath = path[:idx]
	}

	switch method {
	case http.MethodPost:
		router.POST(routePath, handler.Import)
	case http.MethodPut:
		router.PUT(routePath, handler.Update)
	case http.MethodDelete:
		router.DELETE(routePath, handler.MethodNotAllowed)
	case http.MethodPatch:
		router.PATCH(routePath, handler.MethodNotAllowed)
	default:
		router.GET(routePath, handler.List)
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

func TestHandler_List(t *testing.T) {
	timestamp := int64(1750000000)
	homeName := "Gremio"
	awayName := "Corinthians"

	t.Run("returns 200 with matches in data", func(t *testing.T) {
		is := assert.New(t)
		must := require.New(t)

		service := new(MockServiceForHandler)
		service.On("ListRoundMatches", mock.Anything, ListRoundMatchesInput{TournamentID: 7, Season: "2026", Round: 17}).
			Return([]*RoundMatchOutput{{
				ID:            1,
				Round:         17,
				Season:        "2026",
				DateTimestamp: &timestamp,
				Status:        "finished",
				HomeTeamID:    130,
				HomeTeamName:  &homeName,
				HomeTeamGoals: 2,
				AwayTeamID:    131,
				AwayTeamName:  &awayName,
				AwayTeamGoals: 1,
			}}, nil)

		recorder := performRequest(newTestHandler(service), http.MethodGet, "/v1/rounds?tournament_id=7&season=2026&round=17", nil)

		is.Equal(http.StatusOK, recorder.Code)

		var response ListRoundMatchesResponse
		err := json.Unmarshal(recorder.Body.Bytes(), &response)
		must.NoError(err)

		must.Len(response.Data, 1)
		is.Equal(uint(1), response.Data[0].ID)
		is.Equal(17, response.Data[0].Round)
		is.Equal("2026", response.Data[0].Season)
		is.Equal(int64(1750000000), *response.Data[0].DateTimestamp)
		is.Equal("finished", response.Data[0].Status)
		is.Equal(uint(130), response.Data[0].HomeTeamID)
		is.Equal("Gremio", *response.Data[0].HomeTeamName)
		is.Equal(2, response.Data[0].HomeTeamGoals)
		is.Equal(uint(131), response.Data[0].AwayTeamID)
		is.Equal("Corinthians", *response.Data[0].AwayTeamName)
		is.Equal(1, response.Data[0].AwayTeamGoals)
	})

	t.Run("returns 400 with per-field details when params are missing", func(t *testing.T) {
		is := assert.New(t)
		must := require.New(t)

		recorder := performRequest(newTestHandler(new(MockServiceForHandler)), http.MethodGet, "/v1/rounds", nil)

		is.Equal(http.StatusBadRequest, recorder.Code)

		var response api.Response[struct{}]
		err := json.Unmarshal(recorder.Body.Bytes(), &response)
		must.NoError(err)

		must.NotNil(response.Error)
		is.Equal("VALIDATION_ERROR", response.Error.Code)
		is.Contains(response.Error.Details, "tournament_id")
		is.Contains(response.Error.Details, "season")
		is.Contains(response.Error.Details, "round")
	})

	t.Run("returns 400 with details for invalid round", func(t *testing.T) {
		is := assert.New(t)
		must := require.New(t)

		recorder := performRequest(newTestHandler(new(MockServiceForHandler)), http.MethodGet, "/v1/rounds?tournament_id=7&season=2026&round=0", nil)

		is.Equal(http.StatusBadRequest, recorder.Code)

		var response api.Response[struct{}]
		err := json.Unmarshal(recorder.Body.Bytes(), &response)
		must.NoError(err)

		must.NotNil(response.Error)
		is.Equal("VALIDATION_ERROR", response.Error.Code)
		is.Contains(response.Error.Details, "round")
		is.NotContains(response.Error.Details, "tournament_id")
		is.NotContains(response.Error.Details, "season")
	})

	t.Run("returns 400 with details when season is blank after trim", func(t *testing.T) {
		is := assert.New(t)
		must := require.New(t)

		service := new(MockServiceForHandler)
		service.On("ListRoundMatches", mock.Anything, ListRoundMatchesInput{TournamentID: 7, Season: "   ", Round: 17}).
			Return(nil, ErrInvalidSeason)

		recorder := performRequest(newTestHandler(service), http.MethodGet, "/v1/rounds?tournament_id=7&season=%20%20%20&round=17", nil)

		is.Equal(http.StatusBadRequest, recorder.Code)

		var response api.Response[struct{}]
		err := json.Unmarshal(recorder.Body.Bytes(), &response)
		must.NoError(err)

		must.NotNil(response.Error)
		is.Equal("VALIDATION_ERROR", response.Error.Code)
		is.Contains(response.Error.Details, "season")
	})

	t.Run("returns 200 with empty data array when round has no matches", func(t *testing.T) {
		is := assert.New(t)
		must := require.New(t)

		service := new(MockServiceForHandler)
		service.On("ListRoundMatches", mock.Anything, ListRoundMatchesInput{TournamentID: 7, Season: "2026", Round: 17}).
			Return([]*RoundMatchOutput{}, nil)

		recorder := performRequest(newTestHandler(service), http.MethodGet, "/v1/rounds?tournament_id=7&season=2026&round=17", nil)

		must.Equal(http.StatusOK, recorder.Code)
		is.Equal(`{"data":[]}`, recorder.Body.String())
	})

	t.Run("returns 500 on database error", func(t *testing.T) {
		is := assert.New(t)
		must := require.New(t)

		service := new(MockServiceForHandler)
		service.On("ListRoundMatches", mock.Anything, ListRoundMatchesInput{TournamentID: 7, Season: "2026", Round: 17}).
			Return(nil, match.ErrDatabaseError)

		recorder := performRequest(newTestHandler(service), http.MethodGet, "/v1/rounds?tournament_id=7&season=2026&round=17", nil)

		is.Equal(http.StatusInternalServerError, recorder.Code)

		var response api.Response[struct{}]
		err := json.Unmarshal(recorder.Body.Bytes(), &response)
		must.NoError(err)

		must.NotNil(response.Error)
		is.Equal("DATABASE_ERROR", response.Error.Code)
	})
}

func TestHandler_List_MethodNotAllowed(t *testing.T) {
	t.Run("returns 405 with METHOD_NOT_ALLOWED", func(t *testing.T) {
		is := assert.New(t)
		must := require.New(t)

		recorder := performRequest(newTestHandler(new(MockServiceForHandler)), http.MethodDelete, "/v1/rounds", nil)

		is.Equal(http.StatusMethodNotAllowed, recorder.Code)

		var response api.Response[struct{}]
		err := json.Unmarshal(recorder.Body.Bytes(), &response)
		must.NoError(err)

		must.NotNil(response.Error)
		is.Equal("METHOD_NOT_ALLOWED", response.Error.Code)
	})
}
