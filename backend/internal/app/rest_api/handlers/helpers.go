package handlers

import (
	"backend/internal/app/rest_api/database"
	"backend/internal/app/rest_api/models"
	"errors"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgconn"
	"gorm.io/gorm"
)

// pageParams reads ?page= and ?limit=. Missing or invalid values fall back to
// page 1 and 10 per page, and limit is capped at 100.
func pageParams(c *gin.Context) (page, limit, offset int) {
	page, err := strconv.Atoi(c.DefaultQuery("page", "1"))
	if err != nil || page < 1 {
		page = 1
	}
	limit, err = strconv.Atoi(c.DefaultQuery("limit", "10"))
	if err != nil || limit < 1 {
		limit = 10
	}
	if limit > 100 {
		limit = 100
	}
	return page, limit, (page - 1) * limit
}

// canUseWorkspace reports whether the user owns the workspace or is a member of it.
func canUseWorkspace(userID, workspaceID string) (bool, error) {
	if _, err := uuid.Parse(workspaceID); err != nil {
		return false, nil
	}

	var count int64
	err := database.DB.Model(&models.Workspace{}).
		Where("id = ? AND (owner_id = ? OR EXISTS (SELECT 1 FROM workspace_members m WHERE m.workspace_id = workspaces.id AND m.user_id = ?))",
			workspaceID, userID, userID).
		Count(&count).Error
	return count > 0, err
}

// requireWorkspace answers 404 unless the logged-in user can use the workspace.
// It returns false when it has already sent a response.
func requireWorkspace(c *gin.Context, workspaceID string) bool {
	ok, err := canUseWorkspace(c.GetString("userID"), workspaceID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to check workspace access"})
		return false
	}
	if !ok {
		// Same answer whether the workspace doesn't exist or belongs to someone else
		c.JSON(http.StatusNotFound, gin.H{"error": "Workspace not found"})
		return false
	}
	return true
}

// findEvent loads the event in the URL if the logged-in user can use its workspace.
// Otherwise it answers 404 and returns false.
func findEvent(c *gin.Context) (models.Event, bool) {
	var event models.Event
	eventID := c.Param("id")
	if _, err := uuid.Parse(eventID); err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Event not found"})
		return event, false
	}

	if err := database.DB.First(&event, "id = ?", eventID).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			c.JSON(http.StatusNotFound, gin.H{"error": "Event not found"})
		} else {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch event"})
		}
		return event, false
	}

	ok, err := canUseWorkspace(c.GetString("userID"), event.WorkspaceID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to check workspace access"})
		return event, false
	}
	if !ok {
		c.JSON(http.StatusNotFound, gin.H{"error": "Event not found"})
		return event, false
	}
	return event, true
}

// isUniqueViolation reports whether err is PostgreSQL's duplicate key error.
func isUniqueViolation(err error) bool {
	var pgErr *pgconn.PgError
	return errors.As(err, &pgErr) && pgErr.Code == "23505"
}
