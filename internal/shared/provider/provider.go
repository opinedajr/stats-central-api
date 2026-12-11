package provider

import "context"

const (
	SideHome = 1
	SideAway = 2
)

type Status string

const (
	StatusNotStarted Status = "notstarted"
	StatusInPlay     Status = "inplay"
	StatusFinished   Status = "finished"
	StatusPostponed  Status = "postponed"
	StatusCanceled   Status = "canceled"
	StatusAbandoned  Status = "abandoned"
)

type TeamData struct {
	ExternalID int64
	Name       string
	Country    string
}

type ScoreData struct {
	FirstHalf *int
	FullTime  *int
}

type MatchData struct {
	ExternalID     int64
	Round          int
	StartTimestamp int64
	Status         Status
	HomeTeam       TeamData
	AwayTeam       TeamData
	HomeScore      ScoreData
	AwayScore      ScoreData
}

type TeamStatsData struct {
	Possession     *int
	ShotsOnTarget  *int
	ShotsOffTarget *int
	Corners        *int
	Offsides       *int
	Fouls          *int
	ExpectedGoals  *float64
}

type PeriodStatsData struct {
	Period int
	Home   TeamStatsData
	Away   TeamStatsData
}

type GoalEventData struct {
	Minute int
	Side   int
}

type OddsData struct {
	HomeWin          *float64
	Draw             *float64
	AwayWin          *float64
	Over15           *float64
	Over25           *float64
	Under25          *float64
	BothTeamsToScore *float64
}

type Provider interface {
	RoundMatches(ctx context.Context, leagueID int64, seasonID int64, round int) ([]MatchData, error)
	MatchDetail(ctx context.Context, externalID int64) (MatchData, error)
	MatchStats(ctx context.Context, externalID int64, homeTeamID int64) ([]PeriodStatsData, error)
	MatchGoals(ctx context.Context, externalID int64, homeTeamID int64) ([]GoalEventData, error)
	MatchOdds(ctx context.Context, externalID int64) (*OddsData, error)
}
