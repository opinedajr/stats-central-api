package analyse

import (
	"context"
	"math"
	"time"

	"github.com/opinedajr/stats-central-api/internal/match"
	"github.com/opinedajr/stats-central-api/internal/teams"
)

const (
	defaultLastN = 10
	maxLastN     = 50

	firstRound         = 1
	recentMatchesLimit = 10

	sideHomeTeam  = 1
	sideAwayTeam  = 2

	minuteGoal70 = 70
	minuteGoal45 = 46
	minuteGoal30 = 32
	minuteGoal20 = 21
)

type Service interface {
	TeamTournamentAnalysis(ctx context.Context, teamID uint, tournamentID uint, season string, lastN int) (AnalyseOutput, error)
	RecalculateTeamStats(ctx context.Context, input RecalculateStatsInput) (*RecalculateStatsOutput, error)
}

type analyseService struct {
	statsRepo   StatsRepository
	matchesRepo match.Repository
	teamsRepo   teams.Repository
}

var _ Service = (*analyseService)(nil)

func NewAnalyseService(statsRepo StatsRepository, matchesRepo match.Repository, teamsRepo teams.Repository) Service {
	return &analyseService{
		statsRepo:   statsRepo,
		matchesRepo: matchesRepo,
		teamsRepo:   teamsRepo,
	}
}

func (s *analyseService) TeamTournamentAnalysis(ctx context.Context, teamID uint, tournamentID uint, season string, lastN int) (AnalyseOutput, error) {
	if lastN <= 0 {
		lastN = defaultLastN
	}
	if lastN > maxLastN {
		lastN = maxLastN
	}

	preCalcStats, err := s.statsRepo.GetTeamStats(ctx, teamID, tournamentID, season)
	if err != nil {
		return AnalyseOutput{}, err
	}

	homeStats, err := s.matchesRepo.GetHomeStats(ctx, teamID, tournamentID, season)
	if err != nil {
		return AnalyseOutput{}, err
	}

	awayStats, err := s.matchesRepo.GetAwayStats(ctx, teamID, tournamentID, season)
	if err != nil {
		return AnalyseOutput{}, err
	}

	overallStats, err := s.matchesRepo.GetOverallStats(ctx, teamID, tournamentID, season)
	if err != nil {
		return AnalyseOutput{}, err
	}

	matches, err := s.matchesRepo.GetRecentMatches(ctx, teamID, tournamentID, season, lastN*3)
	if err != nil {
		return AnalyseOutput{}, err
	}

	homeMatches := filterHome(matches, teamID)
	awayMatches := filterAway(matches, teamID)

	recentOverall := buildRecentForm(ctx, matches, teamID, lastN, s.teamsRepo)
	recentHome := buildRecentForm(ctx, homeMatches, teamID, lastN, s.teamsRepo)
	recentAway := buildRecentForm(ctx, awayMatches, teamID, lastN, s.teamsRepo)

	return AnalyseOutput{
		TeamID:       teamID,
		TournamentID: tournamentID,
		Home: VenueContext{
			Stats:             mapVenueStats(homeStats, preCalcStats, "home"),
			RecentForm:        recentHome,
			RecentFormSummary: summarizeForm(recentHome),
		},
		Away: VenueContext{
			Stats:             mapVenueStats(awayStats, preCalcStats, "away"),
			RecentForm:        recentAway,
			RecentFormSummary: summarizeForm(recentAway),
		},
		Overall: VenueContext{
			Stats:             mapVenueStats(overallStats, preCalcStats, "overall"),
			RecentForm:        recentOverall,
			RecentFormSummary: summarizeForm(recentOverall),
		},
		CalculatedAt: time.Now(),
	}, nil
}

func (s *analyseService) RecalculateTeamStats(ctx context.Context, input RecalculateStatsInput) (*RecalculateStatsOutput, error) {
	pairs, err := s.statsRepo.ListRoundTeams(ctx, input.TournamentID, input.Season, firstRound)
	if err != nil {
		return nil, err
	}
	if len(pairs) == 0 {
		return nil, ErrNoTeamsToAnalyze
	}

	teamIDs := uniqueTeamIDs(pairs)
	for _, teamID := range teamIDs {
		stats, err := s.buildTeamStats(ctx, teamID, input)
		if err != nil {
			return nil, err
		}

		if err := s.statsRepo.UpsertTeamStats(ctx, stats); err != nil {
			return nil, err
		}
	}

	return &RecalculateStatsOutput{
		TournamentID: input.TournamentID,
		Season:       input.Season,
		Round:        input.Round,
		UpdatedTeams: len(teamIDs),
	}, nil
}

func uniqueTeamIDs(pairs []RoundTeams) []uint {
	seen := make(map[uint]struct{})
	ids := []uint{}

	for _, pair := range pairs {
		for _, id := range []uint{pair.HomeTeamID, pair.AwayTeamID} {
			if _, ok := seen[id]; ok {
				continue
			}
			seen[id] = struct{}{}
			ids = append(ids, id)
		}
	}

	return ids
}

func (s *analyseService) buildTeamStats(ctx context.Context, teamID uint, input RecalculateStatsInput) (*TeamStatsEntity, error) {
	averages, err := s.statsRepo.GetTeamAverages(ctx, TeamAveragesFilter{
		TeamID:       teamID,
		TournamentID: input.TournamentID,
		Season:       input.Season,
		Round:        input.Round,
	})
	if err != nil {
		return nil, err
	}

	fullHome, err := s.statsRepo.GetRecentMatches(ctx, TeamMatchesFilter{TeamID: teamID, Side: SideHome, TournamentID: input.TournamentID, Season: input.Season, Round: input.Round, Tempo: 3, Limit: recentMatchesLimit})
	if err != nil {
		return nil, err
	}
	fullAway, err := s.statsRepo.GetRecentMatches(ctx, TeamMatchesFilter{TeamID: teamID, Side: SideAway, TournamentID: input.TournamentID, Season: input.Season, Round: input.Round, Tempo: 3, Limit: recentMatchesLimit})
	if err != nil {
		return nil, err
	}
	fullEither, err := s.statsRepo.GetRecentMatches(ctx, TeamMatchesFilter{TeamID: teamID, Side: SideEither, TournamentID: input.TournamentID, Season: input.Season, Round: input.Round, Tempo: 3, Limit: recentMatchesLimit})
	if err != nil {
		return nil, err
	}
	htHome, err := s.statsRepo.GetRecentMatches(ctx, TeamMatchesFilter{TeamID: teamID, Side: SideHome, TournamentID: input.TournamentID, Season: input.Season, Round: input.Round, Tempo: 1, Limit: recentMatchesLimit})
	if err != nil {
		return nil, err
	}
	htAway, err := s.statsRepo.GetRecentMatches(ctx, TeamMatchesFilter{TeamID: teamID, Side: SideAway, TournamentID: input.TournamentID, Season: input.Season, Round: input.Round, Tempo: 1, Limit: recentMatchesLimit})
	if err != nil {
		return nil, err
	}
	htEither, err := s.statsRepo.GetRecentMatches(ctx, TeamMatchesFilter{TeamID: teamID, Side: SideEither, TournamentID: input.TournamentID, Season: input.Season, Round: input.Round, Tempo: 1, Limit: recentMatchesLimit})
	if err != nil {
		return nil, err
	}

	stats := &TeamStatsEntity{
		TeamID:   teamID,
		LeagueID: input.TournamentID,
		Season:   input.Season,

		AvgGoalsScoredHome:   floatPtr(round2(averages.GoalsScoredHome)),
		AvgGoalsConcededHome: floatPtr(round2(averages.GoalsConcededHome)),
		AvgGoalsScoredAway:   floatPtr(round2(averages.GoalsScoredAway)),
		AvgGoalsConcededAway: floatPtr(round2(averages.GoalsConcededAway)),

		AvgCornersScoredHome:   floatPtr(round2(averages.CornersScoredHome)),
		AvgCornersConcededHome: floatPtr(round2(averages.CornersConcededHome)),
		AvgCornersScoredAway:   floatPtr(round2(averages.CornersScoredAway)),
		AvgCornersConcededAway: floatPtr(round2(averages.CornersConcededAway)),
	}

	stats.AvgGoalsScored = floatPtr(round2((*stats.AvgGoalsScoredHome + *stats.AvgGoalsScoredAway) / 2))
	stats.AvgGoalsConceded = floatPtr(round2((*stats.AvgGoalsConcededHome + *stats.AvgGoalsConcededAway) / 2))
	stats.AvgCornersScored = floatPtr(round2((*stats.AvgCornersScoredHome + *stats.AvgCornersScoredAway) / 2))
	stats.AvgCornersConceded = floatPtr(round2((*stats.AvgCornersConcededHome + *stats.AvgCornersConcededAway) / 2))

	stats.FrequencyCorners85Home = floatPtr(flagFrequency(fullHome, func(m FlagMatch) int { return m.Cantos85 }))
	stats.FrequencyCorners85Away = floatPtr(flagFrequency(fullAway, func(m FlagMatch) int { return m.Cantos85 }))
	stats.FrequencyCorners85 = floatPtr(flagFrequency(fullEither, func(m FlagMatch) int { return m.Cantos85 }))

	stats.FrequencyBTTSHome = floatPtr(flagFrequency(fullHome, func(m FlagMatch) int { return m.Btts }))
	stats.FrequencyBTTSAway = floatPtr(flagFrequency(fullAway, func(m FlagMatch) int { return m.Btts }))
	stats.FrequencyBTTS = floatPtr(flagFrequency(fullEither, func(m FlagMatch) int { return m.Btts }))

	stats.FrequencyOver15Home = floatPtr(flagFrequency(fullHome, func(m FlagMatch) int { return m.Over15 }))
	stats.FrequencyOver15Away = floatPtr(flagFrequency(fullAway, func(m FlagMatch) int { return m.Over15 }))
	stats.FrequencyOver15 = floatPtr(flagFrequency(fullEither, func(m FlagMatch) int { return m.Over15 }))

	stats.FrequencyOver25Home = floatPtr(flagFrequency(fullHome, func(m FlagMatch) int { return m.Over25 }))
	stats.FrequencyOver25Away = floatPtr(flagFrequency(fullAway, func(m FlagMatch) int { return m.Over25 }))
	stats.FrequencyOver25 = floatPtr(flagFrequency(fullEither, func(m FlagMatch) int { return m.Over25 }))

	stats.FrequencyOver35Home = floatPtr(flagFrequency(fullHome, func(m FlagMatch) int { return m.Over35 }))
	stats.FrequencyOver35Away = floatPtr(flagFrequency(fullAway, func(m FlagMatch) int { return m.Over35 }))
	stats.FrequencyOver35 = floatPtr(flagFrequency(fullEither, func(m FlagMatch) int { return m.Over35 }))

	stats.FrequencyFirstToScoreHome = floatPtr(firstToScoreFrequency(fullHome, sideHomeTeam))
	stats.FrequencyFirstToScoreAway = floatPtr(firstToScoreFrequency(fullAway, sideAwayTeam))

	stats.FrequencyGoal70Home = floatPtr(goalBeforeFrequency(fullHome, sideHomeTeam, minuteGoal70))
	stats.FrequencyGoal70Away = floatPtr(goalBeforeFrequency(fullAway, sideAwayTeam, minuteGoal70))
	stats.FrequencyGoal45Home = floatPtr(goalBeforeFrequency(fullHome, sideHomeTeam, minuteGoal45))
	stats.FrequencyGoal45Away = floatPtr(goalBeforeFrequency(fullAway, sideAwayTeam, minuteGoal45))
	stats.FrequencyGoal30Home = floatPtr(goalBeforeFrequency(fullHome, sideHomeTeam, minuteGoal30))
	stats.FrequencyGoal30Away = floatPtr(goalBeforeFrequency(fullAway, sideAwayTeam, minuteGoal30))
	stats.FrequencyGoal20Home = floatPtr(goalBeforeFrequency(fullHome, sideHomeTeam, minuteGoal20))
	stats.FrequencyGoal20Away = floatPtr(goalBeforeFrequency(fullAway, sideAwayTeam, minuteGoal20))

	stats.FrequencyOver05HTHome = floatPtr(flagFrequency(htHome, func(m FlagMatch) int { return m.Over05 }))
	stats.FrequencyOver05HTAway = floatPtr(flagFrequency(htAway, func(m FlagMatch) int { return m.Over05 }))
	stats.FrequencyOver05HT = floatPtr(flagFrequency(htEither, func(m FlagMatch) int { return m.Over05 }))

	stats.FrequencyOver15HTHome = floatPtr(flagFrequency(htHome, func(m FlagMatch) int { return m.Over15 }))
	stats.FrequencyOver15HTAway = floatPtr(flagFrequency(htAway, func(m FlagMatch) int { return m.Over15 }))
	stats.FrequencyOver15HT = floatPtr(flagFrequency(htEither, func(m FlagMatch) int { return m.Over15 }))

	return stats, nil
}

func flagFrequency(matches []FlagMatch, value func(FlagMatch) int) float64 {
	if len(matches) == 0 {
		return 0
	}

	total := 0
	for _, m := range matches {
		total += value(m)
	}

	return round2(float64(total) / float64(len(matches)))
}

func firstToScoreFrequency(matches []FlagMatch, side int) float64 {
	if len(matches) == 0 {
		return 0
	}

	count := 0
	for _, m := range matches {
		if m.PrimeiroMarcar != nil && *m.PrimeiroMarcar == side {
			count++
		}
	}

	return round2(float64(count) / float64(len(matches)))
}

func goalBeforeFrequency(matches []FlagMatch, side int, minute int) float64 {
	if len(matches) == 0 {
		return 0
	}

	count := 0
	for _, m := range matches {
		scoredFirst := m.PrimeiroMarcar != nil && *m.PrimeiroMarcar == side && m.MinutoGol1 < minute
		scoredSecond := m.SegundoMarcar != nil && *m.SegundoMarcar == side && m.MinutoGol2 < minute
		if scoredFirst || scoredSecond {
			count++
		}
	}

	return round2(float64(count) / float64(len(matches)))
}

func round2(v float64) float64 {
	return math.Round(v*100) / 100
}

func floatPtr(v float64) *float64 {
	return &v
}

func filterHome(matches []*match.MatchEntity, teamID uint) []*match.MatchEntity {	home := make([]*match.MatchEntity, 0)
	for _, m := range matches {
		if m.HomeTeamID == teamID {
			home = append(home, m)
		}
	}
	return home
}

func filterAway(matches []*match.MatchEntity, teamID uint) []*match.MatchEntity {
	away := make([]*match.MatchEntity, 0)
	for _, m := range matches {
		if m.AwayTeamID == teamID {
			away = append(away, m)
		}
	}
	return away
}

func buildRecentForm(ctx context.Context, matches []*match.MatchEntity, targetTeamID uint, limit int, teamsRepo teams.Repository) []FormEntry {
	if len(matches) > limit {
		matches = matches[:limit]
	}

	entries := make([]FormEntry, 0, len(matches))

	for _, m := range matches {
		var result string
		var homeScore, awayScore int
		var venue string

		if targetTeamID == m.HomeTeamID {
			homeScore = m.HomeTeamGoals
			awayScore = m.AwayTeamGoals
			venue = "home"

			if homeScore > awayScore {
				result = "W"
			} else if homeScore == awayScore {
				result = "D"
			} else {
				result = "L"
			}
		} else {
			homeScore = m.HomeTeamGoals
			awayScore = m.AwayTeamGoals
			venue = "away"

			if awayScore > homeScore {
				result = "W"
			} else if awayScore == homeScore {
				result = "D"
			} else {
				result = "L"
			}
		}

		homeTeam, _ := teamsRepo.FindByID(ctx, m.HomeTeamID)
		awayTeam, _ := teamsRepo.FindByID(ctx, m.AwayTeamID)

		homeName := ""
		if homeTeam != nil {
			homeName = homeTeam.Name
		}

		awayName := ""
		if awayTeam != nil {
			awayName = awayTeam.Name
		}

		var date time.Time
		if m.DateTimestamp != nil {
			date = time.Unix(*m.DateTimestamp, 0)
		}

		entries = append(entries, FormEntry{
			MatchID:       m.ID,
			Result:        result,
			HomeID:        m.HomeTeamID,
			HomeName:      homeName,
			AwayID:        m.AwayTeamID,
			AwayName:      awayName,
			HomeScore:     homeScore,
			AwayScore:     awayScore,
			Venue:         venue,
			HomeOdd:       m.HomeTeamOdd,
			AwayOdd:       m.AwayTeamOdd,
			DrawOdd:       m.DrawOdd,
			FirstToScore:  m.FirstToScore,
			SecondToScore: m.SecondToScore,
			ThirdToScore:  m.ThirdToScore,
			Goal1Minute:   m.Goal1Minute,
			Goal2Minute:   m.Goal2Minute,
			Goal3Minute:   m.Goal3Minute,
			Date:          date,
		})
	}

	return entries
}

func mapVenueStats(calcStats match.VenueStatsEntity, preCalcStats *TeamStatsEntity, venue string) VenueStats {
	winRate := 0.0
	if calcStats.MatchesPlayed > 0 {
		winRate = float64(calcStats.Wins) / float64(calcStats.MatchesPlayed)
	}

	result := VenueStats{
		MatchesPlayed: calcStats.MatchesPlayed,
		Wins:          calcStats.Wins,
		Draws:         calcStats.Draws,
		Losses:        calcStats.Losses,
		GoalsFor:      calcStats.GoalsFor,
		GoalsAgainst:  calcStats.GoalsAgainst,
		WinRate:       winRate,
	}

	switch venue {
	case "home":
		result.AvgGoalsScored = preCalcStats.AvgGoalsScoredHome
		result.AvgGoalsConceded = preCalcStats.AvgGoalsConcededHome
		result.AvgCornersScored = preCalcStats.AvgCornersScoredHome
		result.AvgCornersConceded = preCalcStats.AvgCornersConcededHome
		result.FrequencyBTTS = preCalcStats.FrequencyBTTSHome
		result.FrequencyOver05HT = preCalcStats.FrequencyOver05HTHome
		result.FrequencyOver15HT = preCalcStats.FrequencyOver15HTHome
		result.FrequencyOver15 = preCalcStats.FrequencyOver15Home
		result.FrequencyOver25 = preCalcStats.FrequencyOver25Home
		result.FrequencyOver35 = preCalcStats.FrequencyOver35Home
		result.FrequencyCorners85 = preCalcStats.FrequencyCorners85Home
		result.FrequencyFirstToScore = preCalcStats.FrequencyFirstToScoreHome
		result.FrequencyGoal20 = preCalcStats.FrequencyGoal20Home
		result.FrequencyGoal45 = preCalcStats.FrequencyGoal45Home
		result.FrequencyGoal70 = preCalcStats.FrequencyGoal70Home
	case "away":
		result.AvgGoalsScored = preCalcStats.AvgGoalsScoredAway
		result.AvgGoalsConceded = preCalcStats.AvgGoalsConcededAway
		result.AvgCornersScored = preCalcStats.AvgCornersScoredAway
		result.AvgCornersConceded = preCalcStats.AvgCornersConcededAway
		result.FrequencyBTTS = preCalcStats.FrequencyBTTSAway
		result.FrequencyOver05HT = preCalcStats.FrequencyOver05HTAway
		result.FrequencyOver15HT = preCalcStats.FrequencyOver15HTAway
		result.FrequencyOver15 = preCalcStats.FrequencyOver15Away
		result.FrequencyOver25 = preCalcStats.FrequencyOver25Away
		result.FrequencyOver35 = preCalcStats.FrequencyOver35Away
		result.FrequencyCorners85 = preCalcStats.FrequencyCorners85Away
		result.FrequencyFirstToScore = preCalcStats.FrequencyFirstToScoreAway
		result.FrequencyGoal20 = preCalcStats.FrequencyGoal20Away
		result.FrequencyGoal45 = preCalcStats.FrequencyGoal45Away
		result.FrequencyGoal70 = preCalcStats.FrequencyGoal70Away
	default:
		result.AvgGoalsScored = preCalcStats.AvgGoalsScored
		result.AvgGoalsConceded = preCalcStats.AvgGoalsConceded
		result.AvgCornersScored = preCalcStats.AvgCornersScored
		result.AvgCornersConceded = preCalcStats.AvgCornersConceded
		result.FrequencyBTTS = preCalcStats.FrequencyBTTS
		result.FrequencyOver05HT = preCalcStats.FrequencyOver05HT
		result.FrequencyOver15HT = preCalcStats.FrequencyOver15HT
		result.FrequencyOver15 = preCalcStats.FrequencyOver15
		result.FrequencyOver25 = preCalcStats.FrequencyOver25
		result.FrequencyOver35 = preCalcStats.FrequencyOver35
		result.FrequencyCorners85 = preCalcStats.FrequencyCorners85
	}

	return result
}

func summarizeForm(form []FormEntry) FormSummary {
	summary := FormSummary{}

	for _, entry := range form {
		summary.MatchesAnalyzed++
		summary.GoalsFor += entry.HomeScore
		summary.GoalsAgainst += entry.AwayScore

		switch entry.Result {
		case "W":
			summary.Wins++
		case "D":
			summary.Draws++
		default:
			summary.Losses++
		}
	}

	return summary
}
