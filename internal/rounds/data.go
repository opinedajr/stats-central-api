package rounds

type ImportRoundInput struct {
	TournamentID uint `json:"tournament_id" binding:"required"`
	Round        int  `json:"round" binding:"required,min=1"`
}

type UpdateRoundInput struct {
	TournamentID uint `json:"tournament_id" binding:"required"`
}

type ListRoundMatchesInput struct {
	TournamentID uint   `form:"tournament_id" binding:"required"`
	Season       string `form:"season" binding:"required"`
	Round        int    `form:"round" binding:"required,min=1"`
}

type ImportRoundOutput struct {
	TournamentID    uint `json:"tournament_id"`
	Round           int  `json:"round"`
	ImportedMatches int  `json:"imported_matches"`
	SkippedMatches  int  `json:"skipped_matches"`
	RoundAdvanced   bool `json:"round_advanced"`
}

type UpdateRoundOutput struct {
	TournamentID   uint          `json:"tournament_id"`
	UpdatedMatches int           `json:"updated_matches"`
	SkippedMatches int           `json:"skipped_matches"`
	FailedMatches  []FailedMatch `json:"failed_matches"`
}

type FailedMatch struct {
	ProviderID int64  `json:"provider_id"`
	Error      string `json:"error"`
}

type RoundMatchOutput struct {
	ID            uint    `json:"id"`
	Round         int     `json:"round"`
	Season        string  `json:"season"`
	DateTimestamp *int64  `json:"date_timestamp"`
	Status        string  `json:"status"`
	HomeTeamID    uint    `json:"home_team_id"`
	HomeTeamName  *string `json:"home_team_name"`
	HomeTeamGoals int     `json:"home_team_goals"`
	AwayTeamID    uint    `json:"away_team_id"`
	AwayTeamName  *string `json:"away_team_name"`
	AwayTeamGoals int     `json:"away_team_goals"`
}

type ListRoundMatchesResponse struct {
	Data []*RoundMatchOutput `json:"data"`
}
