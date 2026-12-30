package handlers

import (
	"backend/internal/app/rest_api/database"
	"backend/internal/app/rest_api/models"
	"errors"
	"net/http"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

var hexColor = regexp.MustCompile(`^#[0-9A-Fa-f]{6}$`)

// eventProblem trims the title and returns what is wrong with the event, or "" if nothing is.
// The app's forms already prevent these, but anyone can call the API directly,
// and the database would answer some of them with a 500 or not catch them at all.
func eventProblem(e *models.Event) string {
	e.Title = strings.TrimSpace(e.Title)
	switch {
	case e.Title == "":
		return "Title is required"
	case e.EventType != models.EventTypeTask && e.EventType != models.EventTypeMeeting:
		return "Event type must be task or meeting"
	case e.Status != models.EventStatusOngoing && e.Status != models.EventStatusCompleted:
		return "Status must be ongoing or completed"
	case e.StartTime != nil && e.EndTime != nil && e.EndTime.Before(*e.StartTime):
		return "End time can't be before start time"
	case e.DurationSeconds != nil && *e.DurationSeconds < 0:
		return "Duration can't be negative"
	case e.Color != nil && !hexColor.MatchString(*e.Color):
		return "Color must be a hex color like #228B22"
	}
	return ""
}

// AddEvent creates a new event
func AddEvent(c *gin.Context) {
	workspaceID := c.GetString("workspaceID")
	var event models.Event
	if err := c.ShouldBindJSON(&event); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	if event.Status == "" {
		event.Status = models.EventStatusOngoing
	}
	if problem := eventProblem(&event); problem != "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": problem})
		return
	}

	// Generate new ID if not provided
	if event.ID == "" {
		event.ID = uuid.New().String()
	}
	event.WorkspaceID = workspaceID
	event.Workspace = models.Workspace{}

	// Create event using GORM
	if err := database.DB.Create(&event).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create event"})
		return
	}

	// Preload workspace data for response
	if err := database.DB.Preload("Workspace").First(&event, "id = ?", event.ID).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch created event with workspace"})
		return
	}

	c.JSON(http.StatusCreated, event)
}

// UpdateEvent updates an existing event
func UpdateEvent(c *gin.Context) {
	workspaceID := c.GetString("workspaceID")
	eventID := c.Param("id")

	// Start from the saved event, so the checks below see the event as it will be saved
	var event models.Event
	if err := database.DB.First(&event, "id = ? AND workspace_id = ?", eventID, workspaceID).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			c.JSON(http.StatusNotFound, gin.H{"error": "Event not found"})
		} else {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to update event"})
		}
		return
	}

	// Fields in the body replace the saved ones; fields left out keep their saved values
	if err := c.ShouldBindJSON(&event); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	if problem := eventProblem(&event); problem != "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": problem})
		return
	}

	// Save every field as checked, but never let the body change the target event,
	// its workspace, its creation time, or associations
	result := database.DB.Model(&models.Event{}).
		Where("id = ? AND workspace_id = ?", eventID, workspaceID).
		Select("*").Omit("ID", "WorkspaceID", "CreatedAt", "Workspace").
		Updates(&event)

	if result.Error != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to update event"})
		return
	}

	if result.RowsAffected == 0 {
		c.JSON(http.StatusNotFound, gin.H{"error": "Event not found"})
		return
	}

	// Get updated event
	var updatedEvent models.Event
	if err := database.DB.First(&updatedEvent, "id = ? AND workspace_id = ?", eventID, workspaceID).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch updated event"})
		return
	}

	c.JSON(http.StatusOK, updatedEvent)
}

// DeleteEvent deletes an event
func DeleteEvent(c *gin.Context) {
	workspaceID := c.GetString("workspaceID")
	eventID := c.Param("id")

	if workspaceID == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "workspace_id is required"})
		return
	}
	// Delete event using GORM
	result := database.DB.Delete(&models.Event{}, "id = ? AND workspace_id = ?", eventID, workspaceID)

	if result.Error != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to delete event"})
		return
	}

	if result.RowsAffected == 0 {
		c.JSON(http.StatusNotFound, gin.H{"error": "Event not found"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"id": eventID, "message": "Event deleted successfully"})
}

// GetAllEvents retrieves all events for a workspace
func GetAllEvents(c *gin.Context) {
	workspaceID := c.GetString("workspaceID")
	eventType := c.Query("event_type")

	if workspaceID == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "workspace_id is required"})
		return
	}

	var events []models.Event
	var total int64

	strCond := "workspace_id = ?"
	params := []any{workspaceID}
	if eventType != "" {
		strCond += " AND event_type = ?"
		params = append(params, eventType)
	}

	if eventType == "meeting" {
		// Add date range filter for one Month later and ago
		strCond += " AND start_time < ?"
		oneMonthsLater := time.Now().AddDate(0, 1, 0).Format("2006-01-02")
		params = append(params, oneMonthsLater)

		strCond += " AND start_time >= ?"
		oneMonthsAgo := time.Now().AddDate(0, -1, 0).Format("2006-01-02")
		params = append(params, oneMonthsAgo)
	}

	// Get total count
	if err := database.DB.Model(&models.Event{}).Where(strCond, params...).Count(&total).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to count events"})
		return
	}

	// pagination parameters
	var page int
	var limit int
	var offset int

	var response map[string]interface{}

	if eventType == "task" {
		page, _ = strconv.Atoi(c.DefaultQuery("page", "1"))
		limit, _ = strconv.Atoi(c.DefaultQuery("limit", "10"))
		offset = (page - 1) * limit
		// Get events with pagination
		if err := database.DB.Where(strCond, params...).
			Order("created_at DESC").
			Limit(limit).
			Offset(offset).
			Find(&events).Error; err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch events"})
			return
		}
		response = map[string]interface{}{
			"events": events,
			"pagination": map[string]interface{}{
				"page":  page,
				"limit": limit,
				"total": total,
			},
		}
	} else {
		if err := database.DB.Where(strCond, params...).
			Order("created_at DESC").
			Find(&events).Error; err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch events"})
			return
		}
		response = map[string]interface{}{
			"events": events,
		}
	}

	c.JSON(http.StatusOK, response)
}
