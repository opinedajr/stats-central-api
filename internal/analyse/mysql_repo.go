package analyse

import (
	"context"
	"errors"

	"github.com/opinedajr/stats-central-api/internal/match"
	"gorm.io/gorm"
)

type mysqlStatsRepository struct {
	db *gorm.DB
}

var _ StatsRepository = (*mysqlStatsRepository)(nil)

func NewMysqlStatsRepository(db *gorm.DB) StatsRepository {
	return &mysqlStatsRepository{
		db: db,
	}
}

func (r *mysqlStatsRepository) GetTeamStats(ctx context.Context, teamID uint, tournamentID uint, season string) (*TeamStatsEntity, error) {
	var stats TeamStatsEntity

	err := r.db.WithContext(ctx).
		Where("time_id = ? AND liga_id = ? AND temporada = ?", teamID, tournamentID, season).
		First(&stats).Error

	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrStatsNotFound
		}
		return nil, WrapError(ErrDatabaseError, err.Error())
	}

	return &stats, nil
}

func (r *mysqlStatsRepository) ListRoundTeams(ctx context.Context, tournamentID uint, season string, round int) ([]RoundTeams, error) {
	var pairs []RoundTeams

	err := r.db.WithContext(ctx).
		Table("jogos").
		Select("time_mandante_id, time_visitante_id").
		Where("liga_id = ? AND temporada = ? AND rodada = ? AND tempo = ?", tournamentID, season, round, match.FullTimeMatchDuration).
		Find(&pairs).Error

	if err != nil {
		return nil, WrapError(ErrDatabaseError, err.Error())
	}

	return pairs, nil
}

func (r *mysqlStatsRepository) GetTeamAverages(ctx context.Context, filter TeamAveragesFilter) (*TeamAverages, error) {
	var averages TeamAverages

	query := `
		SELECT
			COALESCE(AVG(CASE WHEN time_mandante_id = ? THEN time_mandante_gols END), 0) AS goals_scored_home,
			COALESCE(AVG(CASE WHEN time_mandante_id = ? THEN time_visitante_gols END), 0) AS goals_conceded_home,
			COALESCE(AVG(CASE WHEN time_visitante_id = ? THEN time_visitante_gols END), 0) AS goals_scored_away,
			COALESCE(AVG(CASE WHEN time_visitante_id = ? THEN time_mandante_gols END), 0) AS goals_conceded_away,
			COALESCE(AVG(CASE WHEN time_mandante_id = ? THEN time_mandante_escanteios END), 0) AS corners_scored_home,
			COALESCE(AVG(CASE WHEN time_mandante_id = ? THEN time_visitante_escanteios END), 0) AS corners_conceded_home,
			COALESCE(AVG(CASE WHEN time_visitante_id = ? THEN time_visitante_escanteios END), 0) AS corners_scored_away,
			COALESCE(AVG(CASE WHEN time_visitante_id = ? THEN time_mandante_escanteios END), 0) AS corners_conceded_away
		FROM jogos
		WHERE liga_id = ? AND temporada = ? AND rodada <= ? AND status = ? AND tempo = ?
	`

	err := r.db.WithContext(ctx).Raw(query,
		filter.TeamID, filter.TeamID, filter.TeamID, filter.TeamID,
		filter.TeamID, filter.TeamID, filter.TeamID, filter.TeamID,
		filter.TournamentID, filter.Season, filter.Round, match.StatusFinished, match.FullTimeMatchDuration,
	).Scan(&averages).Error

	if err != nil {
		return nil, WrapError(ErrDatabaseError, err.Error())
	}

	return &averages, nil
}

func (r *mysqlStatsRepository) GetRecentMatches(ctx context.Context, filter TeamMatchesFilter) ([]FlagMatch, error) {
	var matches []FlagMatch

	query := r.db.WithContext(ctx).
		Table("jogos").
		Select("rodada, over05, over15, over25, over35, btts, cantos85, primeiro_marcar, segundo_marcar, minuto_gol1, minuto_gol2").
		Where("liga_id = ? AND temporada = ? AND rodada <= ? AND status = ? AND tempo = ?",
			filter.TournamentID, filter.Season, filter.Round, match.StatusFinished, filter.Tempo)

	switch filter.Side {
	case SideHome:
		query = query.Where("time_mandante_id = ?", filter.TeamID)
	case SideAway:
		query = query.Where("time_visitante_id = ?", filter.TeamID)
	default:
		query = query.Where("(time_mandante_id = ? OR time_visitante_id = ?)", filter.TeamID, filter.TeamID)
	}

	err := query.Order("rodada DESC").Limit(filter.Limit).Find(&matches).Error
	if err != nil {
		return nil, WrapError(ErrDatabaseError, err.Error())
	}

	return matches, nil
}

func (r *mysqlStatsRepository) UpsertTeamStats(ctx context.Context, stats *TeamStatsEntity) error {
	var existing TeamStatsEntity

	err := r.db.WithContext(ctx).
		Where("time_id = ? AND liga_id = ? AND temporada = ?", stats.TeamID, stats.LeagueID, stats.Season).
		First(&existing).Error

	switch {
	case err == nil:
		if err := r.db.WithContext(ctx).Save(stats).Error; err != nil {
			return WrapError(ErrDatabaseError, err.Error())
		}
	case errors.Is(err, gorm.ErrRecordNotFound):
		if err := r.db.WithContext(ctx).Create(stats).Error; err != nil {
			return WrapError(ErrDatabaseError, err.Error())
		}
	default:
		return WrapError(ErrDatabaseError, err.Error())
	}

	return nil
}
