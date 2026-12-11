package config

import (
	"github.com/caarlos0/env/v10"
	"github.com/joho/godotenv"
)

type Config struct {
	Server   ServerConfig
	Database DatabaseConfig
	Logging  LoggingConfig
	Provider ProviderConfig
}

type ServerConfig struct {
	Port string `env:"SERVER_PORT" envDefault:"3030"`
}

type DatabaseConfig struct {
	Driver   string `env:"DB_DRIVER" envDefault:"postgres"`
	Host     string `env:"DB_HOST,required"`
	Port     string `env:"DB_PORT,required"`
	User     string `env:"DB_USER,required"`
	Password string `env:"DB_PASSWORD,required"`
	Name     string `env:"DB_NAME,required"`
}

type LoggingConfig struct {
	Level string `env:"LOG_LEVEL" envDefault:"error"`
}

type ProviderConfig struct {
	Provider           string `env:"PROVIDER" envDefault:"apifootball"`
	APIFootballKey     string `env:"API_FOOTBALL_KEY"`
	APIFootballBaseURL string `env:"API_FOOTBALL_BASE_URL" envDefault:"https://v3.football.api-sports.io"`
	OddsBookmakerID    int    `env:"ODDS_BOOKMAKER_ID" envDefault:"8"`
}

func Load() (*Config, error) {
	_ = godotenv.Load()
	cfg := &Config{}
	if err := env.Parse(cfg); err != nil {
		return nil, err
	}
	return cfg, nil
}
