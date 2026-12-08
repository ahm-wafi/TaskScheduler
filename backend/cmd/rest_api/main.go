package main

import (
	"backend/api/server"
	config "backend/configs"
	"backend/internal/app/rest_api/database"
	"backend/internal/app/rest_api/middleware"
	"log"
)

func main() {
	// Load configuration from .env file
	cfg, err := config.LoadConfig("configs/dev.env")
	if err != nil {
		// Try alternative path
		cfg, err = config.LoadConfig("../configs/dev.env")
		if err != nil {
			log.Fatal("Failed to load configuration from multiple paths:", err)
		}
	}

	// Debug: Print configuration values
	log.Printf("Database config: Host=%s, Port=%s, User=%s, DBName=%s",
		cfg.Database.Host, cfg.Database.Port, cfg.Database.User, cfg.Database.DBName)

	// Anyone who knows the token secret can forge logins, so don't start without a private one
	if cfg.JWT.Secret == "" {
		log.Fatal("JWT_SECRET is not set. Add it to configs/dev.env (see configs/dev.env.example).")
	}
	middleware.SetJWTSecret(cfg.JWT.Secret)

	// Initialize database connection using config
	err = database.Connect(cfg.Database.Host, cfg.Database.Port, cfg.Database.User, cfg.Database.Password, cfg.Database.DBName)
	if err != nil {
		log.Fatal("Failed to connect to database:", err)
	}
	defer database.Close()

	// Start server on SERVER_PORT
	server.Server(cfg.Server.Port)
}
