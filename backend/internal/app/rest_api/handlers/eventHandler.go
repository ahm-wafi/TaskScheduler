package handlers

import (
	"backend/internal/app/rest_api/database"
	"backend/internal/app/rest_api/models"
	"fmt"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

// AddEvent creates a new event
func AddEvent(c *gin.Context) {
	var event models.Event
	if err := c.ShouldBindJSON(&event); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Generate new ID if not provided
	if event.ID == "" {
		event.ID = uuid.New().String()
	}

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
	eventID := c.Param("id")

	var event models.Event
	if err := c.ShouldBindJSON(&event); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Update event using GORM
	result := database.DB.Model(&models.Event{}).Where("id = ?", eventID).Updates(&event)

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
	if err := database.DB.First(&updatedEvent, "id = ?", eventID).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch updated event"})
		return
	}

	c.JSON(http.StatusOK, updatedEvent)
}

// DeleteEvent deletes an event
func DeleteEvent(c *gin.Context) {
	eventID := c.Param("id")

	// Delete event using GORM
	result := database.DB.Delete(&models.Event{}, "id = ?", eventID)

	if result.Error != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to delete event"})
		return
	}

	if result.RowsAffected == 0 {
		c.JSON(http.StatusNotFound, gin.H{"error": "Event not found"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Event deleted successfully"})
}

// GetAllEvents retrieves all events for a workspace
func GetAllEvents(c *gin.Context) {
	workspaceID := c.Query("workspace_id")
	eventType := c.Query("event_type")

	fmt.Println("workspaceID:", workspaceID)
	if workspaceID == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "workspace_id is required"})
		return
	}

	// Pagination parameters
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "10"))
	offset := (page - 1) * limit

	var events []models.Event
	var total int64

	strCond := "workspace_id = ?"
	params := []any{workspaceID}
	if eventType != "" {
		strCond += " AND event_type = ?"
		params = append(params, eventType)
	}
	// Get total count
	if err := database.DB.Model(&models.Event{}).Where(strCond, params...).Count(&total).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to count events"})
		return
	}

	// Get events with pagination
	if err := database.DB.Where(strCond, params...).
		Order("created_at DESC").
		Limit(limit).
		Offset(offset).
		Find(&events).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch events"})
		return
	}

	response := map[string]interface{}{
		"events": events,
		"pagination": map[string]interface{}{
			"page":  page,
			"limit": limit,
			"total": total,
		},
	}

	c.JSON(http.StatusOK, response)
}
