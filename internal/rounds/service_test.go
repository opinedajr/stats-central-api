package rounds

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/opinedajr/stats-central-api/internal/match"
	"github.com/opinedajr/stats-central-api/internal/shared/logger"
	"github.com/opinedajr/stats-central-api/internal/shared/provider"
	"github.com/opinedajr/stats-central-api/internal/teams"
	"github.com/opinedajr/stats-central-api/internal/tournament"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type repositoryMock struct {
	findOrCreateTeamByProviderID func(ctx context.Context, providerID int64, name string, country string) (uint, error)
	findUnfinishedMatches        func(ctx context.Context, tournamentID uint, season string, limit int) ([]*Match, error)
	findMatchesByProviderID      func(ctx context.Context, providerID int64) ([]*Match, error)
	findMatchByProviderAndTime   func(ctx context.Context, providerID int64, time int) (*Match, error)
	createMatches                func(ctx context.Context, matches []*Match) error
	updateMatch                  func(ctx context.Context, match *Match) error
	updateMatchesStatus          func(ctx context.Context, providerID int64, status string) error
	updateTournamentRound        func(ctx context.Context, tournamentID uint, round int) error
}

func (m *repositoryMock) FindOrCreateTeamByProviderID(ctx context.Context, providerID int64, name string, country string) (uint, error) {
	if m.findOrCreateTeamByProviderID == nil {
		return 0, nil
	}
	return m.findOrCreateTeamByProviderID(ctx, providerID, name, country)
}

func (m *repositoryMock) FindUnfinishedMatches(ctx context.Context, tournamentID uint, season string, limit int) ([]*Match, error) {
	if m.findUnfinishedMatches == nil {
		return nil, nil
	}
	return m.findUnfinishedMatches(ctx, tournamentID, season, limit)
}

func (m *repositoryMock) FindMatchesByProviderID(ctx context.Context, providerID int64) ([]*Match, error) {
	if m.findMatchesByProviderID == nil {
		return nil, nil
	}
	return m.findMatchesByProviderID(ctx, providerID)
}

func (m *repositoryMock) FindMatchByProviderAndTime(ctx context.Context, providerID int64, time int) (*Match, error) {
	if m.findMatchByProviderAndTime == nil {
		return nil, ErrMatchNotFound
	}
	return m.findMatchByProviderAndTime(ctx, providerID, time)
}

func (m *repositoryMock) CreateMatches(ctx context.Context, matches []*Match) error {
	if m.createMatches == nil {
		return nil
	}
	return m.createMatches(ctx, matches)
}

func (m *repositoryMock) UpdateMatch(ctx context.Context, match *Match) error {
	if m.updateMatch == nil {
		return nil
	}
	return m.updateMatch(ctx, match)
}

func (m *repositoryMock) UpdateMatchesStatusByProvider(ctx context.Context, providerID int64, status string) error {
	if m.updateMatchesStatus == nil {
		return nil
	}
	return m.updateMatchesStatus(ctx, providerID, status)
}

func (m *repositoryMock) UpdateTournamentRound(ctx context.Context, tournamentID uint, round int) error {
	if m.updateTournamentRound == nil {
		return nil
	}
	return m.updateTournamentRound(ctx, tournamentID, round)
}

type matchRepositoryMock struct {
	listFn func(ctx context.Context, filter match.MatchFilter, page int, pageSize int) ([]*match.MatchEntity, int64, error)
}

func (m *matchRepositoryMock) List(ctx context.Context, filter match.MatchFilter, page int, pageSize int) ([]*match.MatchEntity, int64, error) {
	if m.listFn == nil {
		return []*match.MatchEntity{}, 0, nil
	}
	return m.listFn(ctx, filter, page, pageSize)
}

func (m *matchRepositoryMock) GetRecentMatches(ctx context.Context, teamID uint, tournamentID uint, season string, limit int) ([]*match.MatchEntity, error) {
	return []*match.MatchEntity{}, nil
}

func (m *matchRepositoryMock) GetHomeStats(ctx context.Context, teamID uint, tournamentID uint, season string) (match.VenueStatsEntity, error) {
	return match.VenueStatsEntity{}, nil
}

func (m *matchRepositoryMock) GetAwayStats(ctx context.Context, teamID uint, tournamentID uint, season string) (match.VenueStatsEntity, error) {
	return match.VenueStatsEntity{}, nil
}

func (m *matchRepositoryMock) GetOverallStats(ctx context.Context, teamID uint, tournamentID uint, season string) (match.VenueStatsEntity, error) {
	return match.VenueStatsEntity{}, nil
}

type tournamentRepositoryMock struct {
	findByID func(ctx context.Context, id uint) (*tournament.Tournament, error)
}

func (m *tournamentRepositoryMock) Create(ctx context.Context, t *tournament.Tournament) error {
	return nil
}

func (m *tournamentRepositoryMock) Update(ctx context.Context, t *tournament.Tournament) error {
	return nil
}

func (m *tournamentRepositoryMock) UpdateStatus(ctx context.Context, id uint, active bool) error {
	return nil
}

func (m *tournamentRepositoryMock) FindByID(ctx context.Context, id uint) (*tournament.Tournament, error) {
	if m.findByID == nil {
		return nil, tournament.ErrTournamentNotFound
	}
	return m.findByID(ctx, id)
}

func (m *tournamentRepositoryMock) List(ctx context.Context, filter tournament.TournamentFilter, page int, pageSize int) ([]*tournament.Tournament, int64, error) {
	return nil, 0, nil
}

type teamsRepositoryMock struct {
	findByID func(ctx context.Context, id uint) (*teams.Team, error)
}

func (m *teamsRepositoryMock) FindByID(ctx context.Context, id uint) (*teams.Team, error) {
	if m.findByID == nil {
		return nil, teams.ErrTeamNotFound
	}
	return m.findByID(ctx, id)
}

func (m *teamsRepositoryMock) List(ctx context.Context, filter teams.TeamFilter, page int, pageSize int) ([]*teams.Team, int64, error) {
	return nil, 0, nil
}

type providerMock struct {
	roundMatches func(ctx context.Context, leagueID int64, seasonID int64, round int) ([]provider.MatchData, error)
	matchDetail  func(ctx context.Context, externalID int64) (provider.MatchData, error)
	matchStats   func(ctx context.Context, externalID int64, homeTeamID int64) ([]provider.PeriodStatsData, error)
	matchGoals   func(ctx context.Context, externalID int64, homeTeamID int64) ([]provider.GoalEventData, error)
	matchOdds    func(ctx context.Context, externalID int64) (*provider.OddsData, error)
}

func (m *providerMock) RoundMatches(ctx context.Context, leagueID int64, seasonID int64, round int) ([]provider.MatchData, error) {
	if m.roundMatches == nil {
		return nil, nil
	}
	return m.roundMatches(ctx, leagueID, seasonID, round)
}

func (m *providerMock) MatchDetail(ctx context.Context, externalID int64) (provider.MatchData, error) {
	if m.matchDetail == nil {
		return provider.MatchData{}, nil
	}
	return m.matchDetail(ctx, externalID)
}

func (m *providerMock) MatchStats(ctx context.Context, externalID int64, homeTeamID int64) ([]provider.PeriodStatsData, error) {
	if m.matchStats == nil {
		return nil, nil
	}
	return m.matchStats(ctx, externalID, homeTeamID)
}

func (m *providerMock) MatchGoals(ctx context.Context, externalID int64, homeTeamID int64) ([]provider.GoalEventData, error) {
	if m.matchGoals == nil {
		return nil, nil
	}
	return m.matchGoals(ctx, externalID, homeTeamID)
}

func (m *providerMock) MatchOdds(ctx context.Context, externalID int64) (*provider.OddsData, error) {
	if m.matchOdds == nil {
		return nil, nil
	}
	return m.matchOdds(ctx, externalID)
}

func intPtr(v int) *int {
	return &v
}

func int64Ptr(v int64) *int64 {
	return &v
}

func floatPtr(v float64) *float64 {
	return &v
}

func activeTournament() *tournament.Tournament {
	return &tournament.Tournament{
		ID:               7,
		ProviderID:       intPtr(71),
		ProviderSeasonID: intPtr(2026),
		Season:           func() *string { s := "2026"; return &s }(),
		Stats:            true,
	}
}

func newTestService(repo Repository, tournaments tournament.Repository, teamRepo teams.Repository, prov provider.Provider) Service {
	return NewService(repo, tournaments, teamRepo, &matchRepositoryMock{}, prov, logger.NewLogger("error"))
}

func TestService_ImportRound(t *testing.T) {
	finishedMatch := provider.MatchData{
		ExternalID:     1001,
		Round:          17,
		StartTimestamp: 1750000000,
		Status:         provider.StatusFinished,
		HomeTeam:       provider.TeamData{ExternalID: 130, Name: "Gremio", Country: "Brazil"},
		AwayTeam:       provider.TeamData{ExternalID: 131, Name: "Corinthians", Country: "Brazil"},
		HomeScore:      provider.ScoreData{FirstHalf: intPtr(1), FullTime: intPtr(2)},
		AwayScore:      provider.ScoreData{FirstHalf: intPtr(0), FullTime: intPtr(1)},
	}

	notStartedMatch := provider.MatchData{
		ExternalID:     1002,
		Round:          17,
		StartTimestamp: 1750086400,
		Status:         provider.StatusNotStarted,
		HomeTeam:       provider.TeamData{ExternalID: 132, Name: "Flamengo", Country: "Brazil"},
		AwayTeam:       provider.TeamData{ExternalID: 133, Name: "Palmeiras", Country: "Brazil"},
	}

	fullOdds := &provider.OddsData{
		HomeWin:          floatPtr(2.10),
		Draw:             floatPtr(3.20),
		AwayWin:          floatPtr(3.40),
		Over15:           floatPtr(1.75),
		Over25:           floatPtr(2.50),
		Under25:          floatPtr(1.55),
		BothTeamsToScore: floatPtr(1.80),
	}

	t.Run("imports three rows per match with flags odds and fulltime status", func(t *testing.T) {
		is := assert.New(t)
		must := require.New(t)

		var created [][]*Match
		var advancedRound int
		repo := &repositoryMock{
			findOrCreateTeamByProviderID: func(ctx context.Context, providerID int64, name string, country string) (uint, error) {
				return uint(providerID), nil
			},
			createMatches: func(ctx context.Context, matches []*Match) error {
				created = append(created, matches)
				return nil
			},
			updateTournamentRound: func(ctx context.Context, tournamentID uint, round int) error {
				advancedRound = round
				return nil
			},
		}
		prov := &providerMock{
			roundMatches: func(ctx context.Context, leagueID int64, seasonID int64, round int) ([]provider.MatchData, error) {
				return []provider.MatchData{finishedMatch, notStartedMatch}, nil
			},
			matchOdds: func(ctx context.Context, externalID int64) (*provider.OddsData, error) {
				return fullOdds, nil
			},
		}

		svc := newTestService(repo, &tournamentRepositoryMock{findByID: func(ctx context.Context, id uint) (*tournament.Tournament, error) {
			return activeTournament(), nil
		}}, &teamsRepositoryMock{}, prov)

		output, err := svc.ImportRound(context.Background(), ImportRoundInput{TournamentID: 7, Round: 17})

		must.NoError(err)
		must.NotNil(output)
		is.Equal(uint(7), output.TournamentID)
		is.Equal(17, output.Round)
		is.Equal(2, output.ImportedMatches)
		is.Equal(0, output.SkippedMatches)
		is.True(output.RoundAdvanced)
		is.Equal(18, advancedRound)
		must.Len(created, 2)

		finishedRows := created[0]
		must.Len(finishedRows, 3)
		for _, row := range finishedRows {
			is.Equal(int64(1001), *row.ProviderID)
			is.Equal(uint(7), row.TournamentID)
			is.Equal("2026", row.Season)
			is.Equal(17, row.Round)
			is.Equal(int64(1750000000), *row.DateTimestamp)
			is.Equal(uint(130), row.HomeTeamID)
			is.Equal(uint(131), row.AwayTeamID)
			is.Equal("fulltime", row.Status)
		}

		firstHalf := finishedRows[0]
		is.Equal(1, firstHalf.Time)
		is.Equal(1, firstHalf.HomeTeamGoals)
		is.Equal(0, firstHalf.AwayTeamGoals)
		is.True(firstHalf.Over05)
		is.False(firstHalf.Over15)
		is.False(firstHalf.BTTS)
		is.Nil(firstHalf.HomeTeamOdd)

		secondHalf := finishedRows[1]
		is.Equal(2, secondHalf.Time)
		is.Equal(1, secondHalf.HomeTeamGoals)
		is.Equal(1, secondHalf.AwayTeamGoals)
		is.True(secondHalf.Over05)
		is.True(secondHalf.Over15)
		is.True(secondHalf.BTTS)

		fullTime := finishedRows[2]
		is.Equal(3, fullTime.Time)
		is.Equal(2, fullTime.HomeTeamGoals)
		is.Equal(1, fullTime.AwayTeamGoals)
		is.True(fullTime.Over05)
		is.True(fullTime.Over15)
		is.True(fullTime.Over25)
		is.False(fullTime.Over35)
		is.True(fullTime.BTTS)
		is.Equal(2.10, *fullTime.HomeTeamOdd)
		is.Equal(3.20, *fullTime.DrawOdd)
		is.Equal(3.40, *fullTime.AwayTeamOdd)
		is.Equal(1.75, *fullTime.Over15Odd)
		is.Equal(2.50, *fullTime.Over25Odd)
		is.Equal(1.55, *fullTime.Under25Odd)
		is.Equal(1.80, *fullTime.BTTSOdd)

		notStartedRows := created[1]
		must.Len(notStartedRows, 3)
		for _, row := range notStartedRows {
			is.Equal("notstarted", row.Status)
			is.Equal(0, row.HomeTeamGoals)
			is.Equal(0, row.AwayTeamGoals)
			is.False(row.Over05)
			is.False(row.BTTS)
		}
	})

	t.Run("skips canceled and postponed matches", func(t *testing.T) {
		is := assert.New(t)
		must := require.New(t)

		canceled := notStartedMatch
		canceled.ExternalID = 2001
		canceled.Status = provider.StatusCanceled

		var createdCount int
		var advanced bool
		repo := &repositoryMock{
			findOrCreateTeamByProviderID: func(ctx context.Context, providerID int64, name string, country string) (uint, error) {
				return uint(providerID), nil
			},
			createMatches: func(ctx context.Context, matches []*Match) error {
				createdCount++
				return nil
			},
			updateTournamentRound: func(ctx context.Context, tournamentID uint, round int) error {
				advanced = true
				return nil
			},
		}
		prov := &providerMock{
			roundMatches: func(ctx context.Context, leagueID int64, seasonID int64, round int) ([]provider.MatchData, error) {
				return []provider.MatchData{canceled, notStartedMatch}, nil
			},
		}

		svc := newTestService(repo, &tournamentRepositoryMock{findByID: func(ctx context.Context, id uint) (*tournament.Tournament, error) {
			return activeTournament(), nil
		}}, &teamsRepositoryMock{}, prov)

		output, err := svc.ImportRound(context.Background(), ImportRoundInput{TournamentID: 7, Round: 17})

		must.NoError(err)
		is.Equal(1, output.ImportedMatches)
		is.Equal(1, output.SkippedMatches)
		is.False(output.RoundAdvanced)
		is.False(advanced)
		is.Equal(1, createdCount)
	})

	t.Run("skips rows already imported by provider id and time", func(t *testing.T) {
		is := assert.New(t)
		must := require.New(t)

		var created [][]*Match
		repo := &repositoryMock{
			findOrCreateTeamByProviderID: func(ctx context.Context, providerID int64, name string, country string) (uint, error) {
				return uint(providerID), nil
			},
			findMatchByProviderAndTime: func(ctx context.Context, providerID int64, time int) (*Match, error) {
				if providerID == 1001 && time == 1 {
					return &Match{ID: 99}, nil
				}
				return nil, ErrMatchNotFound
			},
			createMatches: func(ctx context.Context, matches []*Match) error {
				created = append(created, matches)
				return nil
			},
		}
		prov := &providerMock{
			roundMatches: func(ctx context.Context, leagueID int64, seasonID int64, round int) ([]provider.MatchData, error) {
				return []provider.MatchData{finishedMatch}, nil
			},
		}

		svc := newTestService(repo, &tournamentRepositoryMock{findByID: func(ctx context.Context, id uint) (*tournament.Tournament, error) {
			return activeTournament(), nil
		}}, &teamsRepositoryMock{}, prov)

		output, err := svc.ImportRound(context.Background(), ImportRoundInput{TournamentID: 7, Round: 17})

		must.NoError(err)
		is.Equal(1, output.ImportedMatches)
		is.Equal(0, output.SkippedMatches)
		must.Len(created, 1)
		is.Len(created[0], 2)
		is.Equal(2, created[0][0].Time)
		is.Equal(3, created[0][1].Time)
	})

	t.Run("returns error when tournament not found", func(t *testing.T) {
		must := require.New(t)

		svc := newTestService(&repositoryMock{}, &tournamentRepositoryMock{}, &teamsRepositoryMock{}, &providerMock{})

		output, err := svc.ImportRound(context.Background(), ImportRoundInput{TournamentID: 99, Round: 17})

		must.Error(err)
		must.Nil(output)
		must.ErrorIs(err, tournament.ErrTournamentNotFound)
	})

	t.Run("returns error when tournament has no provider configuration", func(t *testing.T) {
		must := require.New(t)

		tt := activeTournament()
		tt.ProviderID = nil
		svc := newTestService(&repositoryMock{}, &tournamentRepositoryMock{findByID: func(ctx context.Context, id uint) (*tournament.Tournament, error) {
			return tt, nil
		}}, &teamsRepositoryMock{}, &providerMock{})

		output, err := svc.ImportRound(context.Background(), ImportRoundInput{TournamentID: 7, Round: 17})

		must.Error(err)
		must.Nil(output)
		must.ErrorIs(err, ErrTournamentMissingProvider)
	})
}

func TestService_UpdateRound(t *testing.T) {
	pastTimestamp := time.Now().Add(-2 * time.Hour).Unix()
	futureTimestamp := time.Now().Add(2 * time.Hour).Unix()

	unfinishedMatch := &Match{
		ID:            10,
		ProviderID:    int64Ptr(1001),
		TournamentID:  7,
		Season:        "2026",
		Round:         17,
		DateTimestamp: &pastTimestamp,
		Status:        "inplay",
		Time:          3,
		HomeTeamID:    130,
		AwayTeamID:    131,
	}

	futureMatch := &Match{
		ID:            11,
		ProviderID:    int64Ptr(1002),
		TournamentID:  7,
		Season:        "2026",
		Round:         17,
		DateTimestamp: &futureTimestamp,
		Status:        "notstarted",
		Time:          3,
		HomeTeamID:    132,
		AwayTeamID:    133,
	}

	detail := provider.MatchData{
		ExternalID: 1001,
		Status:     provider.StatusFinished,
		HomeTeam:   provider.TeamData{ExternalID: 130},
		AwayTeam:   provider.TeamData{ExternalID: 131},
		HomeScore:  provider.ScoreData{FirstHalf: intPtr(0), FullTime: intPtr(2)},
		AwayScore:  provider.ScoreData{FirstHalf: intPtr(1), FullTime: intPtr(1)},
	}

	goals := []provider.GoalEventData{
		{Minute: 25, Side: provider.SideAway},
		{Minute: 60, Side: provider.SideHome},
	}

	odds := &provider.OddsData{
		HomeWin:          floatPtr(2.10),
		Draw:             floatPtr(3.20),
		AwayWin:          floatPtr(3.40),
		Over15:           floatPtr(1.75),
		Over25:           floatPtr(2.50),
		Under25:          floatPtr(1.55),
		BothTeamsToScore: floatPtr(1.80),
	}

	possession := 35
	sots := 4
	soffs := 7
	corners := 6
	offsides := 0
	fouls := 11
	homeXG := 0.66
	awayPossession := 65
	awaySots := 6
	awaySoffs := 9
	awayCorners := 7
	awayOffsides := 1
	awayFouls := 14
	awayXG := 2.0
	stats := []provider.PeriodStatsData{
		{
			Period: 3,
			Home: provider.TeamStatsData{
				Possession:     &possession,
				ShotsOnTarget:  &sots,
				ShotsOffTarget: &soffs,
				Corners:        &corners,
				Offsides:       &offsides,
				Fouls:          &fouls,
				ExpectedGoals:  &homeXG,
			},
			Away: provider.TeamStatsData{
				Possession:     &awayPossession,
				ShotsOnTarget:  &awaySots,
				ShotsOffTarget: &awaySoffs,
				Corners:        &awayCorners,
				Offsides:       &awayOffsides,
				Fouls:          &awayFouls,
				ExpectedGoals:  &awayXG,
			},
		},
	}

	existingRows := []*Match{
		{ID: 1, ProviderID: int64Ptr(1001), Time: 1, HomeTeamGoals: 0, AwayTeamGoals: 0},
		{ID: 2, ProviderID: int64Ptr(1001), Time: 2, HomeTeamGoals: 0, AwayTeamGoals: 0},
		{ID: 3, ProviderID: int64Ptr(1001), Time: 3, HomeTeamGoals: 0, AwayTeamGoals: 0},
	}

	t.Run("updates match periods goals odds stats and marks finished", func(t *testing.T) {
		is := assert.New(t)
		must := require.New(t)

		var updated []*Match
		var finished []int64
		repo := &repositoryMock{
			findUnfinishedMatches: func(ctx context.Context, tournamentID uint, season string, limit int) ([]*Match, error) {
				return []*Match{unfinishedMatch, futureMatch}, nil
			},
			findMatchesByProviderID: func(ctx context.Context, providerID int64) ([]*Match, error) {
				return existingRows, nil
			},
			updateMatch: func(ctx context.Context, match *Match) error {
				updated = append(updated, match)
				return nil
			},
			updateMatchesStatus: func(ctx context.Context, providerID int64, status string) error {
				finished = append(finished, providerID)
				return nil
			},
		}
		prov := &providerMock{
			matchDetail: func(ctx context.Context, externalID int64) (provider.MatchData, error) {
				return detail, nil
			},
			matchGoals: func(ctx context.Context, externalID int64, homeTeamID int64) ([]provider.GoalEventData, error) {
				return goals, nil
			},
			matchOdds: func(ctx context.Context, externalID int64) (*provider.OddsData, error) {
				return odds, nil
			},
			matchStats: func(ctx context.Context, externalID int64, homeTeamID int64) ([]provider.PeriodStatsData, error) {
				return stats, nil
			},
		}

		svc := newTestService(repo, &tournamentRepositoryMock{findByID: func(ctx context.Context, id uint) (*tournament.Tournament, error) {
			return activeTournament(), nil
		}}, &teamsRepositoryMock{findByID: func(ctx context.Context, id uint) (*teams.Team, error) {
			return &teams.Team{ID: id, ProviderID: intPtr(int(id))}, nil
		}}, prov)

		output, err := svc.UpdateRound(context.Background(), UpdateRoundInput{TournamentID: 7})

		must.NoError(err)
		must.NotNil(output)
		is.Equal(uint(7), output.TournamentID)
		is.Equal(1, output.UpdatedMatches)
		is.Equal(1, output.SkippedMatches)
		is.Empty(output.FailedMatches)
		must.Len(updated, 3)
		is.Equal([]int64{1001}, finished)

		fullTime := updated[2]
		is.Equal(3, fullTime.Time)
		is.Equal(2, fullTime.HomeTeamGoals)
		is.Equal(1, fullTime.AwayTeamGoals)
		is.True(fullTime.Over25)
		is.True(fullTime.BTTS)
		is.True(fullTime.Occurrences)
		is.NotNil(fullTime.FirstToScore)
		is.Equal(2, *fullTime.FirstToScore)
		is.NotNil(fullTime.SecondToScore)
		is.Equal(1, *fullTime.SecondToScore)
		is.NotNil(fullTime.Goal1Minute)
		is.Equal(25, *fullTime.Goal1Minute)
		is.NotNil(fullTime.Goal2Minute)
		is.Equal(60, *fullTime.Goal2Minute)
		is.Equal(2.10, *fullTime.HomeTeamOdd)
		is.Equal(35, fullTime.HomeTeamPossession)
		is.Equal(4, fullTime.HomeTeamShotsOnTarget)
		is.Equal(11, fullTime.HomeTeamFouls)
		must.NotNil(fullTime.HomeTeamExpectedGoals)
		is.Equal(0.66, *fullTime.HomeTeamExpectedGoals)
		must.NotNil(fullTime.HomeTeamGoalsPerXG)
		is.Equal(3.03, *fullTime.HomeTeamGoalsPerXG)
		must.NotNil(fullTime.HomeTeamShotsPerGoal)
		is.Equal(5.5, *fullTime.HomeTeamShotsPerGoal)

		firstHalf := updated[0]
		is.Equal(1, firstHalf.Time)
		is.Equal(0, firstHalf.HomeTeamGoals)
		is.Equal(1, firstHalf.AwayTeamGoals)
	})

	t.Run("records provider failure per match without aborting others", func(t *testing.T) {
		is := assert.New(t)
		must := require.New(t)

		failingMatch := &Match{
			ID:            12,
			ProviderID:    int64Ptr(3001),
			TournamentID:  7,
			Season:        "2026",
			DateTimestamp: &pastTimestamp,
			Status:        "inplay",
			Time:          3,
			HomeTeamID:    130,
			AwayTeamID:    131,
		}

		var updatedCount int
		repo := &repositoryMock{
			findUnfinishedMatches: func(ctx context.Context, tournamentID uint, season string, limit int) ([]*Match, error) {
				return []*Match{failingMatch, unfinishedMatch}, nil
			},
			findMatchesByProviderID: func(ctx context.Context, providerID int64) ([]*Match, error) {
				return existingRows, nil
			},
			updateMatch: func(ctx context.Context, match *Match) error {
				updatedCount++
				return nil
			},
		}
		prov := &providerMock{
			matchDetail: func(ctx context.Context, externalID int64) (provider.MatchData, error) {
				if externalID == 3001 {
					return provider.MatchData{}, errors.New("apifootball: request failed")
				}
				return detail, nil
			},
			matchGoals: func(ctx context.Context, externalID int64, homeTeamID int64) ([]provider.GoalEventData, error) {
				return goals, nil
			},
			matchOdds: func(ctx context.Context, externalID int64) (*provider.OddsData, error) {
				return odds, nil
			},
			matchStats: func(ctx context.Context, externalID int64, homeTeamID int64) ([]provider.PeriodStatsData, error) {
				return nil, nil
			},
		}

		svc := newTestService(repo, &tournamentRepositoryMock{findByID: func(ctx context.Context, id uint) (*tournament.Tournament, error) {
			return activeTournament(), nil
		}}, &teamsRepositoryMock{findByID: func(ctx context.Context, id uint) (*teams.Team, error) {
			return &teams.Team{ID: id, ProviderID: intPtr(int(id))}, nil
		}}, prov)

		output, err := svc.UpdateRound(context.Background(), UpdateRoundInput{TournamentID: 7})

		must.NoError(err)
		is.Equal(1, output.UpdatedMatches)
		is.Equal(0, output.SkippedMatches)
		must.Len(output.FailedMatches, 1)
		is.Equal(int64(3001), output.FailedMatches[0].ProviderID)
		is.NotEmpty(output.FailedMatches[0].Error)
		is.Equal(3, updatedCount)
	})

	t.Run("records failure when home team has no provider id", func(t *testing.T) {
		is := assert.New(t)
		must := require.New(t)

		repo := &repositoryMock{
			findUnfinishedMatches: func(ctx context.Context, tournamentID uint, season string, limit int) ([]*Match, error) {
				return []*Match{unfinishedMatch}, nil
			},
		}

		svc := newTestService(repo, &tournamentRepositoryMock{findByID: func(ctx context.Context, id uint) (*tournament.Tournament, error) {
			return activeTournament(), nil
		}}, &teamsRepositoryMock{findByID: func(ctx context.Context, id uint) (*teams.Team, error) {
			return &teams.Team{ID: id}, nil
		}}, &providerMock{})

		output, err := svc.UpdateRound(context.Background(), UpdateRoundInput{TournamentID: 7})

		must.NoError(err)
		is.Equal(0, output.UpdatedMatches)
		must.Len(output.FailedMatches, 1)
	})

	t.Run("returns error when no unfinished matches available", func(t *testing.T) {
		must := require.New(t)

		repo := &repositoryMock{
			findUnfinishedMatches: func(ctx context.Context, tournamentID uint, season string, limit int) ([]*Match, error) {
				return nil, nil
			},
		}

		svc := newTestService(repo, &tournamentRepositoryMock{findByID: func(ctx context.Context, id uint) (*tournament.Tournament, error) {
			return activeTournament(), nil
		}}, &teamsRepositoryMock{}, &providerMock{})

		output, err := svc.UpdateRound(context.Background(), UpdateRoundInput{TournamentID: 7})

		must.Error(err)
		must.Nil(output)
		must.ErrorIs(err, ErrNoMatchesAvailable)
	})

	t.Run("returns error when tournament has no season", func(t *testing.T) {
		must := require.New(t)

		tt := activeTournament()
		tt.Season = nil

		svc := newTestService(&repositoryMock{}, &tournamentRepositoryMock{findByID: func(ctx context.Context, id uint) (*tournament.Tournament, error) {
			return tt, nil
		}}, &teamsRepositoryMock{}, &providerMock{})

		output, err := svc.UpdateRound(context.Background(), UpdateRoundInput{TournamentID: 7})

		must.Error(err)
		must.Nil(output)
		must.ErrorIs(err, ErrTournamentSeasonMissing)
	})
}

func TestService_ListRoundMatches(t *testing.T) {
	ctx := context.Background()

	homeName := "Gremio"
	awayName := "Corinthians"
	thirdHomeName := "Flamengo"
	thirdAwayName := "Palmeiras"
	firstTimestamp := int64(1750000000)
	secondTimestamp := int64(1750086400)
	thirdTimestamp := int64(1750172800)

	listedMatches := []*match.MatchEntity{
		{ID: 3, LeagueID: 7, Season: "2026", Round: 17, DateTimestamp: &thirdTimestamp, Status: "fulltime", HomeTeamID: 132, HomeTeamGoals: 1, AwayTeamID: 133, AwayTeamGoals: 1, HomeTeamName: &thirdHomeName, AwayTeamName: &thirdAwayName},
		{ID: 2, LeagueID: 7, Season: "2026", Round: 17, DateTimestamp: &secondTimestamp, Status: "notstarted", HomeTeamID: 134, HomeTeamGoals: 0, AwayTeamID: 135, AwayTeamGoals: 0},
		{ID: 1, LeagueID: 7, Season: "2026", Round: 17, DateTimestamp: &firstTimestamp, Status: "finished", HomeTeamID: 130, HomeTeamGoals: 2, AwayTeamID: 131, AwayTeamGoals: 1, HomeTeamName: &homeName, AwayTeamName: &awayName},
	}

	newListService := func(matchRepo match.Repository) Service {
		return NewService(&repositoryMock{}, &tournamentRepositoryMock{}, &teamsRepositoryMock{}, matchRepo, &providerMock{}, logger.NewLogger("error"))
	}

	t.Run("maps matches to flat dto ordered by date_timestamp asc", func(t *testing.T) {
		is := assert.New(t)
		must := require.New(t)

		repo := &matchRepositoryMock{
			listFn: func(ctx context.Context, filter match.MatchFilter, page int, pageSize int) ([]*match.MatchEntity, int64, error) {
				return listedMatches, int64(len(listedMatches)), nil
			},
		}

		svc := newListService(repo)
		outputs, err := svc.ListRoundMatches(ctx, ListRoundMatchesInput{TournamentID: 7, Season: "2026", Round: 17})

		must.NoError(err)
		must.Len(outputs, 3)
		is.Equal(uint(1), outputs[0].ID)
		is.Equal(uint(2), outputs[1].ID)
		is.Equal(uint(3), outputs[2].ID)

		first := outputs[0]
		is.Equal(17, first.Round)
		is.Equal("2026", first.Season)
		is.Equal(int64(1750000000), *first.DateTimestamp)
		is.Equal("finished", first.Status)
		is.Equal(uint(130), first.HomeTeamID)
		is.Equal("Gremio", *first.HomeTeamName)
		is.Equal(2, first.HomeTeamGoals)
		is.Equal(uint(131), first.AwayTeamID)
		is.Equal("Corinthians", *first.AwayTeamName)
		is.Equal(1, first.AwayTeamGoals)

		is.Nil(outputs[1].HomeTeamName)
		is.Nil(outputs[1].AwayTeamName)
	})

	t.Run("delegates tournament season and round filters to the match repository", func(t *testing.T) {
		is := assert.New(t)
		must := require.New(t)

		var received match.MatchFilter
		var page int
		repo := &matchRepositoryMock{
			listFn: func(ctx context.Context, filter match.MatchFilter, requestedPage int, pageSize int) ([]*match.MatchEntity, int64, error) {
				received = filter
				page = requestedPage
				return []*match.MatchEntity{}, 0, nil
			},
		}

		svc := newListService(repo)
		_, err := svc.ListRoundMatches(ctx, ListRoundMatchesInput{TournamentID: 7, Season: " 2026 ", Round: 17})

		must.NoError(err)
		must.NotNil(received.TournamentID)
		is.Equal(uint(7), *received.TournamentID)
		must.NotNil(received.Season)
		is.Equal("2026", *received.Season)
		must.NotNil(received.Round)
		is.Equal(17, *received.Round)
		is.Equal(1, page)
	})

	t.Run("returns empty slice without error when round has no matches", func(t *testing.T) {
		is := assert.New(t)
		must := require.New(t)

		repo := &matchRepositoryMock{
			listFn: func(ctx context.Context, filter match.MatchFilter, page int, pageSize int) ([]*match.MatchEntity, int64, error) {
				return []*match.MatchEntity{}, 0, nil
			},
		}

		svc := newListService(repo)
		outputs, err := svc.ListRoundMatches(ctx, ListRoundMatchesInput{TournamentID: 7, Season: "2026", Round: 17})

		must.NoError(err)
		is.NotNil(outputs)
		is.Empty(outputs)
	})

	t.Run("rejects season that is empty after trim without querying the repository", func(t *testing.T) {
		is := assert.New(t)

		repoCalls := 0
		repo := &matchRepositoryMock{
			listFn: func(ctx context.Context, filter match.MatchFilter, page int, pageSize int) ([]*match.MatchEntity, int64, error) {
				repoCalls++
				return []*match.MatchEntity{}, 0, nil
			},
		}

		svc := newListService(repo)
		outputs, err := svc.ListRoundMatches(ctx, ListRoundMatchesInput{TournamentID: 7, Season: "   ", Round: 17})

		is.ErrorIs(err, ErrInvalidSeason)
		is.Nil(outputs)
		is.Equal(0, repoCalls)
	})

	t.Run("propagates repository error", func(t *testing.T) {
		is := assert.New(t)

		repo := &matchRepositoryMock{
			listFn: func(ctx context.Context, filter match.MatchFilter, page int, pageSize int) ([]*match.MatchEntity, int64, error) {
				return nil, 0, match.ErrDatabaseError
			},
		}

		svc := newListService(repo)
		outputs, err := svc.ListRoundMatches(ctx, ListRoundMatchesInput{TournamentID: 7, Season: "2026", Round: 17})

		is.ErrorIs(err, match.ErrDatabaseError)
		is.Nil(outputs)
	})
}
