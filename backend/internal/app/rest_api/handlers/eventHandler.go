package handlers

import (
	"backend/internal/app/rest_api/database"
	"backend/internal/app/rest_api/models"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

// AddEvent creates a new event in a workspace the user owns or belongs to
func AddEvent(c *gin.Context) {
	var req struct {
		WorkspaceID     string     `json:"workspace_id" binding:"required,uuid"`
		Title           string     `json:"title" binding:"required,max=255"`
		Description     *string    `json:"description"`
		StartTime       *time.Time `json:"start_time"`
		EndTime         *time.Time `json:"end_time"`
		DurationSeconds *int       `json:"duration_seconds" binding:"omitempty,min=0"`
		EventType       string     `json:"event_type" binding:"required,oneof=task meeting"`
		Status          string     `json:"status" binding:"omitempty,oneof=ongoing completed"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	if req.StartTime != nil && req.EndTime != nil && req.EndTime.Before(*req.StartTime) {
		c.JSON(http.StatusBadRequest, gin.H{"error": "end_time can't be before start_time"})
		return
	}
	if !requireWorkspace(c, req.WorkspaceID) {
		return
	}

	event := models.Event{
		ID:              uuid.New().String(),
		WorkspaceID:     req.WorkspaceID,
		Title:           req.Title,
		Description:     req.Description,
		StartTime:       req.StartTime,
		EndTime:         req.EndTime,
		DurationSeconds: req.DurationSeconds,
		EventType:       models.EventType(req.EventType),
		Status:          models.EventStatus(req.Status),
	}
	if event.Status == "" {
		event.Status = models.EventStatusOngoing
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

// UpdateEvent changes only the fields sent in the request. An event can't move to another workspace.
func UpdateEvent(c *gin.Context) {
	event, ok := findEvent(c)
	if !ok {
		return
	}

	var req struct {
		Title           *string    `json:"title" binding:"omitempty,min=1,max=255"`
		Description     *string    `json:"description"`
		StartTime       *time.Time `json:"start_time"`
		EndTime         *time.Time `json:"end_time"`
		DurationSeconds *int       `json:"duration_seconds" binding:"omitempty,min=0"`
		EventType       *string    `json:"event_type" binding:"omitempty,oneof=task meeting"`
		Status          *string    `json:"status" binding:"omitempty,oneof=ongoing completed"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	start, end := event.StartTime, event.EndTime
	if req.StartTime != nil {
		start = req.StartTime
	}
	if req.EndTime != nil {
		end = req.EndTime
	}
	if start != nil && end != nil && end.Before(*start) {
		c.JSON(http.StatusBadRequest, gin.H{"error": "end_time can't be before start_time"})
		return
	}

	updates := map[string]any{}
	if req.Title != nil {
		updates["title"] = *req.Title
	}
	if req.Description != nil {
		updates["description"] = *req.Description
	}
	if req.StartTime != nil {
		updates["start_time"] = *req.StartTime
	}
	if req.EndTime != nil {
		updates["end_time"] = *req.EndTime
	}
	if req.DurationSeconds != nil {
		updates["duration_seconds"] = *req.DurationSeconds
	}
	if req.EventType != nil {
		updates["event_type"] = *req.EventType
	}
	if req.Status != nil {
		updates["status"] = *req.Status
	}

	// Update event using GORM
	if len(updates) > 0 {
		if err := database.DB.Model(&event).Updates(updates).Error; err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to update event"})
			return
		}
	}

	// Get updated event
	var updatedEvent models.Event
	if err := database.DB.First(&updatedEvent, "id = ?", event.ID).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch updated event"})
		return
	}

	c.JSON(http.StatusOK, updatedEvent)
}

// DeleteEvent deletes an event in a workspace the user owns or belongs to
func DeleteEvent(c *gin.Context) {
	event, ok := findEvent(c)
	if !ok {
		return
	}

	// Delete event using GORM
	if err := database.DB.Delete(&event).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to delete event"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Event deleted successfully"})
}

// GetAllEvents retrieves all events for a workspace the user owns or belongs to
func GetAllEvents(c *gin.Context) {
	workspaceID := c.Query("workspace_id")
	eventType := c.Query("event_type")

	if workspaceID == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "workspace_id is required"})
		return
	}
	if eventType != "" && eventType != string(models.EventTypeTask) && eventType != string(models.EventTypeMeeting) {
		c.JSON(http.StatusBadRequest, gin.H{"error": "event_type must be task or meeting"})
		return
	}
	if !requireWorkspace(c, workspaceID) {
		return
	}

	// Pagination parameters
	page, limit, offset := pageParams(c)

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
