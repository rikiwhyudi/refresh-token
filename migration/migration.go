package migration

import (
	"fmt"
	"log"
	"refresh-token/internal/domain/model"

	"gorm.io/gorm"
)

func AutoMigrate(db *gorm.DB) {
	log.Println("Running database migrations...")

	err := db.AutoMigrate(
		&model.User{},
		&model.UserSession{})

	if err != nil {
		log.Fatalf("Failed to auto-migrate database: %v", err)
	}

	fmt.Println("Database migrated successfully!")
}
