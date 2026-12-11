package apifootball

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/opinedajr/stats-central-api/internal/shared/config"
	"github.com/opinedajr/stats-central-api/internal/shared/provider"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func newTestClient(t *testing.T, handler http.HandlerFunc) *Client {
	t.Helper()
	server := httptest.NewServer(handler)
	t.Cleanup(server.Close)

	client, err := NewClient(config.ProviderConfig{
		Provider:           "apifootball",
		APIFootballKey:     "test-key",
		APIFootballBaseURL: server.URL,
		OddsBookmakerID:    8,
	})
	require.NoError(t, err)
	client.minInterval = 0

	return client
}

func TestMapStatus(t *testing.T) {
	tests := []struct {
		name    string
		short   string
		want    provider.Status
		wantErr bool
	}{
		{name: "not started", short: "NS", want: provider.StatusNotStarted},
		{name: "time to be defined", short: "TBD", want: provider.StatusNotStarted},
		{name: "first half", short: "1H", want: provider.StatusInPlay},
		{name: "halftime", short: "HT", want: provider.StatusInPlay},
		{name: "second half", short: "2H", want: provider.StatusInPlay},
		{name: "penalty in progress", short: "P", want: provider.StatusInPlay},
		{name: "live", short: "LIVE", want: provider.StatusInPlay},
		{name: "match finished", short: "FT", want: provider.StatusFinished},
		{name: "after extra time", short: "AET", want: provider.StatusFinished},
		{name: "after penalties", short: "PEN", want: provider.StatusFinished},
		{name: "technical loss", short: "AWD", want: provider.StatusFinished},
		{name: "walkover", short: "WO", want: provider.StatusFinished},
		{name: "postponed", short: "PST", want: provider.StatusPostponed},
		{name: "cancelled", short: "CANC", want: provider.StatusCanceled},
		{name: "abandoned", short: "ABD", want: provider.StatusAbandoned},
		{name: "unknown status", short: "XX", wantErr: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			is := assert.New(t)
			must := require.New(t)

			got, err := mapStatus(tt.short)

			if tt.wantErr {
				must.Error(err)
				return
			}
			must.NoError(err)
			is.Equal(tt.want, got)
		})
	}
}

func TestClient_RoundMatches(t *testing.T) {
	t.Run("maps fixtures to canonical match data", func(t *testing.T) {
		is := assert.New(t)
		must := require.New(t)

		client := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
			is.Equal("/fixtures", r.URL.Path)
			is.Equal("71", r.URL.Query().Get("league"))
			is.Equal("2026", r.URL.Query().Get("season"))
			is.Equal("Regular Season - 17", r.URL.Query().Get("round"))
			is.Equal("test-key", r.Header.Get("x-apisports-key"))

			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{
				"errors": [],
				"response": [
					{
						"fixture": {"id": 1180725, "timestamp": 1750000000, "status": {"short": "FT", "long": "Match Finished"}},
						"league": {"id": 71, "name": "Serie A", "country": "Brazil", "round": "Regular Season - 17"},
						"teams": {"home": {"id": 130, "name": "Gremio"}, "away": {"id": 131, "name": "Corinthians"}},
						"goals": {"home": 1, "away": 1},
						"score": {"halftime": {"home": 0, "away": 1}, "fulltime": {"home": 1, "away": 1}}
					},
					{
						"fixture": {"id": 1180726, "timestamp": 1750086400, "status": {"short": "NS", "long": "Not Started"}},
						"league": {"id": 71, "name": "Serie A", "country": "Brazil", "round": "Regular Season - 17"},
						"teams": {"home": {"id": 132, "name": "Flamengo"}, "away": {"id": 133, "name": "Palmeiras"}},
						"goals": {"home": null, "away": null},
						"score": {"halftime": null, "fulltime": null}
					}
				]
			}`))
		})

		matches, err := client.RoundMatches(context.Background(), 71, 2026, 17)

		must.NoError(err)
		must.Len(matches, 2)

		first := matches[0]
		is.Equal(int64(1180725), first.ExternalID)
		is.Equal(17, first.Round)
		is.Equal(int64(1750000000), first.StartTimestamp)
		is.Equal(provider.StatusFinished, first.Status)
		is.Equal(int64(130), first.HomeTeam.ExternalID)
		is.Equal("Gremio", first.HomeTeam.Name)
		is.Equal("Brazil", first.HomeTeam.Country)
		is.Equal(int64(131), first.AwayTeam.ExternalID)
		is.Equal("Corinthians", first.AwayTeam.Name)
		must.NotNil(first.HomeScore.FirstHalf)
		is.Equal(0, *first.HomeScore.FirstHalf)
		must.NotNil(first.AwayScore.FirstHalf)
		is.Equal(1, *first.AwayScore.FirstHalf)
		must.NotNil(first.HomeScore.FullTime)
		is.Equal(1, *first.HomeScore.FullTime)
		must.NotNil(first.AwayScore.FullTime)
		is.Equal(1, *first.AwayScore.FullTime)

		second := matches[1]
		is.Equal(provider.StatusNotStarted, second.Status)
		is.Nil(second.HomeScore.FirstHalf)
		is.Nil(second.HomeScore.FullTime)
		is.Nil(second.AwayScore.FirstHalf)
		is.Nil(second.AwayScore.FullTime)
	})

	t.Run("returns error when api reports errors", func(t *testing.T) {
		must := require.New(t)

		client := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{"errors": {"round": "Round not available for this season"}, "response": []}`))
		})

		matches, err := client.RoundMatches(context.Background(), 71, 2026, 17)

		must.Error(err)
		is := assert.New(t)
		is.Nil(matches)
		is.Contains(err.Error(), "Round not available")
	})
}

func TestClient_MatchDetail(t *testing.T) {
	t.Run("maps single fixture with postponed status", func(t *testing.T) {
		is := assert.New(t)
		must := require.New(t)

		client := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
			is.Equal("1180725", r.URL.Query().Get("id"))

			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{
				"errors": [],
				"response": [
					{
						"fixture": {"id": 1180725, "timestamp": 1750000000, "status": {"short": "PST"}},
						"league": {"id": 71, "country": "Brazil", "round": "Regular Season - 17"},
						"teams": {"home": {"id": 130, "name": "Gremio"}, "away": {"id": 131, "name": "Corinthians"}},
						"goals": {"home": null, "away": null},
						"score": {"halftime": null, "fulltime": null}
					}
				]
			}`))
		})

		match, err := client.MatchDetail(context.Background(), 1180725)

		must.NoError(err)
		is.Equal(provider.StatusPostponed, match.Status)
		is.Equal(int64(130), match.HomeTeam.ExternalID)
	})

	t.Run("returns error when match not found", func(t *testing.T) {
		must := require.New(t)

		client := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusNoContent)
		})

		match, err := client.MatchDetail(context.Background(), 1)

		must.Error(err)
		must.Empty(match)
	})
}

func TestClient_MatchStats(t *testing.T) {
	t.Run("maps statistics per period with possession and expected goals", func(t *testing.T) {
		is := assert.New(t)
		must := require.New(t)

		client := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
			is.Equal("/fixtures/statistics", r.URL.Path)
			is.Equal("1180725", r.URL.Query().Get("fixture"))
			is.Equal("true", r.URL.Query().Get("half"))

			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{
				"errors": [],
				"response": [
					{
						"team": {"id": 130},
						"statistics": [
							{"type": "Ball Possession", "value": "35%"},
							{"type": "Shots on Goal", "value": 4},
							{"type": "Shots off Goal", "value": 7},
							{"type": "Corner Kicks", "value": 6},
							{"type": "Offsides", "value": 0},
							{"type": "Fouls", "value": 11},
							{"type": "expected_goals", "value": 0.66}
						],
						"statistics_1h": [
							{"type": "Ball Possession", "value": "40%"},
							{"type": "Shots on Goal", "value": 2},
							{"type": "Shots off Goal", "value": 3},
							{"type": "Corner Kicks", "value": 2},
							{"type": "Offsides", "value": 0},
							{"type": "Fouls", "value": 5},
							{"type": "expected_goals", "value": 0.2}
						],
						"statistics_2h": [
							{"type": "Ball Possession", "value": "30%"},
							{"type": "Shots on Goal", "value": 2},
							{"type": "Shots off Goal", "value": 4},
							{"type": "Corner Kicks", "value": 4},
							{"type": "Offsides", "value": 0},
							{"type": "Fouls", "value": 6},
							{"type": "expected_goals", "value": 0.46}
						]
					},
					{
						"team": {"id": 131},
						"statistics": [
							{"type": "Ball Possession", "value": "65%"},
							{"type": "Shots on Goal", "value": 6},
							{"type": "Shots off Goal", "value": 9},
							{"type": "Corner Kicks", "value": 7},
							{"type": "Offsides", "value": 1},
							{"type": "Fouls", "value": 14},
							{"type": "expected_goals", "value": 1.98}
						],
						"statistics_1h": [
							{"type": "Ball Possession", "value": "60%"},
							{"type": "Shots on Goal", "value": 3},
							{"type": "Shots off Goal", "value": 4},
							{"type": "Corner Kicks", "value": 3},
							{"type": "Offsides", "value": 1},
							{"type": "Fouls", "value": 6},
							{"type": "expected_goals", "value": 0.9}
						],
						"statistics_2h": [
							{"type": "Ball Possession", "value": "70%"},
							{"type": "Shots on Goal", "value": 3},
							{"type": "Shots off Goal", "value": 5},
							{"type": "Corner Kicks", "value": 4},
							{"type": "Offsides", "value": 0},
							{"type": "Fouls", "value": 8},
							{"type": "expected_goals", "value": 1.08}
						]
					}
				]
			}`))
		})

		periods, err := client.MatchStats(context.Background(), 1180725, 130)

		must.NoError(err)
		must.Len(periods, 3)

		firstHalf := periods[0]
		is.Equal(1, firstHalf.Period)
		must.NotNil(firstHalf.Home.Possession)
		is.Equal(40, *firstHalf.Home.Possession)
		must.NotNil(firstHalf.Away.Possession)
		is.Equal(60, *firstHalf.Away.Possession)

		fullTime := periods[2]
		is.Equal(3, fullTime.Period)
		must.NotNil(fullTime.Home.Possession)
		is.Equal(35, *fullTime.Home.Possession)
		must.NotNil(fullTime.Home.ExpectedGoals)
		is.Equal(0.66, *fullTime.Home.ExpectedGoals)
		must.NotNil(fullTime.Away.ExpectedGoals)
		is.Equal(1.98, *fullTime.Away.ExpectedGoals)
		must.NotNil(fullTime.Home.ShotsOnTarget)
		is.Equal(4, *fullTime.Home.ShotsOnTarget)
		must.NotNil(fullTime.Home.Corners)
		is.Equal(6, *fullTime.Home.Corners)
		must.NotNil(fullTime.Away.Fouls)
		is.Equal(14, *fullTime.Away.Fouls)
	})

	t.Run("returns only fulltime period when half data is absent", func(t *testing.T) {
		must := require.New(t)

		client := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{
				"errors": [],
				"response": [
					{
						"team": {"id": 130},
						"statistics": [{"type": "Ball Possession", "value": "50%"}],
						"statistics_1h": [],
						"statistics_2h": []
					},
					{
						"team": {"id": 131},
						"statistics": [{"type": "Ball Possession", "value": "50%"}],
						"statistics_1h": [],
						"statistics_2h": []
					}
				]
			}`))
		})

		periods, err := client.MatchStats(context.Background(), 1180725, 130)

		must.NoError(err)
		must.Len(periods, 1)
		is := assert.New(t)
		is.Equal(3, periods[0].Period)
	})

	t.Run("returns error on invalid possession value", func(t *testing.T) {
		must := require.New(t)

		client := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{
				"errors": [],
				"response": [
					{"team": {"id": 130}, "statistics": [{"type": "Ball Possession", "value": "abc"}]},
					{"team": {"id": 131}, "statistics": [{"type": "Ball Possession", "value": "50%"}]}
				]
			}`))
		})

		periods, err := client.MatchStats(context.Background(), 1180725, 130)

		must.Error(err)
		must.Nil(periods)
	})
}

func TestClient_MatchGoals(t *testing.T) {
	t.Run("maps goal events with own goal side flip and extra time", func(t *testing.T) {
		is := assert.New(t)
		must := require.New(t)

		client := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
			is.Equal("/fixtures/events", r.URL.Path)
			is.Equal("1180725", r.URL.Query().Get("fixture"))

			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{
				"errors": [],
				"response": [
					{"time": {"elapsed": 25, "extra": null}, "team": {"id": 131}, "player": {"id": 1}, "type": "Goal", "detail": "Normal Goal"},
					{"time": {"elapsed": 60, "extra": null}, "team": {"id": 999}, "player": {"id": 2}, "type": "Card", "detail": "Yellow Card"},
					{"time": {"elapsed": 90, "extra": 3}, "team": {"id": 130}, "player": {"id": 3}, "type": "Goal", "detail": "Own Goal"},
					{"time": {"elapsed": null, "extra": null}, "team": {"id": 130}, "player": {"id": 4}, "type": "Goal", "detail": "Normal Goal"}
				]
			}`))
		})

		goals, err := client.MatchGoals(context.Background(), 1180725, 130)

		must.NoError(err)
		must.Len(goals, 2)
		is.Equal(25, goals[0].Minute)
		is.Equal(provider.SideAway, goals[0].Side)
		is.Equal(93, goals[1].Minute)
		is.Equal(provider.SideAway, goals[1].Side)
	})
}

func TestClient_MatchOdds(t *testing.T) {
	t.Run("maps pre match odds from configured bookmaker", func(t *testing.T) {
		is := assert.New(t)
		must := require.New(t)

		client := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
			is.Equal("/odds", r.URL.Path)
			is.Equal("1180725", r.URL.Query().Get("fixture"))
			is.Equal("8", r.URL.Query().Get("bookmaker"))

			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{
				"errors": [],
				"response": [
					{
						"fixture": {"id": 1180725},
						"bookmakers": [
							{
								"id": 8,
								"name": "Bet365",
								"bets": [
									{
										"id": 1,
										"name": "Match Winner",
										"values": [
											{"value": "Home", "odd": "2.10", "main": null},
											{"value": "Draw", "odd": "3.20", "main": null},
											{"value": "Away", "odd": "3.40", "main": null}
										]
									},
									{
										"id": 5,
										"name": "Goals Over/Under",
										"values": [
											{"value": "Over", "odd": "1.75", "handicap": "1.5", "main": null},
											{"value": "Under", "odd": "2.05", "handicap": "1.5", "main": null},
											{"value": "Over", "odd": "2.50", "handicap": "2.5", "main": null},
											{"value": "Under", "odd": "1.55", "handicap": "2.5", "main": null}
										]
									},
									{
										"id": 8,
										"name": "Both Teams Score",
										"values": [
											{"value": "Yes", "odd": "1.80", "main": null},
											{"value": "No", "odd": "2.00", "main": null}
										]
									}
								]
							}
						]
					}
				]
			}`))
		})

		odds, err := client.MatchOdds(context.Background(), 1180725)

		must.NoError(err)
		must.NotNil(odds)
		must.NotNil(odds.HomeWin)
		is.Equal(2.10, *odds.HomeWin)
		must.NotNil(odds.Draw)
		is.Equal(3.20, *odds.Draw)
		must.NotNil(odds.AwayWin)
		is.Equal(3.40, *odds.AwayWin)
		must.NotNil(odds.Over15)
		is.Equal(1.75, *odds.Over15)
		must.NotNil(odds.Over25)
		is.Equal(2.50, *odds.Over25)
		must.NotNil(odds.Under25)
		is.Equal(1.55, *odds.Under25)
		must.NotNil(odds.BothTeamsToScore)
		is.Equal(1.80, *odds.BothTeamsToScore)
	})

	t.Run("returns nil odds when api has no content", func(t *testing.T) {
		must := require.New(t)

		client := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusNoContent)
		})

		odds, err := client.MatchOdds(context.Background(), 1180725)

		must.NoError(err)
		must.Nil(odds)
	})
}

func TestClient_RequestFailures(t *testing.T) {
	t.Run("returns error on unexpected http status", func(t *testing.T) {
		must := require.New(t)

		client := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusInternalServerError)
		})

		matches, err := client.RoundMatches(context.Background(), 71, 2026, 17)

		must.Error(err)
		must.Nil(matches)
	})
}

func TestClient_NoContentContract(t *testing.T) {
	t.Run("round matches returns empty slice when round has no fixtures", func(t *testing.T) {
		must := require.New(t)

		client := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusNoContent)
		})

		matches, err := client.RoundMatches(context.Background(), 71, 2026, 99)

		must.NoError(err)
		must.Empty(matches)
	})

	t.Run("match stats returns empty slice when fixture has no statistics", func(t *testing.T) {
		must := require.New(t)

		client := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusNoContent)
		})

		periods, err := client.MatchStats(context.Background(), 1180725, 130)

		must.NoError(err)
		must.Empty(periods)
	})

	t.Run("match goals returns empty slice when fixture has no events", func(t *testing.T) {
		must := require.New(t)

		client := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusNoContent)
		})

		goals, err := client.MatchGoals(context.Background(), 1180725, 130)

		must.NoError(err)
		must.Empty(goals)
	})
}

func TestClient_MatchOdds_UnmappedBets(t *testing.T) {
	t.Run("ignores malformed odds from unmapped bets", func(t *testing.T) {
		is := assert.New(t)
		must := require.New(t)

		client := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{
				"errors": [],
				"response": [
					{
						"fixture": {"id": 1180725},
						"bookmakers": [
							{
								"id": 8,
								"name": "Bet365",
								"bets": [
									{
										"id": 6,
										"name": "Goals Over/Under First Half",
										"values": [
											{"value": "Over", "odd": "N/A", "handicap": "0.5", "main": null}
										]
									},
									{
										"id": 11,
										"name": "Handicap Result",
										"values": [
											{"value": "Home", "odd": "", "handicap": "-1", "main": null}
										]
									},
									{
										"id": 1,
										"name": "Match Winner",
										"values": [
											{"value": "Home", "odd": "2.10", "main": null},
											{"value": "Draw", "odd": "3.20", "main": null},
											{"value": "Away", "odd": "3.40", "main": null}
										]
									}
								]
							}
						]
					}
				]
			}`))
		})

		odds, err := client.MatchOdds(context.Background(), 1180725)

		must.NoError(err)
		must.NotNil(odds)
		must.NotNil(odds.HomeWin)
		is.Equal(2.10, *odds.HomeWin)
		must.NotNil(odds.Draw)
		is.Equal(3.20, *odds.Draw)
		must.NotNil(odds.AwayWin)
		is.Equal(3.40, *odds.AwayWin)
		is.Nil(odds.Over15)
		is.Nil(odds.BothTeamsToScore)
	})

	t.Run("returns error on malformed odd from mapped bet", func(t *testing.T) {
		must := require.New(t)

		client := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{
				"errors": [],
				"response": [
					{
						"fixture": {"id": 1180725},
						"bookmakers": [
							{
								"id": 8,
								"name": "Bet365",
								"bets": [
									{
										"id": 1,
										"name": "Match Winner",
										"values": [
											{"value": "Home", "odd": "N/A", "main": null}
										]
									}
								]
							}
						]
					}
				]
			}`))
		})

		odds, err := client.MatchOdds(context.Background(), 1180725)

		must.Error(err)
		must.Nil(odds)
	})
}
