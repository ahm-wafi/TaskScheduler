package server

import (
	"backend/api/server/router"
	"log"

	"github.com/gin-gonic/gin"
)

func Server(port string) {
	// Create a Gin router with default middleware (logger and recovery)
	app := gin.Default()

	// Routes
	router.Routes(app)

	// Listen on all interfaces at SERVER_PORT (8080 by default)
	if err := app.Run(":" + port); err != nil {
		log.Fatal("Server stopped: ", err)
	}
}
