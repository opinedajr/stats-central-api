package methods

import (
	"context"
	"testing"
	"time"

	"github.com/opinedajr/stats-central-api/internal/analyse"
	"github.com/opinedajr/stats-central-api/internal/match"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type mockRepository struct {
	findMethodWithStepsFn func(ctx context.Context, methodID uint) (*Metodo, error)
	findRoboJogosFn       func(ctx context.Context, matchID uint) ([]RoboJogo, error)
	listMethodsFn         func(ctx context.Context, methodType *string) ([]Metodo, error)
}

func (m *mockRepository) FindMethodWithSteps(ctx context.Context, methodID uint) (*Metodo, error) {
	if m.findMethodWithStepsFn != nil {
		return m.findMethodWithStepsFn(ctx, methodID)
	}
	return &Metodo{}, nil
}

func (m *mockRepository) FindRoboJogos(ctx context.Context, matchID uint) ([]RoboJogo, error) {
	if m.findRoboJogosFn != nil {
		return m.findRoboJogosFn(ctx, matchID)
	}
	return []RoboJogo{}, nil
}

func (m *mockRepository) ListMethods(ctx context.Context, methodType *string) ([]Metodo, error) {
	if m.listMethodsFn != nil {
		return m.listMethodsFn(ctx, methodType)
	}
	return []Metodo{}, nil
}

type mockMatchService struct {
	listMatchesFn func(ctx context.Context, filter match.MatchFilter, page int, pageSize int) ([]*match.MatchOutput, int64, error)
}

func (m *mockMatchService) ListMatches(ctx context.Context, filter match.MatchFilter, page int, pageSize int) ([]*match.MatchOutput, int64, error) {
	if m.listMatchesFn != nil {
		return m.listMatchesFn(ctx, filter, page, pageSize)
	}
	return []*match.MatchOutput{}, 0, nil
}

type mockStatsRepository struct {
	getTeamStatsFn func(ctx context.Context, teamID uint, tournamentID uint, season string) (*analyse.TeamStatsEntity, error)
}

func (m *mockStatsRepository) GetTeamStats(ctx context.Context, teamID uint, tournamentID uint, season string) (*analyse.TeamStatsEntity, error) {
	if m.getTeamStatsFn != nil {
		return m.getTeamStatsFn(ctx, teamID, tournamentID, season)
	}
	return &analyse.TeamStatsEntity{}, nil
}

func (m *mockStatsRepository) ListRoundTeams(ctx context.Context, tournamentID uint, season string, round int) ([]analyse.RoundTeams, error) {
	return []analyse.RoundTeams{}, nil
}

func (m *mockStatsRepository) GetTeamAverages(ctx context.Context, filter analyse.TeamAveragesFilter) (*analyse.TeamAverages, error) {
	return &analyse.TeamAverages{}, nil
}

func (m *mockStatsRepository) GetRecentMatches(ctx context.Context, filter analyse.TeamMatchesFilter) ([]analyse.FlagMatch, error) {
	return []analyse.FlagMatch{}, nil
}

func (m *mockStatsRepository) UpsertTeamStats(ctx context.Context, stats *analyse.TeamStatsEntity) error {
	return nil
}

func fp(v float64) *float64 {
	return &v
}

func sp(v string) *string {
	return &v
}

func statsFor(teamID uint, freqBTTS float64, avgScored float64, avgConceded float64) *analyse.TeamStatsEntity {
	return &analyse.TeamStatsEntity{
		TeamID:           teamID,
		FrequencyBTTS:    fp(freqBTTS),
		AvgGoalsScored:   fp(avgScored),
		AvgGoalsConceded: fp(avgConceded),
	}
}

func roundMatches() []*match.MatchOutput {
	homeOdd := 1.85
	awayOdd := 3.40

	return []*match.MatchOutput{{
		ID:            77,
		TournamentID:  8,
		Season:        "2024",
		Round:         12,
		HomeTeamID:    100,
		HomeTeamName:  sp("Flamengo"),
		HomeTeamOdd:   &homeOdd,
		AwayTeamID:    200,
		AwayTeamName:  sp("Corinthians"),
		AwayTeamOdd:   &awayOdd,
	}}
}

func TestService_ApplyMethods(t *testing.T) {
	ctx := context.Background()
	input := ApplyMethodsInput{MethodID: 1, TournamentID: 8, Season: "2024", Round: 12}

	t.Run("selects match when all steps pass", func(t *testing.T) {
		is := assert.New(t)
		must := require.New(t)

		repo := &mockRepository{
			findMethodWithStepsFn: func(ctx context.Context, methodID uint) (*Metodo, error) {
				return &Metodo{
					ID:   1,
					Nome: "BTTS baixo",
					MetodoEtapas: []MetodoEtapa{
						{ID: 1, MetodoID: 1, Condicao: "ambos", Estatistica: "frequencia_btts", Operador: "menor", Valor: 0.6},
					},
				}, nil
			},
			findRoboJogosFn: func(ctx context.Context, matchID uint) ([]RoboJogo, error) {
				return []RoboJogo{{ID: 5, RoboID: 2, MetodoID: 3, JogoID: matchID}}, nil
			},
		}
		matches := &mockMatchService{
			listMatchesFn: func(ctx context.Context, filter match.MatchFilter, page int, pageSize int) ([]*match.MatchOutput, int64, error) {
				return roundMatches(), 1, nil
			},
		}
		statsRepo := &mockStatsRepository{
			getTeamStatsFn: func(ctx context.Context, teamID uint, tournamentID uint, season string) (*analyse.TeamStatsEntity, error) {
				if teamID == 100 {
					return statsFor(100, 0.5, 2.0, 1.0), nil
				}
				return statsFor(200, 0.4, 1.0, 2.0), nil
			},
		}

		service := NewService(repo, matches, statsRepo)
		selected, err := service.ApplyMethods(ctx, input)

		must.NoError(err)
		is.Len(selected, 1)

		result := selected[0]
		is.Equal(uint(77), result.MatchID)
		is.Equal(uint(8), result.TournamentID)
		is.Equal(12, result.Round)
		is.Equal(0.9, result.Score)
		is.Equal(uint(100), result.HomeTeamID)
		is.Equal("Flamengo", result.HomeTeam.TeamName)
		is.Equal(1.85, *result.HomeTeam.Odd)
		is.Equal(0.5, *result.HomeTeam.FrequencyBTTS)
		is.Equal("Corinthians", result.AwayTeam.TeamName)
		is.Len(result.RoboJogos, 1)
		is.Equal(uint(3), result.RoboJogos[0].MetodoID)
	})

	t.Run("rejects match when step fails", func(t *testing.T) {
		is := assert.New(t)
		must := require.New(t)

		repo := &mockRepository{
			findMethodWithStepsFn: func(ctx context.Context, methodID uint) (*Metodo, error) {
				return &Metodo{
					ID: 1,
					MetodoEtapas: []MetodoEtapa{
						{ID: 1, MetodoID: 1, Condicao: "ambos", Estatistica: "frequencia_btts", Operador: "maior", Valor: 0.9},
					},
				}, nil
			},
		}
		matches := &mockMatchService{
			listMatchesFn: func(ctx context.Context, filter match.MatchFilter, page int, pageSize int) ([]*match.MatchOutput, int64, error) {
				return roundMatches(), 1, nil
			},
		}
		statsRepo := &mockStatsRepository{
			getTeamStatsFn: func(ctx context.Context, teamID uint, tournamentID uint, season string) (*analyse.TeamStatsEntity, error) {
				if teamID == 100 {
					return statsFor(100, 0.5, 2.0, 1.0), nil
				}
				return statsFor(200, 0.4, 1.0, 2.0), nil
			},
		}

		service := NewService(repo, matches, statsRepo)
		selected, err := service.ApplyMethods(ctx, input)

		must.NoError(err)
		is.Empty(selected)
	})

	t.Run("computes cross average for media_gols_marcados with ambos", func(t *testing.T) {
		is := assert.New(t)
		must := require.New(t)

		repo := &mockRepository{
			findMethodWithStepsFn: func(ctx context.Context, methodID uint) (*Metodo, error) {
				return &Metodo{
					ID: 1,
					MetodoEtapas: []MetodoEtapa{
						{ID: 1, MetodoID: 1, Condicao: "ambos", Estatistica: "media_gols_marcados", Operador: "maior", Valor: 0.5},
					},
				}, nil
			},
		}
		matches := &mockMatchService{
			listMatchesFn: func(ctx context.Context, filter match.MatchFilter, page int, pageSize int) ([]*match.MatchOutput, int64, error) {
				return roundMatches(), 1, nil
			},
		}
		statsRepo := &mockStatsRepository{
			getTeamStatsFn: func(ctx context.Context, teamID uint, tournamentID uint, season string) (*analyse.TeamStatsEntity, error) {
				if teamID == 100 {
					return statsFor(100, 0, 2.0, 1.0), nil
				}
				return statsFor(200, 0, 1.0, 2.0), nil
			},
		}

		service := NewService(repo, matches, statsRepo)
		selected, err := service.ApplyMethods(ctx, input)

		must.NoError(err)
		is.Len(selected, 1)
		is.Equal(3.0, selected[0].Score)
	})

	t.Run("resolves odd estatistica from match odds", func(t *testing.T) {
		is := assert.New(t)
		must := require.New(t)

		repo := &mockRepository{
			findMethodWithStepsFn: func(ctx context.Context, methodID uint) (*Metodo, error) {
				return &Metodo{
					ID: 1,
					MetodoEtapas: []MetodoEtapa{
						{ID: 1, MetodoID: 1, Condicao: "mandante", Estatistica: "odd", Operador: "menor", Valor: 2.0},
					},
				}, nil
			},
		}
		matches := &mockMatchService{
			listMatchesFn: func(ctx context.Context, filter match.MatchFilter, page int, pageSize int) ([]*match.MatchOutput, int64, error) {
				return roundMatches(), 1, nil
			},
		}
		statsRepo := &mockStatsRepository{}

		service := NewService(repo, matches, statsRepo)
		selected, err := service.ApplyMethods(ctx, input)

		must.NoError(err)
		is.Len(selected, 1)
		is.Equal(1.85, selected[0].Score)
		is.Equal(1.85, *selected[0].HomeTeam.Odd)
	})

	t.Run("stops at first failed step", func(t *testing.T) {
		is := assert.New(t)
		must := require.New(t)

		roboJogosCalls := 0
		repo := &mockRepository{
			findMethodWithStepsFn: func(ctx context.Context, methodID uint) (*Metodo, error) {
				return &Metodo{
					ID: 1,
					MetodoEtapas: []MetodoEtapa{
						{ID: 1, MetodoID: 1, Condicao: "ambos", Estatistica: "frequencia_btts", Operador: "maior", Valor: 0.9},
						{ID: 2, MetodoID: 1, Condicao: "mandante", Estatistica: "frequencia_btts", Operador: "menor", Valor: 0.6},
					},
				}, nil
			},
			findRoboJogosFn: func(ctx context.Context, matchID uint) ([]RoboJogo, error) {
				roboJogosCalls++
				return []RoboJogo{}, nil
			},
		}
		matches := &mockMatchService{
			listMatchesFn: func(ctx context.Context, filter match.MatchFilter, page int, pageSize int) ([]*match.MatchOutput, int64, error) {
				return roundMatches(), 1, nil
			},
		}
		statsRepo := &mockStatsRepository{
			getTeamStatsFn: func(ctx context.Context, teamID uint, tournamentID uint, season string) (*analyse.TeamStatsEntity, error) {
				if teamID == 100 {
					return statsFor(100, 0.5, 2.0, 1.0), nil
				}
				return statsFor(200, 0.4, 1.0, 2.0), nil
			},
		}

		service := NewService(repo, matches, statsRepo)
		selected, err := service.ApplyMethods(ctx, input)

		must.NoError(err)
		is.Empty(selected)
		is.Equal(0, roboJogosCalls)
	})

	t.Run("supports igual operator", func(t *testing.T) {
		is := assert.New(t)
		must := require.New(t)

		repo := &mockRepository{
			findMethodWithStepsFn: func(ctx context.Context, methodID uint) (*Metodo, error) {
				return &Metodo{
					ID: 1,
					MetodoEtapas: []MetodoEtapa{
						{ID: 1, MetodoID: 1, Condicao: "mandante", Estatistica: "frequencia_btts", Operador: "igual", Valor: 0.5},
					},
				}, nil
			},
		}
		matches := &mockMatchService{
			listMatchesFn: func(ctx context.Context, filter match.MatchFilter, page int, pageSize int) ([]*match.MatchOutput, int64, error) {
				return roundMatches(), 1, nil
			},
		}
		statsRepo := &mockStatsRepository{
			getTeamStatsFn: func(ctx context.Context, teamID uint, tournamentID uint, season string) (*analyse.TeamStatsEntity, error) {
				return statsFor(100, 0.5, 2.0, 1.0), nil
			},
		}

		service := NewService(repo, matches, statsRepo)
		selected, err := service.ApplyMethods(ctx, input)

		must.NoError(err)
		is.Len(selected, 1)
		is.Equal(0.5, selected[0].Score)
	})

	t.Run("returns ErrMethodNotFound when method does not exist", func(t *testing.T) {
		is := assert.New(t)

		repo := &mockRepository{
			findMethodWithStepsFn: func(ctx context.Context, methodID uint) (*Metodo, error) {
				return nil, ErrMethodNotFound
			},
		}

		service := NewService(repo, &mockMatchService{}, &mockStatsRepository{})
		_, err := service.ApplyMethods(ctx, input)

		is.ErrorIs(err, ErrMethodNotFound)
	})

	t.Run("skips match when team stats are missing", func(t *testing.T) {
		is := assert.New(t)
		must := require.New(t)

		repo := &mockRepository{
			findMethodWithStepsFn: func(ctx context.Context, methodID uint) (*Metodo, error) {
				return &Metodo{
					ID: 1,
					MetodoEtapas: []MetodoEtapa{
						{ID: 1, MetodoID: 1, Condicao: "ambos", Estatistica: "frequencia_btts", Operador: "menor", Valor: 0.6},
					},
				}, nil
			},
		}
		matches := &mockMatchService{
			listMatchesFn: func(ctx context.Context, filter match.MatchFilter, page int, pageSize int) ([]*match.MatchOutput, int64, error) {
				return roundMatches(), 1, nil
			},
		}
		statsRepo := &mockStatsRepository{
			getTeamStatsFn: func(ctx context.Context, teamID uint, tournamentID uint, season string) (*analyse.TeamStatsEntity, error) {
				if teamID == 200 {
					return nil, analyse.ErrStatsNotFound
				}
				return statsFor(100, 0.5, 2.0, 1.0), nil
			},
		}

		service := NewService(repo, matches, statsRepo)
		selected, err := service.ApplyMethods(ctx, input)

		must.NoError(err)
		is.Empty(selected)
	})

	t.Run("propagates error from match listing", func(t *testing.T) {
		is := assert.New(t)

		repo := &mockRepository{
			findMethodWithStepsFn: func(ctx context.Context, methodID uint) (*Metodo, error) {
				return &Metodo{ID: 1}, nil
			},
		}
		matches := &mockMatchService{
			listMatchesFn: func(ctx context.Context, filter match.MatchFilter, page int, pageSize int) ([]*match.MatchOutput, int64, error) {
				return nil, 0, match.ErrDatabaseError
			},
		}

		service := NewService(repo, matches, &mockStatsRepository{})
		_, err := service.ApplyMethods(ctx, input)

		is.Error(err)
	})
}

func TestService_ListMethods(t *testing.T) {
	ctx := context.Background()

	created := time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)
	modified := time.Date(2026, 2, 3, 4, 5, 6, 0, time.UTC)

	listedMetodos := []Metodo{
		{ID: 1, Tipo: "pre-live", Nome: "BTTS baixo", AlertaChat: "chat-2", Created: &created, Modified: &modified},
		{ID: 2, Tipo: "live", Nome: "Bot over 0.5 HT", AlertaChat: "chat-1"},
	}

	t.Run("maps methods to output", func(t *testing.T) {
		is := assert.New(t)
		must := require.New(t)

		repo := &mockRepository{
			listMethodsFn: func(ctx context.Context, methodType *string) ([]Metodo, error) {
				return listedMetodos, nil
			},
		}

		service := NewService(repo, &mockMatchService{}, &mockStatsRepository{})
		outputs, err := service.ListMethods(ctx, ListMethodsInput{})

		must.NoError(err)
		is.Len(outputs, 2)

		is.Equal(uint(1), outputs[0].ID)
		is.Equal("pre-live", outputs[0].Type)
		is.Equal("BTTS baixo", outputs[0].Name)
		is.Equal("chat-2", outputs[0].AlertChat)
		is.Equal(&created, outputs[0].CreatedAt)
		is.Equal(&modified, outputs[0].UpdatedAt)

		is.Equal("live", outputs[1].Type)
		is.Nil(outputs[1].CreatedAt)
		is.Nil(outputs[1].UpdatedAt)
	})

	t.Run("passes nil type to repository when filter is absent", func(t *testing.T) {
		is := assert.New(t)
		must := require.New(t)

		var received *string
		repo := &mockRepository{
			listMethodsFn: func(ctx context.Context, methodType *string) ([]Metodo, error) {
				received = methodType
				return listedMetodos, nil
			},
		}

		service := NewService(repo, &mockMatchService{}, &mockStatsRepository{})
		_, err := service.ListMethods(ctx, ListMethodsInput{})

		must.NoError(err)
		is.Nil(received)
	})

	t.Run("passes valid type to repository", func(t *testing.T) {
		is := assert.New(t)
		must := require.New(t)

		var received *string
		repo := &mockRepository{
			listMethodsFn: func(ctx context.Context, methodType *string) ([]Metodo, error) {
				received = methodType
				return listedMetodos[:1], nil
			},
		}

		service := NewService(repo, &mockMatchService{}, &mockStatsRepository{})
		_, err := service.ListMethods(ctx, ListMethodsInput{Type: "pre-live"})

		must.NoError(err)
		must.NotNil(received)
		is.Equal("pre-live", *received)
	})

	t.Run("returns ErrInvalidMethodType for invalid type without querying the repository", func(t *testing.T) {
		is := assert.New(t)

		repoCalls := 0
		repo := &mockRepository{
			listMethodsFn: func(ctx context.Context, methodType *string) ([]Metodo, error) {
				repoCalls++
				return listedMetodos, nil
			},
		}

		service := NewService(repo, &mockMatchService{}, &mockStatsRepository{})
		outputs, err := service.ListMethods(ctx, ListMethodsInput{Type: "post-live"})

		is.ErrorIs(err, ErrInvalidMethodType)
		is.Nil(outputs)
		is.Equal(0, repoCalls)
	})

	t.Run("returns empty slice when repository has no methods", func(t *testing.T) {
		is := assert.New(t)
		must := require.New(t)

		repo := &mockRepository{
			listMethodsFn: func(ctx context.Context, methodType *string) ([]Metodo, error) {
				return []Metodo{}, nil
			},
		}

		service := NewService(repo, &mockMatchService{}, &mockStatsRepository{})
		outputs, err := service.ListMethods(ctx, ListMethodsInput{})

		must.NoError(err)
		is.NotNil(outputs)
		is.Empty(outputs)
	})

	t.Run("propagates repository error", func(t *testing.T) {
		is := assert.New(t)

		repo := &mockRepository{
			listMethodsFn: func(ctx context.Context, methodType *string) ([]Metodo, error) {
				return nil, ErrDatabaseError
			},
		}

		service := NewService(repo, &mockMatchService{}, &mockStatsRepository{})
		outputs, err := service.ListMethods(ctx, ListMethodsInput{})

		is.ErrorIs(err, ErrDatabaseError)
		is.Nil(outputs)
	})
}
