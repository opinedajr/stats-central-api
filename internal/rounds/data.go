package rounds

type ImportRoundInput struct {
	TournamentID uint `json:"tournament_id" binding:"required"`
	Round        int  `json:"round" binding:"required,min=1"`
}

type UpdateRoundInput struct {
	TournamentID uint `json:"tournament_id" binding:"required"`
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
