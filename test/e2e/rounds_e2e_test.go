//go:build integration

package e2e

import (
	"net/http"

	"github.com/opinedajr/stats-central-api/internal/rounds"
	"github.com/opinedajr/stats-central-api/internal/teams"
)

const (
	e2eTournamentID = uint(1)
	e2eSeason       = "2026"
	e2eRound        = 5
)

func (s *E2ESuite) TestRounds_List() {
	home := s.createTeam("Time Mandante", "Brasil")
	away := s.createTeam("Time Visitante", "Brasil")

	later := int64(1735000000)
	earlier := int64(1734000000)

	s.createMatch(&rounds.Match{
		TournamentID:    e2eTournamentID,
		Season:          e2eSeason,
		Round:           e2eRound,
		DateTimestamp:   &later,
		Status:          "finished",
		Time:            3,
		HomeTeamID:      home.ID,
		HomeTeamGoals:   2,
		AwayTeamID:      away.ID,
		AwayTeamGoals:   1,
	})
	s.createMatch(&rounds.Match{
		TournamentID:    e2eTournamentID,
		Season:          e2eSeason,
		Round:           e2eRound,
		DateTimestamp:   &earlier,
		Status:          "fulltime",
		Time:            3,
		HomeTeamID:      away.ID,
		HomeTeamGoals:   0,
		AwayTeamID:      home.ID,
		AwayTeamGoals:   0,
	})

	arr := s.expect.GET("/v1/rounds").
		WithQuery("tournament_id", e2eTournamentID).
		WithQuery("season", e2eSeason).
		WithQuery("round", e2eRound).
		Expect().
		Status(http.StatusOK).
		JSON().Object().Value("data").Array()

	arr.Length().IsEqual(2)

	first := arr.Element(0).Object()
	first.Value("id").Number().IsEqual(2)
	first.Value("round").Number().IsEqual(e2eRound)
	first.Value("season").String().IsEqual(e2eSeason)
	first.Value("date_timestamp").Number().IsEqual(earlier)
	first.Value("status").String().IsEqual("fulltime")
	first.Value("home_team_id").Number().IsEqual(away.ID)
	first.Value("home_team_name").String().IsEqual("Time Visitante")
	first.Value("home_team_goals").Number().IsEqual(0)
	first.Value("away_team_id").Number().IsEqual(home.ID)
	first.Value("away_team_name").String().IsEqual("Time Mandante")
	first.Value("away_team_goals").Number().IsEqual(0)

	second := arr.Element(1).Object()
	second.Value("id").Number().IsEqual(1)
	second.Value("date_timestamp").Number().IsEqual(later)
	second.Value("home_team_name").String().IsEqual("Time Mandante")
	second.Value("away_team_name").String().IsEqual("Time Visitante")
	second.Value("home_team_goals").Number().IsEqual(2)
	second.Value("away_team_goals").Number().IsEqual(1)
}

func (s *E2ESuite) TestRounds_List_ReturnsOnlyFulltimeRows() {
	home := s.createTeam("Mandante FT", "Brasil")
	away := s.createTeam("Visitante FT", "Brasil")

	s.createMatch(&rounds.Match{
		TournamentID:  e2eTournamentID,
		Season:        e2eSeason,
		Round:         e2eRound,
		Status:        "1st-half",
		Time:          1,
		HomeTeamID:    home.ID,
		HomeTeamGoals: 1,
		AwayTeamID:    away.ID,
		AwayTeamGoals: 0,
	})
	s.createMatch(&rounds.Match{
		TournamentID:  e2eTournamentID,
		Season:        e2eSeason,
		Round:         e2eRound,
		Status:        "2nd-half",
		Time:          2,
		HomeTeamID:    home.ID,
		HomeTeamGoals: 1,
		AwayTeamID:    away.ID,
		AwayTeamGoals: 1,
	})
	s.createMatch(&rounds.Match{
		TournamentID:  e2eTournamentID,
		Season:        e2eSeason,
		Round:         e2eRound,
		Status:        "finished",
		Time:          3,
		HomeTeamID:    home.ID,
		HomeTeamGoals: 2,
		AwayTeamID:    away.ID,
		AwayTeamGoals: 1,
	})

	arr := s.expect.GET("/v1/rounds").
		WithQuery("tournament_id", e2eTournamentID).
		WithQuery("season", e2eSeason).
		WithQuery("round", e2eRound).
		Expect().
		Status(http.StatusOK).
		JSON().Object().Value("data").Array()

	arr.Length().IsEqual(1)

	item := arr.Element(0).Object()
	item.Value("home_team_goals").Number().IsEqual(2)
	item.Value("away_team_goals").Number().IsEqual(1)
	item.Value("home_team_name").String().IsEqual("Mandante FT")
	item.Value("away_team_name").String().IsEqual("Visitante FT")
}

func (s *E2ESuite) TestRounds_List_MissingRequiredQuery() {
	errObj := s.expect.GET("/v1/rounds").
		WithQuery("tournament_id", e2eTournamentID).
		WithQuery("round", e2eRound).
		Expect().
		Status(http.StatusBadRequest).
		JSON().Object().Value("error").Object()

	errObj.Value("code").String().IsEqual("VALIDATION_ERROR")
	errObj.Value("details").Object().Value("season").NotNull()
}

func (s *E2ESuite) TestRounds_List_InvalidRound() {
	errObj := s.expect.GET("/v1/rounds").
		WithQuery("tournament_id", e2eTournamentID).
		WithQuery("season", e2eSeason).
		WithQuery("round", 0).
		Expect().
		Status(http.StatusBadRequest).
		JSON().Object().Value("error").Object()

	errObj.Value("code").String().IsEqual("VALIDATION_ERROR")
	errObj.Value("details").Object().Value("round").NotNull()
}

func (s *E2ESuite) TestRounds_List_EmptyRound() {
	arr := s.expect.GET("/v1/rounds").
		WithQuery("tournament_id", e2eTournamentID).
		WithQuery("season", e2eSeason).
		WithQuery("round", e2eRound).
		Expect().
		Status(http.StatusOK).
		JSON().Object().Value("data").Array()

	arr.Length().IsEqual(0)
	arr.Empty()
}

func (s *E2ESuite) createTeam(name string, country string) *teams.Team {
	team := &teams.Team{
		Name:    name,
		Country: country,
	}
	err := s.container.DB().Create(team).Error
	s.Require().NoError(err)
	return team
}

func (s *E2ESuite) createMatch(match *rounds.Match) {
	err := s.container.DB().Create(match).Error
	s.Require().NoError(err)
}
