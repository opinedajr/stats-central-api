package rounds

import "time"

type Match struct {
	ID            uint   `gorm:"primaryKey;column:id"`
	ProviderID    *int64 `gorm:"column:provider_id"`
	TournamentID  uint   `gorm:"column:liga_id"`
	Season        string `gorm:"column:temporada"`
	Round         int    `gorm:"column:rodada"`
	DateTimestamp *int64 `gorm:"column:data_timestamp"`
	Status        string `gorm:"column:status"`
	Time          int    `gorm:"column:tempo"`

	HomeTeamID                   uint     `gorm:"column:time_mandante_id"`
	HomeTeamGoals                int      `gorm:"column:time_mandante_gols"`
	HomeTeamOdd                  *float64 `gorm:"column:time_mandante_odd"`
	HomeTeamExpectedGoals        *float64 `gorm:"column:time_mandante_xg"`
	HomeTeamGoalsPerXG           *float64 `gorm:"column:time_mandante_exg"`
	HomeTeamShotsPerGoal         *float64 `gorm:"column:time_mandante_echutes"`
	HomeTeamShotsOnTargetPerGoal *float64 `gorm:"column:time_mandante_echutes_gol"`
	HomeTeamPossession           int      `gorm:"column:time_mandante_posse_bola"`
	HomeTeamShotsOnTarget        int      `gorm:"column:time_mandante_chutes_gol"`
	HomeTeamShotsOffTarget       int      `gorm:"column:time_mandante_chutes_fora"`
	HomeTeamCorners              int      `gorm:"column:time_mandante_escanteios"`
	HomeTeamOffsides             int      `gorm:"column:time_mandante_impedimentos"`
	HomeTeamFouls                int      `gorm:"column:time_mandante_faltas"`

	AwayTeamID                   uint     `gorm:"column:time_visitante_id"`
	AwayTeamGoals                int      `gorm:"column:time_visitante_gols"`
	AwayTeamOdd                  *float64 `gorm:"column:time_visitante_odd"`
	AwayTeamExpectedGoals        *float64 `gorm:"column:time_visitante_xg"`
	AwayTeamGoalsPerXG           *float64 `gorm:"column:time_visitante_exg"`
	AwayTeamShotsPerGoal         *float64 `gorm:"column:time_visitante_echutes"`
	AwayTeamShotsOnTargetPerGoal *float64 `gorm:"column:time_visitante_echutes_gol"`
	AwayTeamPossession           int      `gorm:"column:time_visitante_posse_bola"`
	AwayTeamShotsOnTarget        int      `gorm:"column:time_visitante_chutes_gol"`
	AwayTeamShotsOffTarget       int      `gorm:"column:time_visitante_chutes_fora"`
	AwayTeamCorners              int      `gorm:"column:time_visitante_escanteios"`
	AwayTeamOffsides             int      `gorm:"column:time_visitante_impedimentos"`
	AwayTeamFouls                int      `gorm:"column:time_visitante_faltas"`

	DrawOdd    *float64 `gorm:"column:empate_odd"`
	BTTSOdd    *float64 `gorm:"column:btts_odd"`
	Over15Odd  *float64 `gorm:"column:over15_odd"`
	Over25Odd  *float64 `gorm:"column:over25_odd"`
	Under25Odd *float64 `gorm:"column:under25_odd"`

	Over05     bool `gorm:"column:over05"`
	Over15     bool `gorm:"column:over15"`
	Over25     bool `gorm:"column:over25"`
	Over35     bool `gorm:"column:over35"`
	Over45     bool `gorm:"column:over45"`
	BTTS       bool `gorm:"column:btts"`
	Corners85  bool `gorm:"column:cantos85"`
	Corners105 bool `gorm:"column:cantos105"`
	Corners125 bool `gorm:"column:cantos125"`

	Occurrences   bool `gorm:"column:ocorrencias"`
	FirstToScore  *int `gorm:"column:primeiro_marcar"`
	SecondToScore *int `gorm:"column:segundo_marcar"`
	ThirdToScore  *int `gorm:"column:terceiro_marcar"`
	Goal1Minute   *int `gorm:"column:minuto_gol1"`
	Goal2Minute   *int `gorm:"column:minuto_gol2"`
	Goal3Minute   *int `gorm:"column:minuto_gol3"`

	CreatedAt time.Time `gorm:"column:created;autoCreateTime"`
	UpdatedAt time.Time `gorm:"column:modified;autoUpdateTime"`
}

func (Match) TableName() string {
	return "jogos"
}
