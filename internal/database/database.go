package database

import (
	"room-mate-api/internal/config"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func Load(cfg *config.Config) (*gorm.DB, error) {
	return gorm.Open(postgres.Open(cfg.DatabaseURL), &gorm.Config{})
}
