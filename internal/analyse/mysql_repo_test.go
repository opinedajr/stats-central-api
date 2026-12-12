package analyse

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

func setupAnalyseTestDB(t *testing.T) *gorm.DB {
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	require.NoError(t, err)

	err = db.Exec(`
		CREATE TABLE jogos (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			provider_id INTEGER,
			liga_id INTEGER NOT NULL,
			temporada TEXT NOT NULL,
			rodada INTEGER NOT NULL,
			data_timestamp INTEGER,
			status TEXT,
			tempo INTEGER NOT NULL,
			time_mandante_id INTEGER NOT NULL,
			time_mandante_odd REAL,
			time_mandante_gols INTEGER NOT NULL,
			time_mandante_escanteios INTEGER NOT NULL,
			time_visitante_id INTEGER NOT NULL,
			time_visitante_odd REAL,
			time_visitante_gols INTEGER NOT NULL,
			time_visitante_escanteios INTEGER NOT NULL,
			over05 INTEGER NOT NULL DEFAULT 0,
			over15 INTEGER NOT NULL DEFAULT 0,
			over25 INTEGER NOT NULL DEFAULT 0,
			over35 INTEGER NOT NULL DEFAULT 0,
			btts INTEGER NOT NULL DEFAULT 0,
			cantos85 INTEGER NOT NULL DEFAULT 0,
			primeiro_marcar INTEGER,
			segundo_marcar INTEGER,
			minuto_gol1 INTEGER,
			minuto_gol2 INTEGER,
			created DATETIME,
			modified DATETIME
		)
	`).Error
	require.NoError(t, err)

	err = db.Exec(`
		CREATE TABLE time_estatisticas (
			time_id INTEGER NOT NULL,
			liga_id INTEGER NOT NULL,
			temporada TEXT NOT NULL,
			media_gols_marcados REAL,
			media_gols_sofridos REAL,
			media_cantos_marcados REAL,
			media_cantos_sofridos REAL,
			frequencia_btts REAL,
			frequencia_over05ht REAL,
			frequencia_over15ht REAL,
			frequencia_over15 REAL,
			frequencia_over25 REAL,
			frequencia_over35 REAL,
			frequencia_cantos85 REAL,
			media_gols_marcados_mandante REAL,
			media_gols_sofridos_mandante REAL,
			media_cantos_marcados_mandante REAL,
			media_cantos_sofridos_mandante REAL,
			frequencia_btts_mandante REAL,
			frequencia_over05ht_mandante REAL,
			frequencia_over15ht_mandante REAL,
			frequencia_over15_mandante REAL,
			frequencia_over25_mandante REAL,
			frequencia_over35_mandante REAL,
			frequencia_cantos85_mandante REAL,
			media_gols_marcados_visitante REAL,
			media_gols_sofridos_visitante REAL,
			media_cantos_marcados_visitante REAL,
			media_cantos_sofridos_visitante REAL,
			frequencia_btts_visitante REAL,
			frequencia_over05ht_visitante REAL,
			frequencia_over15ht_visitante REAL,
			frequencia_over15_visitante REAL,
			frequencia_over25_visitante REAL,
			frequencia_over35_visitante REAL,
			frequencia_cantos85_visitante REAL,
			frequencia_primeiro_marcar_mandante REAL,
			frequencia_primeiro_marcar_visitante REAL,
			frequencia_gol_70_mandante REAL,
			frequencia_gol_70_visitante REAL,
			frequencia_gol_45_mandante REAL,
			frequencia_gol_45_visitante REAL,
			frequencia_gol_30_mandante REAL,
			frequencia_gol_30_visitante REAL,
			frequencia_gol_20_mandante REAL,
			frequencia_gol_20_visitante REAL,
			PRIMARY KEY (time_id, liga_id, temporada)
		)
	`).Error
	require.NoError(t, err)

	return db
}

func insertTestStats(t *testing.T, db *gorm.DB, teamID, leagueID int, avgGoalsScored, avgGoalsConceded float64, season string) {
	avgScored := avgGoalsScored
	avgConceded := avgGoalsConceded

	err := db.Exec(`
		INSERT INTO time_estatisticas (
			time_id, liga_id, temporada, media_gols_marcados, media_gols_sofridos,
			media_gols_marcados_mandante, media_gols_sofridos_mandante,
			media_gols_marcados_visitante, media_gols_sofridos_visitante
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)
	`, teamID, leagueID, season, avgScored, avgConceded, avgScored, avgConceded, avgScored, avgConceded).Error
	require.NoError(t, err)
}

func TestStatsRepository_GetTeamStats(t *testing.T) {
	db := setupAnalyseTestDB(t)
	repo := NewMysqlStatsRepository(db)
	ctx := context.Background()

	insertTestStats(t, db, 100, 1, 2.5, 1.2, "2024")
	insertTestStats(t, db, 100, 2, 1.8, 0.9, "2024")

	t.Run("returns stats for existing team and tournament", func(t *testing.T) {
		stats, err := repo.GetTeamStats(ctx, 100, 1, "2024")

		require.NoError(t, err)
		assert.NotNil(t, stats)
		assert.Equal(t, uint(100), stats.TeamID)
		assert.Equal(t, uint(1), stats.LeagueID)
		assert.Equal(t, "2024", stats.Season)
		assert.NotNil(t, stats.AvgGoalsScored)
		assert.InDelta(t, 2.5, *stats.AvgGoalsScored, 0.01)
		assert.InDelta(t, 1.2, *stats.AvgGoalsConceded, 0.01)
	})

	t.Run("filters by tournament correctly", func(t *testing.T) {
		stats, err := repo.GetTeamStats(ctx, 100, 2, "2024")

		require.NoError(t, err)
		assert.NotNil(t, stats)
		assert.InDelta(t, 1.8, *stats.AvgGoalsScored, 0.01)
	})

	t.Run("returns ErrStatsNotFound when no matching record", func(t *testing.T) {
		stats, err := repo.GetTeamStats(ctx, 999, 1, "2024")

		assert.Error(t, err)
		assert.Nil(t, stats)
		assert.Equal(t, ErrStatsNotFound, err)
	})

	t.Run("handles nil pointer fields correctly", func(t *testing.T) {
		err := db.Exec(`
			INSERT INTO time_estatisticas (time_id, liga_id, temporada)
			VALUES (200, 1, '2024')
		`).Error
		require.NoError(t, err)

		stats, err := repo.GetTeamStats(ctx, 200, 1, "2024")

		require.NoError(t, err)
		assert.NotNil(t, stats)
		assert.Nil(t, stats.AvgGoalsScored)
		assert.Nil(t, stats.AvgGoalsConceded)
	})
}

func TestStatsRepository_filtersBySeason(t *testing.T) {
	db := setupAnalyseTestDB(t)
	repo := NewMysqlStatsRepository(db)
	ctx := context.Background()

	insertTestStats(t, db, 100, 1, 2.5, 1.2, "2024")
	insertTestStats(t, db, 100, 1, 1.8, 0.9, "2023")

	t.Run("returns different stats for different seasons", func(t *testing.T) {
		stats2024, err := repo.GetTeamStats(ctx, 100, 1, "2024")

		require.NoError(t, err)
		assert.NotNil(t, stats2024)
		assert.Equal(t, uint(100), stats2024.TeamID)
		assert.Equal(t, uint(1), stats2024.LeagueID)
		assert.Equal(t, "2024", stats2024.Season)
		assert.InDelta(t, 2.5, *stats2024.AvgGoalsScored, 0.01)

		stats2023, err := repo.GetTeamStats(ctx, 100, 1, "2023")

		require.NoError(t, err)
		assert.NotNil(t, stats2023)
		assert.Equal(t, "2023", stats2023.Season)
		assert.InDelta(t, 1.8, *stats2023.AvgGoalsScored, 0.01)
	})

	t.Run("returns ErrStatsNotFound when season does not exist", func(t *testing.T) {
		stats, err := repo.GetTeamStats(ctx, 100, 1, "2022")

		assert.Error(t, err)
		assert.Nil(t, stats)
		assert.Equal(t, ErrStatsNotFound, err)
	})
}

func insertTestMatch(t *testing.T, db *gorm.DB, ligaID int, temporada string, rodada, tempo int, status string, homeID, awayID, homeGoals, awayGoals, homeCorners, awayCorners int) {
	err := db.Exec(`
		INSERT INTO jogos (
			liga_id, temporada, rodada, tempo, status,
			time_mandante_id, time_mandante_gols, time_mandante_escanteios,
			time_visitante_id, time_visitante_gols, time_visitante_escanteios
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
	`, ligaID, temporada, rodada, tempo, status, homeID, homeGoals, homeCorners, awayID, awayGoals, awayCorners).Error
	require.NoError(t, err)
}

func TestStatsRepository_ListRoundTeams(t *testing.T) {
	db := setupAnalyseTestDB(t)
	repo := NewMysqlStatsRepository(db)
	ctx := context.Background()

	insertTestMatch(t, db, 1, "2024", 1, 3, "finished", 100, 200, 2, 1, 5, 4)
	insertTestMatch(t, db, 1, "2024", 1, 3, "notstarted", 300, 400, 0, 0, 0, 0)
	insertTestMatch(t, db, 1, "2024", 1, 1, "finished", 500, 600, 1, 0, 2, 2)
	insertTestMatch(t, db, 1, "2024", 2, 3, "finished", 700, 800, 1, 1, 3, 3)
	insertTestMatch(t, db, 2, "2024", 1, 3, "finished", 900, 950, 1, 1, 3, 3)

	t.Run("returns team pairs from round one fulltime matches only", func(t *testing.T) {
		pairs, err := repo.ListRoundTeams(ctx, 1, "2024", 1)

		require.NoError(t, err)
		assert.Len(t, pairs, 2)
		assert.Equal(t, uint(100), pairs[0].HomeTeamID)
		assert.Equal(t, uint(200), pairs[0].AwayTeamID)
		assert.Equal(t, uint(300), pairs[1].HomeTeamID)
		assert.Equal(t, uint(400), pairs[1].AwayTeamID)
	})

	t.Run("returns empty when tournament has no round one matches", func(t *testing.T) {
		pairs, err := repo.ListRoundTeams(ctx, 3, "2024", 1)

		require.NoError(t, err)
		assert.Empty(t, pairs)
	})
}

func TestStatsRepository_GetTeamAverages(t *testing.T) {
	db := setupAnalyseTestDB(t)
	repo := NewMysqlStatsRepository(db)
	ctx := context.Background()

	insertTestMatch(t, db, 1, "2024", 1, 3, "finished", 100, 200, 2, 1, 5, 4)
	insertTestMatch(t, db, 1, "2024", 2, 3, "finished", 100, 300, 3, 0, 6, 4)
	insertTestMatch(t, db, 1, "2024", 3, 3, "finished", 400, 100, 1, 2, 3, 7)
	insertTestMatch(t, db, 2, "2024", 4, 3, "finished", 100, 500, 9, 9, 9, 9)
	insertTestMatch(t, db, 1, "2024", 5, 3, "notstarted", 100, 600, 9, 9, 9, 9)
	insertTestMatch(t, db, 1, "2024", 13, 3, "finished", 100, 700, 9, 9, 9, 9)
	insertTestMatch(t, db, 1, "2024", 6, 1, "finished", 100, 800, 9, 9, 9, 9)

	t.Run("averages goals and corners per side with season filters", func(t *testing.T) {
		averages, err := repo.GetTeamAverages(ctx, TeamAveragesFilter{TeamID: 100, TournamentID: 1, Season: "2024", Round: 12})

		require.NoError(t, err)
		assert.Equal(t, 2.5, averages.GoalsScoredHome)
		assert.Equal(t, 0.5, averages.GoalsConcededHome)
		assert.Equal(t, 2.0, averages.GoalsScoredAway)
		assert.Equal(t, 1.0, averages.GoalsConcededAway)
		assert.Equal(t, 5.5, averages.CornersScoredHome)
		assert.Equal(t, 4.0, averages.CornersConcededHome)
		assert.Equal(t, 7.0, averages.CornersScoredAway)
		assert.Equal(t, 3.0, averages.CornersConcededAway)
	})

	t.Run("returns zero averages for team without matches", func(t *testing.T) {
		averages, err := repo.GetTeamAverages(ctx, TeamAveragesFilter{TeamID: 999, TournamentID: 1, Season: "2024", Round: 12})

		require.NoError(t, err)
		assert.Equal(t, 0.0, averages.GoalsScoredHome)
		assert.Equal(t, 0.0, averages.GoalsScoredAway)
	})
}

func TestStatsRepository_GetRecentMatches(t *testing.T) {
	db := setupAnalyseTestDB(t)
	repo := NewMysqlStatsRepository(db)
	ctx := context.Background()

	for rodada := 1; rodada <= 12; rodada++ {
		insertTestMatch(t, db, 1, "2024", rodada, 3, "finished", 100, 200, 1, 1, 3, 3)
	}
	insertTestMatch(t, db, 1, "2024", 3, 3, "finished", 300, 100, 1, 1, 3, 3)
	insertTestMatch(t, db, 1, "2024", 5, 1, "finished", 100, 200, 1, 1, 3, 3)
	insertTestMatch(t, db, 1, "2024", 2, 3, "notstarted", 100, 400, 1, 1, 3, 3)

	t.Run("returns last ten home matches ordered by round descending", func(t *testing.T) {
		matches, err := repo.GetRecentMatches(ctx, TeamMatchesFilter{TeamID: 100, Side: SideHome, TournamentID: 1, Season: "2024", Round: 12, Tempo: 3, Limit: 10})

		require.NoError(t, err)
		assert.Len(t, matches, 10)
		assert.Equal(t, 12, matches[0].Rodada)
		assert.Equal(t, 3, matches[9].Rodada)
	})

	t.Run("returns away matches only", func(t *testing.T) {
		matches, err := repo.GetRecentMatches(ctx, TeamMatchesFilter{TeamID: 100, Side: SideAway, TournamentID: 1, Season: "2024", Round: 12, Tempo: 3, Limit: 10})

		require.NoError(t, err)
		assert.Len(t, matches, 1)
		assert.Equal(t, 3, matches[0].Rodada)
	})

	t.Run("returns matches from both sides capped by limit", func(t *testing.T) {
		matches, err := repo.GetRecentMatches(ctx, TeamMatchesFilter{TeamID: 100, Side: SideEither, TournamentID: 1, Season: "2024", Round: 12, Tempo: 3, Limit: 10})

		require.NoError(t, err)
		assert.Len(t, matches, 10)
		assert.Equal(t, 12, matches[0].Rodada)
	})

	t.Run("filters by tempo for halftime stats", func(t *testing.T) {
		matches, err := repo.GetRecentMatches(ctx, TeamMatchesFilter{TeamID: 100, Side: SideHome, TournamentID: 1, Season: "2024", Round: 12, Tempo: 1, Limit: 10})

		require.NoError(t, err)
		assert.Len(t, matches, 1)
		assert.Equal(t, 5, matches[0].Rodada)
	})
}

func TestStatsRepository_UpsertTeamStats(t *testing.T) {
	db := setupAnalyseTestDB(t)
	repo := NewMysqlStatsRepository(db)
	ctx := context.Background()

	t.Run("creates stats when team season does not exist", func(t *testing.T) {
		stats := &TeamStatsEntity{
			TeamID:         100,
			LeagueID:       1,
			Season:         "2024",
			AvgGoalsScored: floatPtr(2.5),
		}

		err := repo.UpsertTeamStats(ctx, stats)

		require.NoError(t, err)

		saved, err := repo.GetTeamStats(ctx, 100, 1, "2024")

		require.NoError(t, err)
		assert.Equal(t, 2.5, *saved.AvgGoalsScored)
	})

	t.Run("updates stats when team season already exists", func(t *testing.T) {
		insertTestStats(t, db, 300, 1, 2.5, 1.2, "2024")

		stats := &TeamStatsEntity{
			TeamID:         300,
			LeagueID:       1,
			Season:         "2024",
			AvgGoalsScored: floatPtr(3.0),
			AvgGoalsConceded: floatPtr(0.8),
		}

		err := repo.UpsertTeamStats(ctx, stats)

		require.NoError(t, err)

		saved, err := repo.GetTeamStats(ctx, 300, 1, "2024")

		require.NoError(t, err)
		assert.Equal(t, 3.0, *saved.AvgGoalsScored)
		assert.Equal(t, 0.8, *saved.AvgGoalsConceded)
	})
}
