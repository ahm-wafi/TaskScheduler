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
		IDs := GetCurrentAccessToken(c)
		if len(IDs) == 0 {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Authentication required"})
			c.Abort()
			return
		}
		// Store user ID in context for handlers to use
		c.Set("userID", IDs["user_id"])
		c.Set("workspaceID", IDs["workspace_id"])
		c.Next()
	}
}

// WorkspaceOwnerRequired creates a middleware that requires workspace ownership
func WorkspaceOwnerRequired() gin.HandlerFunc {
	return func(c *gin.Context) {
		IDs := GetCurrentAccessToken(c)
		if len(IDs) == 0 {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Authentication required"})
			c.Abort()
			return
		}

		userID := IDs["user_id"]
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

// IsWorkspaceMember reports whether the user belongs to the workspace (owners always do).
func IsWorkspaceMember(userID, workspaceID string) bool {
	var count int64
	err := database.DB.Table("workspace_members").
		Where("workspace_id = ? AND user_id = ?", workspaceID, userID).
		Count(&count).Error
	if err == nil && count > 0 {
		return true
	}
	err = database.DB.Model(&models.Workspace{}).
		Where("id = ? AND owner_id = ?", workspaceID, userID).
		Count(&count).Error
	return err == nil && count > 0
}

// WorkspaceMemberRequired requires the user to be a member of the active workspace.
// The active workspace comes from the X-Workspace-ID header, falling back to the
// workspace stored in the token at login. Used for workspace-scoped data (events).
func WorkspaceMemberRequired() gin.HandlerFunc {
	return workspaceMember(func(c *gin.Context, ids map[string]string) string {
		if id := c.GetHeader("X-Workspace-ID"); id != "" {
			return id
		}
		return ids["workspace_id"]
	})
}

// WorkspaceParamMemberRequired requires the user to be a member of the workspace in the :id URL param.
func WorkspaceParamMemberRequired() gin.HandlerFunc {
	return workspaceMember(func(c *gin.Context, _ map[string]string) string {
		return c.Param("id")
	})
}

func workspaceMember(resolve func(*gin.Context, map[string]string) string) gin.HandlerFunc {
	return func(c *gin.Context) {
		IDs := GetCurrentAccessToken(c)
		userID := IDs["user_id"]
		if userID == "" {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Authentication required"})
			c.Abort()
			return
		}

		workspaceID := resolve(c, IDs)
		if workspaceID == "" {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Workspace ID required"})
			c.Abort()
			return
		}

		if !IsWorkspaceMember(userID, workspaceID) {
			c.JSON(http.StatusForbidden, gin.H{"error": "You are not a member of this workspace"})
			c.Abort()
			return
		}

		c.Set("userID", userID)
		c.Set("workspaceID", workspaceID)
		c.Next()
	}
}
