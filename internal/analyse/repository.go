package analyse

import "context"

type MatchSide string

const (
	SideHome   MatchSide = "home"
	SideAway   MatchSide = "away"
	SideEither MatchSide = "either"
)

type RoundTeams struct {
	HomeTeamID uint `gorm:"column:time_mandante_id"`
	AwayTeamID uint `gorm:"column:time_visitante_id"`
}

type TeamAveragesFilter struct {
	TeamID       uint
	TournamentID uint
	Season       string
	Round        int
}

type TeamAverages struct {
	GoalsScoredHome     float64 `gorm:"column:goals_scored_home"`
	GoalsConcededHome   float64 `gorm:"column:goals_conceded_home"`
	GoalsScoredAway     float64 `gorm:"column:goals_scored_away"`
	GoalsConcededAway   float64 `gorm:"column:goals_conceded_away"`
	CornersScoredHome   float64 `gorm:"column:corners_scored_home"`
	CornersConcededHome float64 `gorm:"column:corners_conceded_home"`
	CornersScoredAway   float64 `gorm:"column:corners_scored_away"`
	CornersConcededAway float64 `gorm:"column:corners_conceded_away"`
}

type TeamMatchesFilter struct {
	TeamID       uint
	Side         MatchSide
	TournamentID uint
	Season       string
	Round        int
	Tempo        int
	Limit        int
}

type FlagMatch struct {
	Rodada         int   `gorm:"column:rodada"`
	Over05         int   `gorm:"column:over05"`
	Over15         int   `gorm:"column:over15"`
	Over25         int   `gorm:"column:over25"`
	Over35         int   `gorm:"column:over35"`
	Btts           int   `gorm:"column:btts"`
	Cantos85       int   `gorm:"column:cantos85"`
	PrimeiroMarcar *int  `gorm:"column:primeiro_marcar"`
	SegundoMarcar  *int  `gorm:"column:segundo_marcar"`
	MinutoGol1     int   `gorm:"column:minuto_gol1"`
	MinutoGol2     int   `gorm:"column:minuto_gol2"`
}

type StatsRepository interface {
	GetTeamStats(ctx context.Context, teamID uint, tournamentID uint, season string) (*TeamStatsEntity, error)
	ListRoundTeams(ctx context.Context, tournamentID uint, season string, round int) ([]RoundTeams, error)
	GetTeamAverages(ctx context.Context, filter TeamAveragesFilter) (*TeamAverages, error)
	GetRecentMatches(ctx context.Context, filter TeamMatchesFilter) ([]FlagMatch, error)
	UpsertTeamStats(ctx context.Context, stats *TeamStatsEntity) error
}
