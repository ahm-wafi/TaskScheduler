package main

import (
	config "backend/configs"
	"backend/internal/app/rest_api/database"
	"log"
)

func main() {
	// Load configuration
	cfg, err := config.LoadConfig("configs/dev.env")
	if err != nil {
		log.Fatal("Failed to load configuration:", err)
	}

	// Connect to database (this will also run auto-migration)
	log.Println("Connecting to database and running migrations...")
	err = database.Connect(cfg.Database.Host, cfg.Database.Port, cfg.Database.User, cfg.Database.Password, cfg.Database.DBName)
	if err != nil {
		log.Fatal("Failed to connect to database:", err)
	}
	defer database.Close()

	log.Println("Migrations completed successfully!")
}
