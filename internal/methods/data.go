package methods

import "time"

type ListMethodsInput struct {
	Type string `form:"type"`
}

type MethodOutput struct {
	ID         uint       `json:"id"`
	Type       string     `json:"type"`
	Name       string     `json:"name"`
	AlertChat  string     `json:"alert_chat"`
	CreatedAt  *time.Time `json:"created_at"`
	UpdatedAt  *time.Time `json:"updated_at"`
}

type ListMethodsResponse struct {
	Data []*MethodOutput `json:"data"`
}

type ApplyMethodsInput struct {
	MethodID     uint   `json:"method_id" binding:"required"`
	TournamentID uint   `json:"tournament_id" binding:"required"`
	Season       string `json:"season" binding:"required"`
	Round        int    `json:"round" binding:"required,min=1"`
}

type SelectedMatchOutput struct {
	MatchID       uint             `json:"match_id"`
	TournamentID  uint             `json:"tournament_id"`
	Season        string           `json:"season"`
	Round         int              `json:"round"`
	DateTimestamp *int64           `json:"date_timestamp"`
	HomeTeamID    uint             `json:"home_team_id"`
	AwayTeamID    uint             `json:"away_team_id"`
	HomeTeamOdd   *float64         `json:"home_team_odd"`
	AwayTeamOdd   *float64         `json:"away_team_odd"`
	Score         float64          `json:"score"`
	HomeTeam      *TeamStatsSide   `json:"home_team"`
	AwayTeam      *TeamStatsSide   `json:"away_team"`
	RoboJogos     []RoboJogoOutput `json:"robo_jogos"`
}

type TeamStatsSide struct {
	TeamName string   `json:"team_name"`
	Odd      *float64 `json:"odd"`

	AvgGoalsScored     *float64 `json:"avg_goals_scored,omitempty"`
	AvgGoalsConceded   *float64 `json:"avg_goals_conceded,omitempty"`
	AvgCornersScored   *float64 `json:"avg_corners_scored,omitempty"`
	AvgCornersConceded *float64 `json:"avg_corners_conceded,omitempty"`
	FrequencyBTTS      *float64 `json:"frequency_btts,omitempty"`
	FrequencyOver05HT  *float64 `json:"frequency_over05ht,omitempty"`
	FrequencyOver15HT  *float64 `json:"frequency_over15ht,omitempty"`
	FrequencyOver15    *float64 `json:"frequency_over15,omitempty"`
	FrequencyOver25    *float64 `json:"frequency_over25,omitempty"`
	FrequencyOver35    *float64 `json:"frequency_over35,omitempty"`
	FrequencyCorners85 *float64 `json:"frequency_corners85,omitempty"`

	AvgGoalsScoredHome     *float64 `json:"avg_goals_scored_home,omitempty"`
	AvgGoalsConcededHome   *float64 `json:"avg_goals_conceded_home,omitempty"`
	AvgCornersScoredHome   *float64 `json:"avg_corners_scored_home,omitempty"`
	AvgCornersConcededHome *float64 `json:"avg_corners_conceded_home,omitempty"`
	FrequencyBTTSHome      *float64 `json:"frequency_btts_home,omitempty"`
	FrequencyOver05HTHome  *float64 `json:"frequency_over05ht_home,omitempty"`
	FrequencyOver15HTHome  *float64 `json:"frequency_over15ht_home,omitempty"`
	FrequencyOver15Home    *float64 `json:"frequency_over15_home,omitempty"`
	FrequencyOver25Home    *float64 `json:"frequency_over25_home,omitempty"`
	FrequencyOver35Home    *float64 `json:"frequency_over35_home,omitempty"`
	FrequencyCorners85Home *float64 `json:"frequency_corners85_home,omitempty"`

	AvgGoalsScoredAway     *float64 `json:"avg_goals_scored_away,omitempty"`
	AvgGoalsConcededAway   *float64 `json:"avg_goals_conceded_away,omitempty"`
	AvgCornersScoredAway   *float64 `json:"avg_corners_scored_away,omitempty"`
	AvgCornersConcededAway *float64 `json:"avg_corners_conceded_away,omitempty"`
	FrequencyBTTSAway      *float64 `json:"frequency_btts_away,omitempty"`
	FrequencyOver05HTAway  *float64 `json:"frequency_over05ht_away,omitempty"`
	FrequencyOver15HTAway  *float64 `json:"frequency_over15ht_away,omitempty"`
	FrequencyOver15Away    *float64 `json:"frequency_over15_away,omitempty"`
	FrequencyOver25Away    *float64 `json:"frequency_over25_away,omitempty"`
	FrequencyOver35Away    *float64 `json:"frequency_over35_away,omitempty"`
	FrequencyCorners85Away *float64 `json:"frequency_corners85_away,omitempty"`

	FrequencyFirstToScoreHome *float64 `json:"frequency_first_to_score_home,omitempty"`
	FrequencyFirstToScoreAway *float64 `json:"frequency_first_to_score_away,omitempty"`
	FrequencyGoal70Home       *float64 `json:"frequency_goal_70_home,omitempty"`
	FrequencyGoal70Away       *float64 `json:"frequency_goal_70_away,omitempty"`
	FrequencyGoal45Home       *float64 `json:"frequency_goal_45_home,omitempty"`
	FrequencyGoal45Away       *float64 `json:"frequency_goal_45_away,omitempty"`
	FrequencyGoal30Home       *float64 `json:"frequency_goal_30_home,omitempty"`
	FrequencyGoal30Away       *float64 `json:"frequency_goal_30_away,omitempty"`
	FrequencyGoal20Home       *float64 `json:"frequency_goal_20_home,omitempty"`
	FrequencyGoal20Away       *float64 `json:"frequency_goal_20_away,omitempty"`
}

type RoboJogoOutput struct {
	ID       uint `json:"id"`
	RoboID   uint `json:"robo_id"`
	MetodoID uint `json:"metodo_id"`
}
