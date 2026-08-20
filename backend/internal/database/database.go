package database

import (
	"fmt"

	"gorm.io/driver/postgres"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"

	"web-novel-incubation/backend/internal/config"
	"web-novel-incubation/backend/internal/domain"
)

func Open(cfg config.Config) (*gorm.DB, error) {
	var dialector gorm.Dialector
	switch cfg.DatabaseDriver {
	case "sqlite":
		dialector = sqlite.Open(cfg.DatabaseURL)
	case "postgres":
		dialector = postgres.Open(cfg.DatabaseURL)
	default:
		return nil, fmt.Errorf("unsupported DATABASE_DRIVER %q", cfg.DatabaseDriver)
	}

	level := logger.Warn
	if cfg.AppEnv == "development" {
		level = logger.Info
	}
	return gorm.Open(dialector, &gorm.Config{Logger: logger.Default.LogMode(level)})
}

func Migrate(db *gorm.DB) error {
	return db.AutoMigrate(
		&domain.Work{},
		&domain.Chapter{},
		&domain.ComicEpisode{},
		&domain.ComicPage{},
	)
}
