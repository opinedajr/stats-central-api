package methods

import "time"

type Metodo struct {
	ID          uint          `gorm:"column:id"`
	Tipo        string        `gorm:"column:tipo"`
	Nome        string        `gorm:"column:nome"`
	AlertaChat  string        `gorm:"column:alerta_chat"`
	Created     *time.Time    `gorm:"column:created"`
	Modified    *time.Time    `gorm:"column:modified"`
	MetodoEtapas []MetodoEtapa `gorm:"foreignKey:MetodoID;references:ID"`
}

func (Metodo) TableName() string {
	return "metodos"
}

type MetodoEtapa struct {
	ID          uint       `gorm:"column:id"`
	MetodoID    uint       `gorm:"column:metodo_id"`
	Descricao   string     `gorm:"column:descricao"`
	Condicao    string     `gorm:"column:condicao"`
	Estatistica string     `gorm:"column:estatistica"`
	Operador    string     `gorm:"column:operador"`
	Valor       float64    `gorm:"column:valor"`
	Created     *time.Time `gorm:"column:created"`
	Modified    *time.Time `gorm:"column:modified"`
}

func (MetodoEtapa) TableName() string {
	return "metodo_etapas"
}

type RoboJogo struct {
	ID       uint `gorm:"column:id"`
	RoboID   uint `gorm:"column:robo_id"`
	MetodoID uint `gorm:"column:metodo_id"`
	JogoID   uint `gorm:"column:jogo_id"`
}

func (RoboJogo) TableName() string {
	return "robo_jogos"
}
