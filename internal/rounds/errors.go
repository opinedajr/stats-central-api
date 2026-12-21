package rounds

import (
	"errors"
	"fmt"
)

var (
	ErrDatabaseError             = errors.New("database error")
	ErrMatchNotFound             = errors.New("match not found")
	ErrMatchMissingProvider      = errors.New("match missing provider id")
	ErrTournamentMissingProvider = errors.New("tournament missing provider configuration")
	ErrTournamentSeasonMissing   = errors.New("tournament season not set")
	ErrTournamentRoundNotUpdated = errors.New("tournament round not updated")
	ErrTeamMissingProvider       = errors.New("team missing provider id")
	ErrNoMatchesAvailable        = errors.New("no matches available")
	ErrInvalidSeason             = errors.New("invalid season")
)

func WrapError(err error, message string) error {
	return fmt.Errorf("%s: %w", message, err)
}
