package server

import (
	"backend/api/server/router"

	"github.com/gin-gonic/gin"
)

func Server() {
	// Create a Gin router with default middleware (logger and recovery)
	app := gin.Default()

	// Routes
	router.Routes(app)

	// Start server on port 8080 (default)
	// Server will listen on 0.0.0.0:8080 (localhost:8080 on Windows)
	app.Run()
}
