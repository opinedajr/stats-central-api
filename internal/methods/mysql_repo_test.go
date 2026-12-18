package methods

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

func setupMethodsTestDB(t *testing.T) *gorm.DB {
	t.Helper()

	db, err := gorm.Open(sqlite.Open("file::memory:"), &gorm.Config{})
	require.NoError(t, err)

	err = db.Exec(`
		CREATE TABLE metodos (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			tipo TEXT NOT NULL,
			nome TEXT NOT NULL,
			alerta_chat TEXT,
			created DATETIME,
			modified DATETIME
		)
	`).Error
	require.NoError(t, err)

	err = db.Exec(`
		CREATE TABLE metodo_etapas (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			metodo_id INTEGER NOT NULL,
			descricao TEXT NOT NULL,
			condicao TEXT NOT NULL,
			estatistica TEXT NOT NULL,
			operador TEXT NOT NULL,
			valor REAL NOT NULL,
			created DATETIME,
			modified DATETIME
		)
	`).Error
	require.NoError(t, err)

	err = db.Exec(`
		CREATE TABLE robo_jogos (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			robo_id INTEGER NOT NULL,
			metodo_id INTEGER NOT NULL,
			jogo_id INTEGER NOT NULL,
			sokkerpro_id INTEGER,
			playscores_id INTEGER,
			jogo_timestamp INTEGER,
			status INTEGER NOT NULL DEFAULT 0,
			entrada INTEGER DEFAULT 0,
			mercado TEXT,
			ganhou INTEGER DEFAULT 0,
			created DATETIME,
			modified DATETIME
		)
	`).Error
	require.NoError(t, err)

	return db
}

func TestMysqlRepository_FindMethodWithSteps(t *testing.T) {
	db := setupMethodsTestDB(t)
	repo := NewMysqlRepository(db)
	ctx := context.Background()

	err := db.Exec(`INSERT INTO metodos (tipo, nome, alerta_chat) VALUES ('pre-live', 'BTTS baixo', '12345')`).Error
	require.NoError(t, err)
	err = db.Exec(`INSERT INTO metodo_etapas (metodo_id, descricao, condicao, estatistica, operador, valor) VALUES (1, 'btts baixo', 'ambos', 'frequencia_btts', 'menor', 0.6)`).Error
	require.NoError(t, err)
	err = db.Exec(`INSERT INTO metodo_etapas (metodo_id, descricao, condicao, estatistica, operador, valor) VALUES (1, 'gols altos', 'ambos', 'media_gols_marcados', 'maior', 1.5)`).Error
	require.NoError(t, err)
	err = db.Exec(`INSERT INTO metodos (tipo, nome) VALUES ('live', 'Outro')`).Error
	require.NoError(t, err)

	t.Run("returns method with all steps", func(t *testing.T) {
		is := assert.New(t)
		must := require.New(t)

		metodo, err := repo.FindMethodWithSteps(ctx, 1)

		must.NoError(err)
		is.Equal(uint(1), metodo.ID)
		is.Equal("BTTS baixo", metodo.Nome)
		is.Equal("pre-live", metodo.Tipo)
		is.Equal("12345", metodo.AlertaChat)
		is.Len(metodo.MetodoEtapas, 2)
		is.Equal("ambos", metodo.MetodoEtapas[0].Condicao)
		is.Equal("frequencia_btts", metodo.MetodoEtapas[0].Estatistica)
		is.Equal("menor", metodo.MetodoEtapas[0].Operador)
		is.Equal(0.6, metodo.MetodoEtapas[0].Valor)
	})

	t.Run("returns method without steps when none exist", func(t *testing.T) {
		is := assert.New(t)
		must := require.New(t)

		metodo, err := repo.FindMethodWithSteps(ctx, 2)

		must.NoError(err)
		is.Equal(uint(2), metodo.ID)
		is.Empty(metodo.MetodoEtapas)
	})

	t.Run("returns ErrMethodNotFound for unknown id", func(t *testing.T) {
		is := assert.New(t)

		metodo, err := repo.FindMethodWithSteps(ctx, 999)

		is.Nil(metodo)
		is.ErrorIs(err, ErrMethodNotFound)
	})
}

func TestMysqlRepository_ListMethods(t *testing.T) {
	db := setupMethodsTestDB(t)
	repo := NewMysqlRepository(db)
	ctx := context.Background()

	err := db.Exec(`INSERT INTO metodos (tipo, nome, alerta_chat) VALUES ('live', 'Bot over 0.5 HT', 'chat-1')`).Error
	require.NoError(t, err)
	err = db.Exec(`INSERT INTO metodos (tipo, nome, alerta_chat) VALUES ('pre-live', 'BTTS baixo', 'chat-2')`).Error
	require.NoError(t, err)
	err = db.Exec(`INSERT INTO metodos (tipo, nome) VALUES ('pre-live', 'Over 2.5')`).Error
	require.NoError(t, err)

	t.Run("returns all methods ordered by id ascending", func(t *testing.T) {
		is := assert.New(t)
		must := require.New(t)

		metodos, err := repo.ListMethods(ctx, nil)

		must.NoError(err)
		is.Len(metodos, 3)
		is.Equal(uint(1), metodos[0].ID)
		is.Equal(uint(2), metodos[1].ID)
		is.Equal(uint(3), metodos[2].ID)
	})

	t.Run("filters by tipo", func(t *testing.T) {
		is := assert.New(t)
		must := require.New(t)

		tipo := "pre-live"
		metodos, err := repo.ListMethods(ctx, &tipo)

		must.NoError(err)
		is.Len(metodos, 2)
		is.Equal("pre-live", metodos[0].Tipo)
		is.Equal("pre-live", metodos[1].Tipo)
		is.Equal("BTTS baixo", metodos[0].Nome)
		is.Equal("chat-2", metodos[0].AlertaChat)
	})

	t.Run("returns empty when no methods match", func(t *testing.T) {
		is := assert.New(t)
		must := require.New(t)

		tipo := "unknown"
		metodos, err := repo.ListMethods(ctx, &tipo)

		must.NoError(err)
		is.Empty(metodos)
	})

	t.Run("wraps database error", func(t *testing.T) {
		is := assert.New(t)

		brokenDB := setupMethodsTestDB(t)
		require.NoError(t, brokenDB.Exec("DROP TABLE metodos").Error)
		brokenRepo := NewMysqlRepository(brokenDB)

		metodos, err := brokenRepo.ListMethods(ctx, nil)

		is.Nil(metodos)
		is.ErrorIs(err, ErrDatabaseError)
	})
}

func TestMysqlRepository_FindRoboJogos(t *testing.T) {
	db := setupMethodsTestDB(t)
	repo := NewMysqlRepository(db)
	ctx := context.Background()

	err := db.Exec(`INSERT INTO robo_jogos (robo_id, metodo_id, jogo_id, status) VALUES (2, 3, 77, 1)`).Error
	require.NoError(t, err)
	err = db.Exec(`INSERT INTO robo_jogos (robo_id, metodo_id, jogo_id, status) VALUES (4, 5, 77, 0)`).Error
	require.NoError(t, err)
	err = db.Exec(`INSERT INTO robo_jogos (robo_id, metodo_id, jogo_id, status) VALUES (2, 3, 78, 1)`).Error
	require.NoError(t, err)

	t.Run("returns robo jogos for the match only", func(t *testing.T) {
		is := assert.New(t)
		must := require.New(t)

		jogos, err := repo.FindRoboJogos(ctx, 77)

		must.NoError(err)
		is.Len(jogos, 2)
		is.Equal(uint(2), jogos[0].RoboID)
		is.Equal(uint(3), jogos[0].MetodoID)
	})

	t.Run("returns empty for match without robo jogos", func(t *testing.T) {
		is := assert.New(t)
		must := require.New(t)

		jogos, err := repo.FindRoboJogos(ctx, 90)

		must.NoError(err)
		is.Empty(jogos)
	})
}
