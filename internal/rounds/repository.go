package rounds

import "context"

type Repository interface {
	FindOrCreateTeamByProviderID(ctx context.Context, providerID int64, name string, country string) (uint, error)
	FindUnfinishedMatches(ctx context.Context, tournamentID uint, season string, limit int) ([]*Match, error)
	FindMatchesByProviderID(ctx context.Context, providerID int64) ([]*Match, error)
	FindMatchByProviderAndTime(ctx context.Context, providerID int64, time int) (*Match, error)
	CreateMatches(ctx context.Context, matches []*Match) error
	UpdateMatch(ctx context.Context, match *Match) error
	UpdateMatchesStatusByProvider(ctx context.Context, providerID int64, status string) error
	UpdateTournamentRound(ctx context.Context, tournamentID uint, round int) error
}
