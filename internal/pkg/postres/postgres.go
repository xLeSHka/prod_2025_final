package db

import (
	"errors"
	"fmt"
	_ "github.com/lib/pq"
	"github.com/pressly/goose"
	"github.com/xLeSHka/prod_2025_final/internal/pkg/config"
	"go.uber.org/zap"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

var ErrFailedOpenDb = errors.New("postgres: failed open connection with postgres")

func New(config config.Config, log *zap.Logger) (*gorm.DB, error) {
	gormConfig := &gorm.Config{
		Logger:         logger.Default.LogMode(logger.Info),
		TranslateError: true,
	}
	db, err := gorm.Open(postgres.New(postgres.Config{
		DSN:                  fmt.Sprintf("user=%s password=%s dbname=%s host=%s port=%d sslmode=disable", config.PostgresUser, config.PostgresPassword, config.PostgresDB, config.PostgresHost, config.PostgresPort),
		PreferSimpleProtocol: true,
	}), gormConfig)

	if err != nil {
		return nil, fmt.Errorf("%w, error: %w", ErrFailedOpenDb, err)
	}
	return db, nil
}
func MigrationDb(db *gorm.DB) error {
	if err := goose.SetDialect("postgres"); err != nil {
		return err
	}
	DB, err := db.DB()
	if err != nil {
		return err
	}
	if err := goose.Up(DB, "migrations"); err != nil {
		return err
	}
	return nil
}
