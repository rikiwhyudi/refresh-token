package infrastructure

import (
	"fmt"
	"log"
	"refresh-token/config"
	"time"

	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

var db *gorm.DB

func InitDB() {
	dsn := fmt.Sprintf("%s:%s@tcp(%s:%d)/%s?charset=utf8mb4&parseTime=True&loc=Local",
		config.AppConfig.Database.User,
		config.AppConfig.Database.Password,
		config.AppConfig.Database.Host,
		config.AppConfig.Database.Port,
		config.AppConfig.Database.Name,
	)

	var err error
	db, err = gorm.Open(mysql.Open(dsn), &gorm.Config{})
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}

	// Ambil underlying *sql.DB untuk atur pooling
	sqlDB, err := db.DB()
	if err != nil {
		log.Fatalf("Failed to get sql.DB from gorm: %v", err)
	}

	// Set database pooling config
	sqlDB.SetMaxIdleConns(10)                  // idle connections
	sqlDB.SetMaxOpenConns(100)                 // max open connections
	sqlDB.SetConnMaxLifetime(30 * time.Minute) // max lifetime per connection
	sqlDB.SetConnMaxIdleTime(10 * time.Minute) // max idle time

	fmt.Println("Database connection established with pooling!")
}

func GetDB() *gorm.DB {
	return db
}

// Optional untuk cleanup
func CloseDB() {
	if db == nil {
		return
	}
	sqlDB, err := db.DB()
	if err == nil {
		_ = sqlDB.Close()
	}
}
