package rounds

import (
	"context"
	"errors"

	"github.com/opinedajr/stats-central-api/internal/teams"
	"gorm.io/gorm"
)

type mysqlRepository struct {
	db *gorm.DB
}

var _ Repository = (*mysqlRepository)(nil)

func NewMysqlRepository(db *gorm.DB) Repository {
	return &mysqlRepository{
		db: db,
	}
}

func (r *mysqlRepository) FindOrCreateTeamByProviderID(ctx context.Context, providerID int64, name string, country string) (uint, error) {
	var team teams.Team
	err := r.db.WithContext(ctx).Where("provider_id = ?", providerID).First(&team).Error
	if err == nil {
		return team.ID, nil
	}
	if !errors.Is(err, gorm.ErrRecordNotFound) {
		return 0, WrapError(ErrDatabaseError, err.Error())
	}

	teamProviderID := int(providerID)
	team = teams.Team{
		ProviderID: &teamProviderID,
		Name:       name,
		Country:    country,
	}
	if err := r.db.WithContext(ctx).Create(&team).Error; err != nil {
		return 0, WrapError(ErrDatabaseError, err.Error())
	}

	return team.ID, nil
}

func (r *mysqlRepository) FindUnfinishedMatches(ctx context.Context, tournamentID uint, season string, limit int) ([]*Match, error) {
	var matches []*Match

	err := r.db.WithContext(ctx).
		Where("liga_id = ? AND temporada = ? AND status NOT IN (?, ?) AND tempo = ?", tournamentID, season, "finished", "fulltime", 3).
		Order("id").
		Limit(limit).
		Find(&matches).Error

	if err != nil {
		return nil, WrapError(ErrDatabaseError, err.Error())
	}

	return matches, nil
}

func (r *mysqlRepository) FindMatchesByProviderID(ctx context.Context, providerID int64) ([]*Match, error) {
	var matches []*Match

	err := r.db.WithContext(ctx).
		Where("provider_id = ?", providerID).
		Order("tempo").
		Find(&matches).Error

	if err != nil {
		return nil, WrapError(ErrDatabaseError, err.Error())
	}

	return matches, nil
}

func (r *mysqlRepository) FindMatchByProviderAndTime(ctx context.Context, providerID int64, time int) (*Match, error) {
	var match Match

	err := r.db.WithContext(ctx).
		Where("provider_id = ? AND tempo = ?", providerID, time).
		First(&match).Error

	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrMatchNotFound
		}
		return nil, WrapError(ErrDatabaseError, err.Error())
	}

	return &match, nil
}

func (r *mysqlRepository) CreateMatches(ctx context.Context, matches []*Match) error {
	if len(matches) == 0 {
		return nil
	}

	if err := r.db.WithContext(ctx).Create(&matches).Error; err != nil {
		return WrapError(ErrDatabaseError, err.Error())
	}

	return nil
}

func (r *mysqlRepository) UpdateMatch(ctx context.Context, match *Match) error {
	if err := r.db.WithContext(ctx).Save(match).Error; err != nil {
		return WrapError(ErrDatabaseError, err.Error())
	}

	return nil
}

func (r *mysqlRepository) UpdateMatchesStatusByProvider(ctx context.Context, providerID int64, status string) error {
	err := r.db.WithContext(ctx).
		Model(&Match{}).
		Where("provider_id = ?", providerID).
		Update("status", status).Error

	if err != nil {
		return WrapError(ErrDatabaseError, err.Error())
	}

	return nil
}

func (r *mysqlRepository) UpdateTournamentRound(ctx context.Context, tournamentID uint, round int) error {
	result := r.db.WithContext(ctx).
		Table("tournaments").
		Where("id = ?", tournamentID).
		Update("round", round)

	if result.Error != nil {
		return WrapError(ErrDatabaseError, result.Error.Error())
	}
	if result.RowsAffected == 0 {
		return ErrTournamentRoundNotUpdated
	}

	return nil
}
