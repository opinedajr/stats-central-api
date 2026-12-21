package methods

import (
	"context"
	"errors"
	"math"
	"strings"

	"github.com/opinedajr/stats-central-api/internal/analyse"
	"github.com/opinedajr/stats-central-api/internal/match"
)

const roundMatchesPageSize = 100

type Service interface {
	ApplyMethods(ctx context.Context, input ApplyMethodsInput) ([]*SelectedMatchOutput, error)
	ListMethods(ctx context.Context, input ListMethodsInput) ([]*MethodOutput, error)
}

type service struct {
	repo      Repository
	matches   match.Service
	statsRepo analyse.StatsRepository
}

var _ Service = (*service)(nil)

func NewService(repo Repository, matches match.Service, statsRepo analyse.StatsRepository) Service {
	return &service{
		repo:      repo,
		matches:   matches,
		statsRepo: statsRepo,
	}
}

func (s *service) ApplyMethods(ctx context.Context, input ApplyMethodsInput) ([]*SelectedMatchOutput, error) {
	metodo, err := s.repo.FindMethodWithSteps(ctx, input.MethodID)
	if err != nil {
		return nil, err
	}

	matches, _, err := s.matches.ListMatches(ctx, match.MatchFilter{
		TournamentID: &input.TournamentID,
		Season:       &input.Season,
		Round:        &input.Round,
	}, 1, roundMatchesPageSize)
	if err != nil {
		return nil, err
	}

	selected := []*SelectedMatchOutput{}
	for _, m := range matches {
		output, ok, err := s.evaluateMatch(ctx, metodo, m, input)
		if err != nil {
			return nil, err
		}
		if ok {
			selected = append(selected, output)
		}
	}

	return selected, nil
}

func (s *service) ListMethods(ctx context.Context, input ListMethodsInput) ([]*MethodOutput, error) {
	var methodType *string

	trimmed := strings.TrimSpace(input.Type)
	if trimmed != "" {
		if trimmed != "pre-live" && trimmed != "live" {
			return nil, ErrInvalidMethodType
		}
		methodType = &trimmed
	}

	metodos, err := s.repo.ListMethods(ctx, methodType)
	if err != nil {
		return nil, err
	}

	outputs := make([]*MethodOutput, len(metodos))
	for i, metodo := range metodos {
		outputs[i] = &MethodOutput{
			ID:        metodo.ID,
			Type:      metodo.Tipo,
			Name:      metodo.Nome,
			AlertChat: metodo.AlertaChat,
			CreatedAt: metodo.Created,
			UpdatedAt: metodo.Modified,
		}
	}

	return outputs, nil
}

func (s *service) evaluateMatch(ctx context.Context, metodo *Metodo, m *match.MatchOutput, input ApplyMethodsInput) (*SelectedMatchOutput, bool, error) {
	homeStats, err := s.statsRepo.GetTeamStats(ctx, m.HomeTeamID, input.TournamentID, input.Season)
	if err != nil {
		if errors.Is(err, analyse.ErrStatsNotFound) {
			return nil, false, nil
		}
		return nil, false, err
	}

	awayStats, err := s.statsRepo.GetTeamStats(ctx, m.AwayTeamID, input.TournamentID, input.Season)
	if err != nil {
		if errors.Is(err, analyse.ErrStatsNotFound) {
			return nil, false, nil
		}
		return nil, false, err
	}

	score := 0.0
	for _, etapa := range metodo.MetodoEtapas {
		stepScore, passed := evaluateStep(etapa, homeStats, awayStats, m.HomeTeamOdd, m.AwayTeamOdd)
		score += stepScore

		if !passed {
			return nil, false, nil
		}
	}

	roboJogos, err := s.repo.FindRoboJogos(ctx, m.ID)
	if err != nil {
		return nil, false, err
	}

	outputs := make([]RoboJogoOutput, len(roboJogos))
	for i, jogo := range roboJogos {
		outputs[i] = RoboJogoOutput{
			ID:       jogo.ID,
			RoboID:   jogo.RoboID,
			MetodoID: jogo.MetodoID,
		}
	}

	return &SelectedMatchOutput{
		MatchID:       m.ID,
		TournamentID:  m.TournamentID,
		Season:        m.Season,
		Round:         m.Round,
		DateTimestamp: m.DateTimestamp,
		HomeTeamID:    m.HomeTeamID,
		AwayTeamID:    m.AwayTeamID,
		HomeTeamOdd:   m.HomeTeamOdd,
		AwayTeamOdd:   m.AwayTeamOdd,
		Score:         math.Round(score*10000) / 10000,
		HomeTeam:      toTeamStatsSide(homeStats, m.HomeTeamName, m.HomeTeamOdd),
		AwayTeam:      toTeamStatsSide(awayStats, m.AwayTeamName, m.AwayTeamOdd),
		RoboJogos:     outputs,
	}, true, nil
}

func evaluateStep(etapa MetodoEtapa, home *analyse.TeamStatsEntity, away *analyse.TeamStatsEntity, homeOdd *float64, awayOdd *float64) (float64, bool) {
	if etapa.Condicao == "ambos" {
		return evaluateBothStep(etapa, home, away, homeOdd, awayOdd)
	}

	stats := home
	odd := homeOdd
	if etapa.Condicao == "visitante" {
		stats = away
		odd = awayOdd
	}

	value := statValue(stats, etapa.Estatistica, odd)
	return value, compare(value, etapa.Operador, etapa.Valor)
}

func evaluateBothStep(etapa MetodoEtapa, home *analyse.TeamStatsEntity, away *analyse.TeamStatsEntity, homeOdd *float64, awayOdd *float64) (float64, bool) {
	if etapa.Estatistica == "media_gols_marcados" {
		homeScored := statValue(home, "media_gols_marcados", homeOdd)
		homeConceded := statValue(home, "media_gols_sofridos", homeOdd)
		awayScored := statValue(away, "media_gols_marcados", awayOdd)
		awayConceded := statValue(away, "media_gols_sofridos", awayOdd)

		media1 := (homeScored + awayConceded) / 2
		media2 := (homeConceded + awayScored) / 2

		passed := compare(media1, etapa.Operador, etapa.Valor) && compare(media2, etapa.Operador, etapa.Valor)
		return media1 + media2, passed
	}

	homeValue := statValue(home, etapa.Estatistica, homeOdd)
	awayValue := statValue(away, etapa.Estatistica, awayOdd)

	passed := compare(homeValue, etapa.Operador, etapa.Valor) && compare(awayValue, etapa.Operador, etapa.Valor)
	return homeValue + awayValue, passed
}

func statValue(stats *analyse.TeamStatsEntity, estatistica string, odd *float64) float64 {
	if estatistica == "odd" {
		if odd == nil {
			return 0
		}
		return *odd
	}

	getter, ok := statGetters[estatistica]
	if !ok || stats == nil {
		return 0
	}

	value := getter(stats)
	if value == nil {
		return 0
	}

	return *value
}

func compare(value float64, operador string, target float64) bool {
	switch operador {
	case "maior":
		return value > target
	case "menor":
		return value < target
	case "igual":
		return value == target
	default:
		return false
	}
}

func toTeamStatsSide(stats *analyse.TeamStatsEntity, teamName *string, odd *float64) *TeamStatsSide {
	name := ""
	if teamName != nil {
		name = *teamName
	}

	return &TeamStatsSide{
		TeamName: name,
		Odd:      odd,

		AvgGoalsScored:     stats.AvgGoalsScored,
		AvgGoalsConceded:   stats.AvgGoalsConceded,
		AvgCornersScored:   stats.AvgCornersScored,
		AvgCornersConceded: stats.AvgCornersConceded,
		FrequencyBTTS:      stats.FrequencyBTTS,
		FrequencyOver05HT:  stats.FrequencyOver05HT,
		FrequencyOver15HT:  stats.FrequencyOver15HT,
		FrequencyOver15:    stats.FrequencyOver15,
		FrequencyOver25:    stats.FrequencyOver25,
		FrequencyOver35:    stats.FrequencyOver35,
		FrequencyCorners85: stats.FrequencyCorners85,

		AvgGoalsScoredHome:     stats.AvgGoalsScoredHome,
		AvgGoalsConcededHome:   stats.AvgGoalsConcededHome,
		AvgCornersScoredHome:   stats.AvgCornersScoredHome,
		AvgCornersConcededHome: stats.AvgCornersConcededHome,
		FrequencyBTTSHome:      stats.FrequencyBTTSHome,
		FrequencyOver05HTHome:  stats.FrequencyOver05HTHome,
		FrequencyOver15HTHome:  stats.FrequencyOver15HTHome,
		FrequencyOver15Home:    stats.FrequencyOver15Home,
		FrequencyOver25Home:    stats.FrequencyOver25Home,
		FrequencyOver35Home:    stats.FrequencyOver35Home,
		FrequencyCorners85Home: stats.FrequencyCorners85Home,

		AvgGoalsScoredAway:     stats.AvgGoalsScoredAway,
		AvgGoalsConcededAway:   stats.AvgGoalsConcededAway,
		AvgCornersScoredAway:   stats.AvgCornersScoredAway,
		AvgCornersConcededAway: stats.AvgCornersConcededAway,
		FrequencyBTTSAway:      stats.FrequencyBTTSAway,
		FrequencyOver05HTAway:  stats.FrequencyOver05HTAway,
		FrequencyOver15HTAway:  stats.FrequencyOver15HTAway,
		FrequencyOver15Away:    stats.FrequencyOver15Away,
		FrequencyOver25Away:    stats.FrequencyOver25Away,
		FrequencyOver35Away:    stats.FrequencyOver35Away,
		FrequencyCorners85Away: stats.FrequencyCorners85Away,

		FrequencyFirstToScoreHome: stats.FrequencyFirstToScoreHome,
		FrequencyFirstToScoreAway: stats.FrequencyFirstToScoreAway,
		FrequencyGoal70Home:       stats.FrequencyGoal70Home,
		FrequencyGoal70Away:       stats.FrequencyGoal70Away,
		FrequencyGoal45Home:       stats.FrequencyGoal45Home,
		FrequencyGoal45Away:       stats.FrequencyGoal45Away,
		FrequencyGoal30Home:       stats.FrequencyGoal30Home,
		FrequencyGoal30Away:       stats.FrequencyGoal30Away,
		FrequencyGoal20Home:       stats.FrequencyGoal20Home,
		FrequencyGoal20Away:       stats.FrequencyGoal20Away,
	}
}

var statGetters = map[string]func(*analyse.TeamStatsEntity) *float64{
	"media_gols_marcados":               func(s *analyse.TeamStatsEntity) *float64 { return s.AvgGoalsScored },
	"media_gols_sofridos":               func(s *analyse.TeamStatsEntity) *float64 { return s.AvgGoalsConceded },
	"media_cantos_marcados":             func(s *analyse.TeamStatsEntity) *float64 { return s.AvgCornersScored },
	"media_cantos_sofridos":             func(s *analyse.TeamStatsEntity) *float64 { return s.AvgCornersConceded },
	"frequencia_btts":                   func(s *analyse.TeamStatsEntity) *float64 { return s.FrequencyBTTS },
	"frequencia_over05ht":               func(s *analyse.TeamStatsEntity) *float64 { return s.FrequencyOver05HT },
	"frequencia_over15ht":               func(s *analyse.TeamStatsEntity) *float64 { return s.FrequencyOver15HT },
	"frequencia_over15":                 func(s *analyse.TeamStatsEntity) *float64 { return s.FrequencyOver15 },
	"frequencia_over25":                 func(s *analyse.TeamStatsEntity) *float64 { return s.FrequencyOver25 },
	"frequencia_over35":                 func(s *analyse.TeamStatsEntity) *float64 { return s.FrequencyOver35 },
	"frequencia_cantos85":               func(s *analyse.TeamStatsEntity) *float64 { return s.FrequencyCorners85 },
	"media_gols_marcados_mandante":      func(s *analyse.TeamStatsEntity) *float64 { return s.AvgGoalsScoredHome },
	"media_gols_sofridos_mandante":      func(s *analyse.TeamStatsEntity) *float64 { return s.AvgGoalsConcededHome },
	"media_cantos_marcados_mandante":    func(s *analyse.TeamStatsEntity) *float64 { return s.AvgCornersScoredHome },
	"media_cantos_sofridos_mandante":    func(s *analyse.TeamStatsEntity) *float64 { return s.AvgCornersConcededHome },
	"frequencia_btts_mandante":          func(s *analyse.TeamStatsEntity) *float64 { return s.FrequencyBTTSHome },
	"frequencia_over05ht_mandante":      func(s *analyse.TeamStatsEntity) *float64 { return s.FrequencyOver05HTHome },
	"frequencia_over15ht_mandante":      func(s *analyse.TeamStatsEntity) *float64 { return s.FrequencyOver15HTHome },
	"frequencia_over15_mandante":        func(s *analyse.TeamStatsEntity) *float64 { return s.FrequencyOver15Home },
	"frequencia_over25_mandante":        func(s *analyse.TeamStatsEntity) *float64 { return s.FrequencyOver25Home },
	"frequencia_over35_mandante":        func(s *analyse.TeamStatsEntity) *float64 { return s.FrequencyOver35Home },
	"frequencia_cantos85_mandante":      func(s *analyse.TeamStatsEntity) *float64 { return s.FrequencyCorners85Home },
	"media_gols_marcados_visitante":     func(s *analyse.TeamStatsEntity) *float64 { return s.AvgGoalsScoredAway },
	"media_gols_sofridos_visitante":     func(s *analyse.TeamStatsEntity) *float64 { return s.AvgGoalsConcededAway },
	"media_cantos_marcados_visitante":   func(s *analyse.TeamStatsEntity) *float64 { return s.AvgCornersScoredAway },
	"media_cantos_sofridos_visitante":   func(s *analyse.TeamStatsEntity) *float64 { return s.AvgCornersConcededAway },
	"frequencia_btts_visitante":         func(s *analyse.TeamStatsEntity) *float64 { return s.FrequencyBTTSAway },
	"frequencia_over05ht_visitante":     func(s *analyse.TeamStatsEntity) *float64 { return s.FrequencyOver05HTAway },
	"frequencia_over15ht_visitante":     func(s *analyse.TeamStatsEntity) *float64 { return s.FrequencyOver15HTAway },
	"frequencia_over15_visitante":       func(s *analyse.TeamStatsEntity) *float64 { return s.FrequencyOver15Away },
	"frequencia_over25_visitante":       func(s *analyse.TeamStatsEntity) *float64 { return s.FrequencyOver25Away },
	"frequencia_over35_visitante":       func(s *analyse.TeamStatsEntity) *float64 { return s.FrequencyOver35Away },
	"frequencia_cantos85_visitante":     func(s *analyse.TeamStatsEntity) *float64 { return s.FrequencyCorners85Away },
	"frequencia_primeiro_marcar_mandante": func(s *analyse.TeamStatsEntity) *float64 {
		return s.FrequencyFirstToScoreHome
	},
	"frequencia_primeiro_marcar_visitante": func(s *analyse.TeamStatsEntity) *float64 {
		return s.FrequencyFirstToScoreAway
	},
	"frequencia_gol_70_mandante": func(s *analyse.TeamStatsEntity) *float64 { return s.FrequencyGoal70Home },
	"frequencia_gol_70_visitante": func(s *analyse.TeamStatsEntity) *float64 { return s.FrequencyGoal70Away },
	"frequencia_gol_45_mandante": func(s *analyse.TeamStatsEntity) *float64 { return s.FrequencyGoal45Home },
	"frequencia_gol_45_visitante": func(s *analyse.TeamStatsEntity) *float64 { return s.FrequencyGoal45Away },
	"frequencia_gol_30_mandante": func(s *analyse.TeamStatsEntity) *float64 { return s.FrequencyGoal30Home },
	"frequencia_gol_30_visitante": func(s *analyse.TeamStatsEntity) *float64 { return s.FrequencyGoal30Away },
	"frequencia_gol_20_mandante": func(s *analyse.TeamStatsEntity) *float64 { return s.FrequencyGoal20Home },
	"frequencia_gol_20_visitante": func(s *analyse.TeamStatsEntity) *float64 { return s.FrequencyGoal20Away },
}
