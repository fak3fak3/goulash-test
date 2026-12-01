package db

import (
	"context"
	"fmt"

	"goulash/scraper/models"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func Open(dsn string) (*gorm.DB, error) {
	return gorm.Open(postgres.Open(dsn), &gorm.Config{})
}

func Migrate(ctx context.Context, database *gorm.DB) error {
	return database.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Exec("CREATE SCHEMA IF NOT EXISTS ingestion").Error; err != nil {
			return fmt.Errorf("create ingestion schema: %w", err)
		}
		return tx.AutoMigrate(&models.Source{}, &models.CollectionRun{}, &models.Observation{})
	})
}
