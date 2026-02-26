package database

import (
	"backend/internal/app/rest_api/migrate"
	"fmt"
	"log"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

var DB *gorm.DB

// Connect initializes the database connection using GORM
func Connect(host, port, user, password, dbname string) error {
	// Validate parameters
	if host == "" || port == "" || user == "" || password == "" || dbname == "" {
		return fmt.Errorf("missing required database connection parameters")
	}

	dsn := fmt.Sprintf("host=%s port=%s user=%s password=%s dbname=%s sslmode=disable TimeZone=UTC",
		host, port, user, password, dbname)

	log.Printf("Attempting to connect to database with DSN: host=%s port=%s user=%s dbname=%s",
		host, port, user, dbname)

	var err error
	DB, err = gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		return fmt.Errorf("failed to connect to database: %w", err)
	}

	log.Println("Database connected successfully with GORM")

	// Run proper migrations with enum creation
	if err := migrate.Migrate(DB); err != nil {
		return fmt.Errorf("failed to migrate database: %w", err)
	}

	return nil
}

// Close closes the database connection
func Close() error {
	sqlDB, err := DB.DB()
	if err != nil {
		return err
	}
	return sqlDB.Close()
}
