package teams

import "time"

type Team struct {
	ID         uint      `gorm:"primaryKey;autoIncrement"`
	ProviderID *int      `gorm:"column:provider_id"`
	Name       string    `gorm:"column:name;type:varchar(40);not null"`
	Country    string    `gorm:"column:country;type:varchar(40);not null"`
	CreatedAt  time.Time `gorm:"column:created_at;autoCreateTime"`
	UpdatedAt  time.Time `gorm:"column:updated_at;autoUpdateTime"`
}

func (Team) TableName() string {
	return "teams"
}
