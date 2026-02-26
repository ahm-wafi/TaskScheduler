package router

import (
	"backend/internal/app/rest_api/handlers"
	"backend/internal/app/rest_api/middleware"

	"github.com/gin-gonic/gin"
)

func Routes(route *gin.Engine) {

	// events
	// add (event type)
	route.POST("/events", middleware.AuthRequired(), func(c *gin.Context) {
		handlers.AddEvent(c)
	})

	// update (event type)
	route.PUT("/events/:id", middleware.AuthRequired(), func(c *gin.Context) {
		handlers.UpdateEvent(c)
	})

	// delete (event type)
	route.DELETE("/events/:id", middleware.AuthRequired(), func(c *gin.Context) {
		handlers.DeleteEvent(c)
	})
	// get all (event type)
	route.GET("/events", middleware.AuthRequired(), func(c *gin.Context) {
		handlers.GetAllEvents(c)
	})
	// timer ticker (event type)

	// workspace
	route.POST("/workspaces", middleware.AuthRequired(), func(c *gin.Context) {
		handlers.AddWorkspace(c)
	})
	route.GET("/workspaces", middleware.AuthRequired(), func(c *gin.Context) {
		handlers.GetAllWorkspaces(c)
	})
	route.PUT("/workspaces/:id", middleware.WorkspaceOwnerRequired(), func(c *gin.Context) {
		handlers.UpdateWorkspace(c)
	})
	route.DELETE("/workspaces/:id", middleware.WorkspaceOwnerRequired(), func(c *gin.Context) {
		handlers.DeleteWorkspace(c)
	})

	// user
	route.POST("/users", func(c *gin.Context) {
		handlers.AddUser(c)
	})
	route.POST("/users/login", func(c *gin.Context) {
		handlers.Login(c)
	})
	route.GET("/users", middleware.AuthRequired(), func(c *gin.Context) {
		handlers.GetUser(c)
	})

}
