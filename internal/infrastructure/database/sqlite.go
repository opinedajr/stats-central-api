package database

import (
	"context"
	"database/sql"
	"fmt"

	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
	gormlogger "gorm.io/gorm/logger"

	"github.com/opinedajr/stats-central-api/internal/shared/config"
	"github.com/opinedajr/stats-central-api/internal/shared/logger"
)

type SQLiteDatabase struct {
	cfg   config.DatabaseConfig
	log   logger.Logger
	db    *gorm.DB
	sqlDB *sql.DB
}

var _ DatabaseConnection = (*SQLiteDatabase)(nil)
var _ TestDatabaseConnection = (*SQLiteDatabase)(nil)

func NewSQLiteDatabase(cfg config.DatabaseConfig, log logger.Logger) *SQLiteDatabase {
	return &SQLiteDatabase{
		cfg: cfg,
		log: log,
	}
}

func (s *SQLiteDatabase) Connect(ctx context.Context) (*gorm.DB, error) {
	if s.db != nil {
		return s.db, nil
	}

	db, err := gorm.Open(sqlite.Open(s.cfg.Name), &gorm.Config{
		Logger: gormlogger.Default.LogMode(gormlogger.Silent),
	})
	if err != nil {
		return nil, fmt.Errorf("failed to create test database: %w", err)
	}

	sqlDB, err := db.DB()
	if err != nil {
		return nil, fmt.Errorf("failed to get database instance: %w", err)
	}

	s.log.Info(ctx, "database connection established", "database", s.cfg.Name)

	s.db = db
	s.sqlDB = sqlDB

	return s.db, nil
}

func (s *SQLiteDatabase) Close() error {
	if s.sqlDB != nil {
		return s.sqlDB.Close()
	}
	return nil
}

func (s *SQLiteDatabase) Ping() error {
	if s.sqlDB == nil {
		return fmt.Errorf("database not connected")
	}
	return s.sqlDB.Ping()
}

func (s *SQLiteDatabase) Migrate(models ...interface{}) error {
	if len(models) == 0 {
		return fmt.Errorf("no models provided for migration")
	}
	if s.db == nil {
		return fmt.Errorf("database not connected")
	}
	return s.db.AutoMigrate(models...)
}
