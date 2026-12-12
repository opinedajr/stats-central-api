package rounds

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

func setupTestDB(t *testing.T) *gorm.DB {
	t.Helper()

	db, err := gorm.Open(sqlite.Open("file::memory:"), &gorm.Config{})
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
			time_mandante_xg REAL,
			time_mandante_exg REAL,
			time_mandante_echutes REAL,
			time_mandante_echutes_gol REAL,
			time_mandante_posse_bola INTEGER NOT NULL,
			time_mandante_chutes_gol INTEGER NOT NULL,
			time_mandante_chutes_fora INTEGER NOT NULL,
			time_mandante_escanteios INTEGER NOT NULL,
			time_mandante_impedimentos INTEGER NOT NULL,
			time_mandante_faltas INTEGER,
			time_visitante_id INTEGER NOT NULL,
			time_visitante_odd REAL,
			time_visitante_gols INTEGER NOT NULL,
			time_visitante_xg REAL,
			time_visitante_exg REAL,
			time_visitante_echutes REAL,
			time_visitante_echutes_gol REAL,
			time_visitante_posse_bola INTEGER NOT NULL,
			time_visitante_chutes_gol INTEGER NOT NULL,
			time_visitante_chutes_fora INTEGER NOT NULL,
			time_visitante_escanteios INTEGER NOT NULL,
			time_visitante_impedimentos INTEGER NOT NULL,
			time_visitante_faltas INTEGER,
			empate_odd REAL,
			btts_odd REAL,
			over15_odd REAL,
			over25_odd REAL,
			under25_odd REAL,
			over05 INTEGER NOT NULL DEFAULT 0,
			over15 INTEGER NOT NULL DEFAULT 0,
			over25 INTEGER NOT NULL DEFAULT 0,
			over35 INTEGER NOT NULL DEFAULT 0,
			over45 INTEGER NOT NULL DEFAULT 0,
			btts INTEGER NOT NULL DEFAULT 0,
			cantos85 INTEGER NOT NULL DEFAULT 0,
			cantos105 INTEGER NOT NULL DEFAULT 0,
			cantos125 INTEGER NOT NULL DEFAULT 0,
			ocorrencias INTEGER DEFAULT 0,
			primeiro_marcar INTEGER,
			segundo_marcar INTEGER,
			terceiro_marcar INTEGER,
			minuto_gol1 INTEGER,
			minuto_gol2 INTEGER,
			minuto_gol3 INTEGER,
			created DATETIME,
			modified DATETIME
		)
	`).Error
	require.NoError(t, err)

	err = db.Exec(`
		CREATE TABLE teams (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			provider_id INTEGER,
			name TEXT NOT NULL,
			country TEXT NOT NULL DEFAULT '',
			created_at DATETIME,
			updated_at DATETIME
		)
	`).Error
	require.NoError(t, err)

	err = db.Exec(`
		CREATE TABLE tournaments (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			provider_id INTEGER,
			provider_season_id INTEGER,
			active INTEGER NOT NULL DEFAULT 1,
			name TEXT NOT NULL,
			country TEXT NOT NULL,
			division INTEGER,
			season TEXT,
			round INTEGER,
			stats INTEGER NOT NULL DEFAULT 1,
			bot_gols INTEGER DEFAULT 0,
			bot_cantos INTEGER DEFAULT 0,
			bot_minutos INTEGER DEFAULT 0,
			bot_rajada INTEGER DEFAULT 0,
			created_at DATETIME,
			updated_at DATETIME
		)
	`).Error
	require.NoError(t, err)

	return db
}

func TestMysqlRepository_FindOrCreateTeamByProviderID(t *testing.T) {
	tests := []struct {
		name string
		run  func(t *testing.T, repo Repository)
	}{
		{
			name: "creates team when provider id is new",
			run: func(t *testing.T, repo Repository) {
				is := assert.New(t)
				must := require.New(t)

				id, err := repo.FindOrCreateTeamByProviderID(context.Background(), 130, "Gremio", "Brazil")

				must.NoError(err)
				is.Equal(uint(1), id)

				sameID, err := repo.FindOrCreateTeamByProviderID(context.Background(), 130, "Gremio", "Brazil")
				must.NoError(err)
				is.Equal(id, sameID)
			},
		},
		{
			name: "returns existing team without creating another",
			run: func(t *testing.T, repo Repository) {
				is := assert.New(t)
				must := require.New(t)

				firstID, err := repo.FindOrCreateTeamByProviderID(context.Background(), 130, "Gremio", "Brazil")
				must.NoError(err)

				secondID, err := repo.FindOrCreateTeamByProviderID(context.Background(), 131, "Corinthians", "Brazil")
				must.NoError(err)

				is.NotEqual(firstID, secondID)

				var count int64
				db := repo.(*mysqlRepository).db
				must.NoError(db.Table("teams").Where("provider_id = ?", 130).Count(&count).Error)
				is.Equal(int64(1), count)
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tt.run(t, NewMysqlRepository(setupTestDB(t)))
		})
	}
}

func TestMysqlRepository_CreateMatches(t *testing.T) {
	t.Run("creates and finds matches by provider id and time", func(t *testing.T) {
		is := assert.New(t)
		must := require.New(t)

		repo := NewMysqlRepository(setupTestDB(t))

		match := &Match{
			ProviderID:    int64Ptr(1001),
			TournamentID:  7,
			Season:        "2026",
			Round:         17,
			DateTimestamp: int64Ptr(1750000000),
			Status:        "fulltime",
			Time:          3,
			HomeTeamID:    130,
			AwayTeamID:    131,
			HomeTeamGoals: 2,
			AwayTeamGoals: 1,
			Over25:        true,
			BTTS:          true,
		}

		must.NoError(repo.CreateMatches(context.Background(), []*Match{match}))

		found, err := repo.FindMatchByProviderAndTime(context.Background(), 1001, 3)

		must.NoError(err)
		is.Equal(uint(1), found.ID)
		is.Equal(int64(1001), *found.ProviderID)
		is.Equal(2, found.HomeTeamGoals)
		is.True(found.Over25)
	})

	t.Run("returns match not found for missing combination", func(t *testing.T) {
		must := require.New(t)

		repo := NewMysqlRepository(setupTestDB(t))

		found, err := repo.FindMatchByProviderAndTime(context.Background(), 999, 3)

		must.Error(err)
		must.Nil(found)
		must.ErrorIs(err, ErrMatchNotFound)
	})
}

func TestMysqlRepository_FindUnfinishedMatches(t *testing.T) {
	t.Run("filters by tournament season status and tempo", func(t *testing.T) {
		is := assert.New(t)
		must := require.New(t)

		repo := NewMysqlRepository(setupTestDB(t))

		rows := []*Match{
			{ProviderID: int64Ptr(1001), TournamentID: 7, Season: "2026", Round: 17, Status: "inplay", Time: 3, HomeTeamID: 1, AwayTeamID: 2},
			{ProviderID: int64Ptr(1001), TournamentID: 7, Season: "2026", Round: 17, Status: "inplay", Time: 1, HomeTeamID: 1, AwayTeamID: 2},
			{ProviderID: int64Ptr(1002), TournamentID: 7, Season: "2026", Round: 17, Status: "finished", Time: 3, HomeTeamID: 1, AwayTeamID: 2},
			{ProviderID: int64Ptr(1003), TournamentID: 7, Season: "2026", Round: 17, Status: "fulltime", Time: 3, HomeTeamID: 1, AwayTeamID: 2},
			{ProviderID: int64Ptr(1004), TournamentID: 8, Season: "2026", Round: 17, Status: "inplay", Time: 3, HomeTeamID: 1, AwayTeamID: 2},
			{ProviderID: int64Ptr(1005), TournamentID: 7, Season: "2025", Round: 17, Status: "inplay", Time: 3, HomeTeamID: 1, AwayTeamID: 2},
			{ProviderID: int64Ptr(1006), TournamentID: 7, Season: "2026", Round: 17, Status: "notstarted", Time: 3, HomeTeamID: 1, AwayTeamID: 2},
		}
		must.NoError(repo.CreateMatches(context.Background(), rows))

		found, err := repo.FindUnfinishedMatches(context.Background(), 7, "2026", 30)

		must.NoError(err)
		ids := make([]int64, 0, len(found))
		for _, m := range found {
			ids = append(ids, *m.ProviderID)
		}
		is.ElementsMatch([]int64{1001, 1003, 1006}, ids)
	})

	t.Run("respects limit", func(t *testing.T) {
		is := assert.New(t)
		must := require.New(t)

		repo := NewMysqlRepository(setupTestDB(t))

		rows := []*Match{
			{ProviderID: int64Ptr(1001), TournamentID: 7, Season: "2026", Round: 17, Status: "inplay", Time: 3, HomeTeamID: 1, AwayTeamID: 2},
			{ProviderID: int64Ptr(1002), TournamentID: 7, Season: "2026", Round: 17, Status: "inplay", Time: 3, HomeTeamID: 1, AwayTeamID: 2},
			{ProviderID: int64Ptr(1003), TournamentID: 7, Season: "2026", Round: 17, Status: "inplay", Time: 3, HomeTeamID: 1, AwayTeamID: 2},
		}
		must.NoError(repo.CreateMatches(context.Background(), rows))

		found, err := repo.FindUnfinishedMatches(context.Background(), 7, "2026", 2)

		must.NoError(err)
		is.Len(found, 2)
	})
}

func TestMysqlRepository_UpdateMatchesStatusByProvider(t *testing.T) {
	t.Run("updates status for all periods of a match", func(t *testing.T) {
		is := assert.New(t)
		must := require.New(t)

		db := setupTestDB(t)
		repo := NewMysqlRepository(db)

		rows := []*Match{
			{ProviderID: int64Ptr(1001), TournamentID: 7, Season: "2026", Round: 17, Status: "inplay", Time: 1, HomeTeamID: 1, AwayTeamID: 2},
			{ProviderID: int64Ptr(1001), TournamentID: 7, Season: "2026", Round: 17, Status: "inplay", Time: 2, HomeTeamID: 1, AwayTeamID: 2},
			{ProviderID: int64Ptr(1001), TournamentID: 7, Season: "2026", Round: 17, Status: "inplay", Time: 3, HomeTeamID: 1, AwayTeamID: 2},
			{ProviderID: int64Ptr(1002), TournamentID: 7, Season: "2026", Round: 17, Status: "inplay", Time: 3, HomeTeamID: 1, AwayTeamID: 2},
		}
		must.NoError(repo.CreateMatches(context.Background(), rows))

		must.NoError(repo.UpdateMatchesStatusByProvider(context.Background(), 1001, "finished"))

		var count int64
		must.NoError(db.Table("jogos").Where("provider_id = ? AND status = ?", 1001, "finished").Count(&count).Error)
		is.Equal(int64(3), count)

		must.NoError(db.Table("jogos").Where("provider_id = ? AND status = ?", 1002, "inplay").Count(&count).Error)
		is.Equal(int64(1), count)
	})
}

func TestMysqlRepository_UpdateMatch(t *testing.T) {
	t.Run("persists updated fields", func(t *testing.T) {
		is := assert.New(t)
		must := require.New(t)

		db := setupTestDB(t)
		repo := NewMysqlRepository(db)

		match := &Match{
			ProviderID: int64Ptr(1001), TournamentID: 7, Season: "2026", Round: 17,
			Status: "inplay", Time: 3, HomeTeamID: 1, AwayTeamID: 2,
		}
		must.NoError(repo.CreateMatches(context.Background(), []*Match{match}))

		match.HomeTeamGoals = 2
		match.AwayTeamGoals = 1
		match.Over25 = true
		match.HomeTeamOdd = floatPtr(2.10)
		match.HomeTeamPossession = 35
		xg := 0.66
		match.HomeTeamExpectedGoals = &xg
		match.Occurrences = true
		marker := 2
		match.FirstToScore = &marker
		minute := 25
		match.Goal1Minute = &minute

		must.NoError(repo.UpdateMatch(context.Background(), match))

		found, err := repo.FindMatchByProviderAndTime(context.Background(), 1001, 3)

		must.NoError(err)
		is.Equal(2, found.HomeTeamGoals)
		is.True(found.Over25)
		is.Equal(2.10, *found.HomeTeamOdd)
		is.Equal(35, found.HomeTeamPossession)
		is.Equal(0.66, *found.HomeTeamExpectedGoals)
		is.True(found.Occurrences)
		is.Equal(2, *found.FirstToScore)
		is.Equal(25, *found.Goal1Minute)
	})
}

func TestMysqlRepository_UpdateTournamentRound(t *testing.T) {
	t.Run("updates tournament round", func(t *testing.T) {
		is := assert.New(t)
		must := require.New(t)

		db := setupTestDB(t)
		repo := NewMysqlRepository(db)

		must.NoError(db.Exec(`INSERT INTO tournaments (id, name, country, round) VALUES (7, 'Serie A', 'Brazil', 17)`).Error)

		must.NoError(repo.UpdateTournamentRound(context.Background(), 7, 18))

		var round int
		must.NoError(db.Table("tournaments").Where("id = ?", 7).Select("round").Scan(&round).Error)
		is.Equal(18, round)
	})
}
