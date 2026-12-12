package database

import (
	"fmt"

	"github.com/aimmetal-tech/1ztrip/server/internal/model"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

// OpenPostgres opens the GORM Postgres connection and migrates application tables.
func OpenPostgres(dsn string) (*gorm.DB, error) {
	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{TranslateError: true})
	if err != nil {
		return nil, fmt.Errorf("open postgres: %w", err)
	}
	if err := db.AutoMigrate(&model.User{}); err != nil {
		return nil, fmt.Errorf("migrate postgres: %w", err)
	}
	if err := db.AutoMigrate(&model.Conversation{}); err != nil {
		return nil, fmt.Errorf("migrate postgres: %w", err)
	}
	if err := db.AutoMigrate(&model.Message{}); err != nil {
		return nil, fmt.Errorf("migrate postgres: %w", err)
	}
	if err := db.AutoMigrate(&model.ToolCall{}); err != nil {
		return nil, fmt.Errorf("migrate postgres: %w", err)
	}
	if err := db.AutoMigrate(&model.AsyncPlanTask{}); err != nil {
		return nil, fmt.Errorf("migrate postgres: %w", err)
	}
	if err := db.AutoMigrate(&model.SavedJourney{}, &model.JourneyWrite{}); err != nil {
		return nil, fmt.Errorf("migrate saved journeys: %w", err)
	}
	return db, nil
}
