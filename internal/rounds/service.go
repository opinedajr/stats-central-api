package rounds

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"math"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/opinedajr/stats-central-api/internal/match"
	"github.com/opinedajr/stats-central-api/internal/shared/logger"
	"github.com/opinedajr/stats-central-api/internal/shared/provider"
	"github.com/opinedajr/stats-central-api/internal/teams"
	"github.com/opinedajr/stats-central-api/internal/tournament"
)

const (
	matchConcurrency = 5
	matchBatchLimit  = 30
	statusFulltime   = "fulltime"
	statusFinished   = "finished"
	statusNotStarted = "notstarted"
	roundListPage    = 1
	roundListSize    = 100
)

type Service interface {
	ImportRound(ctx context.Context, input ImportRoundInput) (*ImportRoundOutput, error)
	UpdateRound(ctx context.Context, input UpdateRoundInput) (*UpdateRoundOutput, error)
	ListRoundMatches(ctx context.Context, input ListRoundMatchesInput) ([]*RoundMatchOutput, error)
}

type service struct {
	repo        Repository
	tournaments tournament.Repository
	teamsRepo   teams.Repository
	matches     match.Repository
	provider    provider.Provider
	logger      logger.Logger
}

var _ Service = (*service)(nil)

func NewService(repo Repository, tournaments tournament.Repository, teamsRepo teams.Repository, matches match.Repository, prov provider.Provider, log logger.Logger) Service {
	return &service{
		repo:        repo,
		tournaments: tournaments,
		teamsRepo:   teamsRepo,
		matches:     matches,
		provider:    prov,
		logger:      log,
	}
}

func (s *service) ImportRound(ctx context.Context, input ImportRoundInput) (*ImportRoundOutput, error) {
	tt, err := s.tournaments.FindByID(ctx, input.TournamentID)
	if err != nil {
		s.logger.Error(ctx, "tournament not found", "error", err, "tournament_id", input.TournamentID)
		return nil, err
	}
	if tt.ProviderID == nil || tt.ProviderSeasonID == nil {
		s.logger.Error(ctx, "tournament missing provider configuration", "tournament_id", input.TournamentID)
		return nil, ErrTournamentMissingProvider
	}
	if tt.Season == nil {
		s.logger.Error(ctx, "tournament season not set", "tournament_id", input.TournamentID)
		return nil, ErrTournamentSeasonMissing
	}

	matches, err := s.provider.RoundMatches(ctx, int64(*tt.ProviderID), int64(*tt.ProviderSeasonID), input.Round)
	if err != nil {
		s.logger.Error(ctx, "failed to fetch round matches", "error", err, "tournament_id", tt.ID, "round", input.Round)
		return nil, err
	}

	output := &ImportRoundOutput{
		TournamentID: tt.ID,
		Round:        input.Round,
	}

	totalActive := 0
	notStarted := 0

	for _, match := range matches {
		if match.Status == provider.StatusCanceled || match.Status == provider.StatusPostponed {
			output.SkippedMatches++
			continue
		}

		totalActive++
		if match.Status == provider.StatusNotStarted {
			notStarted++
		}

		odds, err := s.provider.MatchOdds(ctx, match.ExternalID)
		if err != nil {
			s.logger.Warn(ctx, "failed to fetch match odds", "error", err, "provider_id", match.ExternalID)
			odds = nil
		}

		rows, err := s.buildMatchRows(ctx, tt, match, odds)
		if err != nil {
			s.logger.Error(ctx, "failed to build match rows", "error", err, "provider_id", match.ExternalID)
			return nil, err
		}

		if len(rows) == 0 {
			output.SkippedMatches++
			continue
		}

		if err := s.repo.CreateMatches(ctx, rows); err != nil {
			s.logger.Error(ctx, "failed to create matches", "error", err, "provider_id", match.ExternalID)
			return nil, err
		}

		output.ImportedMatches++
	}

	if notStarted < totalActive {
		if err := s.repo.UpdateTournamentRound(ctx, tt.ID, input.Round+1); err != nil {
			s.logger.Error(ctx, "failed to advance tournament round", "error", err, "tournament_id", tt.ID)
			return nil, err
		}
		output.RoundAdvanced = true
	}

	s.logger.Info(ctx, "round imported",
		"tournament_id", tt.ID,
		"round", input.Round,
		"imported_matches", output.ImportedMatches,
		"skipped_matches", output.SkippedMatches,
		"round_advanced", output.RoundAdvanced,
		"outcome", "success")

	return output, nil
}

func (s *service) buildMatchRows(ctx context.Context, tt *tournament.Tournament, match provider.MatchData, odds *provider.OddsData) ([]*Match, error) {
	homeTeamID, err := s.repo.FindOrCreateTeamByProviderID(ctx, match.HomeTeam.ExternalID, match.HomeTeam.Name, match.HomeTeam.Country)
	if err != nil {
		return nil, err
	}

	awayTeamID, err := s.repo.FindOrCreateTeamByProviderID(ctx, match.AwayTeam.ExternalID, match.AwayTeam.Name, match.AwayTeam.Country)
	if err != nil {
		return nil, err
	}

	status := statusFulltime
	if match.Status != provider.StatusFinished {
		status = string(match.Status)
	}

	scores := periodScores(match)
	if match.Status != provider.StatusFinished {
		scores = matchPeriods{}
	}

	base := &Match{
		ProviderID:    &match.ExternalID,
		TournamentID:  tt.ID,
		Season:        *tt.Season,
		Round:         match.Round,
		DateTimestamp: &match.StartTimestamp,
		Status:        status,
		HomeTeamID:    homeTeamID,
		AwayTeamID:    awayTeamID,
	}

	var rows []*Match
	for _, period := range []struct {
		time  int
		goals teamGoals
	}{
		{time: 1, goals: scores.firstHalf},
		{time: 2, goals: scores.secondHalf},
		{time: 3, goals: scores.fullTime},
	} {
		existing, err := s.repo.FindMatchByProviderAndTime(ctx, match.ExternalID, period.time)
		if err != nil && !errors.Is(err, ErrMatchNotFound) {
			return nil, err
		}
		if existing != nil {
			continue
		}

		row := *base
		row.Time = period.time
		row.HomeTeamGoals = period.goals.home
		row.AwayTeamGoals = period.goals.away
		row.Over05, row.Over15, row.Over25, row.Over35, row.Over45 = overFlags(period.goals.home, period.goals.away)
		row.BTTS = bothTeamsScored(period.goals.home, period.goals.away)

		if period.time == 3 {
			applyOdds(&row, odds)
		}

		rows = append(rows, &row)
	}

	return rows, nil
}

func (s *service) UpdateRound(ctx context.Context, input UpdateRoundInput) (*UpdateRoundOutput, error) {
	tt, err := s.tournaments.FindByID(ctx, input.TournamentID)
	if err != nil {
		s.logger.Error(ctx, "tournament not found", "error", err, "tournament_id", input.TournamentID)
		return nil, err
	}
	if tt.Season == nil {
		s.logger.Error(ctx, "tournament season not set", "tournament_id", input.TournamentID)
		return nil, ErrTournamentSeasonMissing
	}

	unfinished, err := s.repo.FindUnfinishedMatches(ctx, tt.ID, *tt.Season, matchBatchLimit)
	if err != nil {
		s.logger.Error(ctx, "failed to find unfinished matches", "error", err, "tournament_id", tt.ID)
		return nil, err
	}
	if len(unfinished) == 0 {
		s.logger.Warn(ctx, "no matches available to update", "tournament_id", tt.ID)
		return nil, ErrNoMatchesAvailable
	}

	output := &UpdateRoundOutput{
		TournamentID:  tt.ID,
		FailedMatches: []FailedMatch{},
	}

	var mu sync.Mutex
	var wg sync.WaitGroup
	semaphore := make(chan struct{}, matchConcurrency)
	now := time.Now().Unix()

	for _, match := range unfinished {
		if match.Status == statusNotStarted && match.DateTimestamp != nil && now < *match.DateTimestamp {
			output.SkippedMatches++
			continue
		}

		wg.Add(1)
		semaphore <- struct{}{}

		go func(match *Match) {
			defer wg.Done()
			defer func() { <-semaphore }()

			if err := s.updateMatch(ctx, tt, match); err != nil {
				providerID := int64(0)
				if match.ProviderID != nil {
					providerID = *match.ProviderID
				}
				s.logger.Error(ctx, "failed to update match", "error", err, "provider_id", providerID)

				mu.Lock()
				output.FailedMatches = append(output.FailedMatches, FailedMatch{ProviderID: providerID, Error: err.Error()})
				mu.Unlock()
				return
			}

			mu.Lock()
			output.UpdatedMatches++
			mu.Unlock()
		}(match)
	}

	wg.Wait()

	s.logger.Info(ctx, "round updated",
		"tournament_id", tt.ID,
		"updated_matches", output.UpdatedMatches,
		"skipped_matches", output.SkippedMatches,
		"failed_matches", len(output.FailedMatches),
		"outcome", "success")

	return output, nil
}

func (s *service) updateMatch(ctx context.Context, tt *tournament.Tournament, match *Match) error {
	if match.ProviderID == nil {
		return fmt.Errorf("%w: match %d", ErrMatchMissingProvider, match.ID)
	}

	homeTeam, err := s.teamsRepo.FindByID(ctx, match.HomeTeamID)
	if err != nil {
		return err
	}
	if homeTeam.ProviderID == nil {
		return fmt.Errorf("%w: team %d", ErrTeamMissingProvider, match.HomeTeamID)
	}

	detail, err := s.provider.MatchDetail(ctx, *match.ProviderID)
	if err != nil {
		return err
	}

	goals, err := s.provider.MatchGoals(ctx, *match.ProviderID, int64(*homeTeam.ProviderID))
	if err != nil {
		return err
	}

	odds, err := s.provider.MatchOdds(ctx, *match.ProviderID)
	if err != nil {
		return err
	}

	var stats []provider.PeriodStatsData
	if tt.Stats {
		stats, err = s.provider.MatchStats(ctx, *match.ProviderID, int64(*homeTeam.ProviderID))
		if err != nil {
			return err
		}
	}

	rows, err := s.repo.FindMatchesByProviderID(ctx, *match.ProviderID)
	if err != nil {
		return err
	}

	scores := periodScores(detail)

	for _, row := range rows {
		periodGoals := scores.period(row.Time)

		row.HomeTeamGoals = periodGoals.home
		row.AwayTeamGoals = periodGoals.away
		row.Over05, row.Over15, row.Over25, row.Over35, row.Over45 = overFlags(periodGoals.home, periodGoals.away)
		row.BTTS = bothTeamsScored(periodGoals.home, periodGoals.away)

		if row.Time == 3 {
			applyGoalEvents(row, goals)
			applyOdds(row, odds)
		}

		applyStats(row, stats, periodGoals)

		if err := s.repo.UpdateMatch(ctx, row); err != nil {
			return err
		}
	}

	if detail.Status == provider.StatusFinished {
		if err := s.repo.UpdateMatchesStatusByProvider(ctx, *match.ProviderID, statusFinished); err != nil {
			return err
		}
	}

	return nil
}

type teamGoals struct {
	home int
	away int
}

type matchPeriods struct {
	firstHalf  teamGoals
	secondHalf teamGoals
	fullTime   teamGoals
}

func (p matchPeriods) period(time int) teamGoals {
	switch time {
	case 1:
		return p.firstHalf
	case 2:
		return p.secondHalf
	default:
		return p.fullTime
	}
}

func periodScores(match provider.MatchData) matchPeriods {
	firstHalfHome := scoreValue(match.HomeScore.FirstHalf)
	firstHalfAway := scoreValue(match.AwayScore.FirstHalf)
	fullTimeHome := scoreValue(match.HomeScore.FullTime)
	fullTimeAway := scoreValue(match.AwayScore.FullTime)

	return matchPeriods{
		firstHalf:  teamGoals{home: firstHalfHome, away: firstHalfAway},
		secondHalf: teamGoals{home: fullTimeHome - firstHalfHome, away: fullTimeAway - firstHalfAway},
		fullTime:   teamGoals{home: fullTimeHome, away: fullTimeAway},
	}
}

func scoreValue(value *int) int {
	if value == nil {
		return 0
	}
	return *value
}

func overFlags(home int, away int) (bool, bool, bool, bool, bool) {
	total := home + away
	return total >= 1, total >= 2, total >= 3, total >= 4, total >= 5
}

func bothTeamsScored(home int, away int) bool {
	return home > 0 && away > 0
}

func applyGoalEvents(row *Match, goals []provider.GoalEventData) {
	if len(goals) == 0 {
		return
	}

	row.Occurrences = true

	markers := []**int{&row.FirstToScore, &row.SecondToScore, &row.ThirdToScore}
	minutes := []**int{&row.Goal1Minute, &row.Goal2Minute, &row.Goal3Minute}

	limit := len(goals)
	if limit > 3 {
		limit = 3
	}

	for i := 0; i < limit; i++ {
		marker := goals[i].Side
		minute := goals[i].Minute

		*markers[i] = &marker
		*minutes[i] = &minute
	}
}

func applyOdds(row *Match, odds *provider.OddsData) {
	if odds == nil {
		return
	}

	row.HomeTeamOdd = odds.HomeWin
	row.DrawOdd = odds.Draw
	row.AwayTeamOdd = odds.AwayWin
	row.Over15Odd = odds.Over15
	row.Over25Odd = odds.Over25
	row.Under25Odd = odds.Under25
	row.BTTSOdd = odds.BothTeamsToScore
}

func applyStats(row *Match, stats []provider.PeriodStatsData, goals teamGoals) {
	for _, period := range stats {
		if period.Period != row.Time {
			continue
		}

		row.HomeTeamPossession = statInt(period.Home.Possession)
		row.HomeTeamShotsOnTarget = statInt(period.Home.ShotsOnTarget)
		row.HomeTeamShotsOffTarget = statInt(period.Home.ShotsOffTarget)
		row.HomeTeamCorners = statInt(period.Home.Corners)
		row.HomeTeamOffsides = statInt(period.Home.Offsides)
		row.HomeTeamFouls = statInt(period.Home.Fouls)
		row.HomeTeamExpectedGoals = period.Home.ExpectedGoals

		row.AwayTeamPossession = statInt(period.Away.Possession)
		row.AwayTeamShotsOnTarget = statInt(period.Away.ShotsOnTarget)
		row.AwayTeamShotsOffTarget = statInt(period.Away.ShotsOffTarget)
		row.AwayTeamCorners = statInt(period.Away.Corners)
		row.AwayTeamOffsides = statInt(period.Away.Offsides)
		row.AwayTeamFouls = statInt(period.Away.Fouls)
		row.AwayTeamExpectedGoals = period.Away.ExpectedGoals

		row.HomeTeamGoalsPerXG = goalsPerXG(goals.home, period.Home.ExpectedGoals)
		row.AwayTeamGoalsPerXG = goalsPerXG(goals.away, period.Away.ExpectedGoals)
		row.HomeTeamShotsPerGoal = shotsPerGoal(row.HomeTeamShotsOnTarget+row.HomeTeamShotsOffTarget, goals.home)
		row.AwayTeamShotsPerGoal = shotsPerGoal(row.AwayTeamShotsOnTarget+row.AwayTeamShotsOffTarget, goals.away)
		row.HomeTeamShotsOnTargetPerGoal = shotsPerGoal(row.HomeTeamShotsOnTarget, goals.home)
		row.AwayTeamShotsOnTargetPerGoal = shotsPerGoal(row.AwayTeamShotsOnTarget, goals.away)
	}
}

func statInt(value *int) int {
	if value == nil {
		return 0
	}
	return *value
}

func goalsPerXG(goals int, xg *float64) *float64 {
	if xg == nil || *xg <= 0 {
		return nil
	}

	ratio := round2(float64(goals) / *xg)
	return &ratio
}

func shotsPerGoal(shots int, goals int) *float64 {
	ratio := 0.0
	if goals > 0 {
		ratio = round2(float64(shots) / float64(goals))
	}
	return &ratio
}

func round2(value float64) float64 {
	return math.Round(value*100) / 100
}

func (s *service) ListRoundMatches(ctx context.Context, input ListRoundMatchesInput) ([]*RoundMatchOutput, error) {
	season := strings.TrimSpace(input.Season)
	if season == "" {
		return nil, ErrInvalidSeason
	}

	matches, _, err := s.matches.List(ctx, match.MatchFilter{
		TournamentID: &input.TournamentID,
		Season:       &season,
		Round:        &input.Round,
	}, roundListPage, roundListSize)
	if err != nil {
		return nil, err
	}

	slices.SortStableFunc(matches, func(a *match.MatchEntity, b *match.MatchEntity) int {
		return cmp.Compare(matchTimestamp(a), matchTimestamp(b))
	})

	outputs := make([]*RoundMatchOutput, len(matches))
	for i, m := range matches {
		outputs[i] = &RoundMatchOutput{
			ID:            m.ID,
			Round:         m.Round,
			Season:        m.Season,
			DateTimestamp: m.DateTimestamp,
			Status:        m.Status,
			HomeTeamID:    m.HomeTeamID,
			HomeTeamName:  m.HomeTeamName,
			HomeTeamGoals: m.HomeTeamGoals,
			AwayTeamID:    m.AwayTeamID,
			AwayTeamName:  m.AwayTeamName,
			AwayTeamGoals: m.AwayTeamGoals,
		}
	}

	return outputs, nil
}

func matchTimestamp(m *match.MatchEntity) int64 {
	if m.DateTimestamp == nil {
		return 0
	}
	return *m.DateTimestamp
}
