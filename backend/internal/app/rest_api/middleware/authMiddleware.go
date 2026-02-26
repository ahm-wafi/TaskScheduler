package middleware

import (
	"backend/internal/app/rest_api/database"
	"backend/internal/app/rest_api/models"
	"net/http"

	"github.com/gin-gonic/gin"
)

// AuthRequired creates a middleware that requires authentication
func AuthRequired() gin.HandlerFunc {
	return func(c *gin.Context) {
		userID := GetCurrentUserID(c)
		if userID == "" {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Authentication required"})
			c.Abort()
			return
		}

		// Store user ID in context for handlers to use
		c.Set("userID", userID)
		c.Next()
	}
}

// WorkspaceOwnerRequired creates a middleware that requires workspace ownership
func WorkspaceOwnerRequired() gin.HandlerFunc {
	return func(c *gin.Context) {
		userID := GetCurrentUserID(c)
		workspaceID := c.Param("id")

		if userID == "" {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Authentication required"})
			c.Abort()
			return
		}

		if workspaceID == "" {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Workspace ID required"})
			c.Abort()
			return
		}

		// Check if user owns the workspace
		var workspace models.Workspace
		if err := database.DB.First(&workspace, "id = ? AND owner_id = ?", workspaceID, userID).Error; err != nil {
			c.JSON(http.StatusNotFound, gin.H{"error": "Workspace not found or access denied"})
			c.Abort()
			return
		}

		// Store user ID and workspace in context
		c.Set("userID", userID)
		c.Set("workspaceID", workspaceID)
		c.Next()
	}
}
