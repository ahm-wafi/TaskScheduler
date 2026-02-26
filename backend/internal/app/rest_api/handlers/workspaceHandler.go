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

// AddWorkspace creates a new workspace
func AddWorkspace(c *gin.Context) {
	var workspace models.Workspace
	if err := c.ShouldBindJSON(&workspace); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Generate new ID if not provided
	if workspace.ID == "" {
		workspace.ID = uuid.New().String()
	}

	// Create workspace using GORM
	if err := database.DB.Create(&workspace).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create workspace"})
		return
	}

	// Add owner to workspace members
	var owner models.User
	if err := database.DB.First(&owner, "id = ?", workspace.OwnerID).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Owner not found"})
		return
	}

	// assign user to workspace as owner
	workspace.Owner = owner

	// Create many-to-many relationship
	if err := database.DB.Model(&workspace).Association("Members").Append(&owner); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to add owner to workspace members"})
		return
	}

	c.JSON(http.StatusCreated, workspace)
}

// UpdateWorkspace updates an existing workspace
func UpdateWorkspace(c *gin.Context) {
	workspaceID := c.Param("id")
	userID := c.GetString("userID") // Get from middleware context

	fmt.Println("UpdateWorkspace - userID:", userID)
	var workspace models.Workspace
	if err := c.ShouldBindJSON(&workspace); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Check if user owns the workspace
	var existingWorkspace models.Workspace
	if err := database.DB.First(&existingWorkspace, "id = ?", workspaceID).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Workspace not found"})
		return
	}

	if existingWorkspace.OwnerID != userID {
		c.JSON(http.StatusForbidden, gin.H{"error": "Access denied"})
		return
	}

	// Update workspace using GORM
	result := database.DB.Model(&models.Workspace{}).Where("id = ?", workspaceID).Updates(&workspace)

	if result.Error != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to update workspace"})
		return
	}

	if result.RowsAffected == 0 {
		c.JSON(http.StatusNotFound, gin.H{"error": "Workspace not found"})
		return
	}

	// Get updated workspace with relationships
	var updatedWorkspace models.Workspace
	if err := database.DB.Preload("Owner").Preload("Members").First(&updatedWorkspace, "id = ?", workspaceID).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch updated workspace"})
		return
	}

	c.JSON(http.StatusOK, updatedWorkspace)
}

// DeleteWorkspace deletes a workspace
func DeleteWorkspace(c *gin.Context) {
	workspaceID := c.GetString("workspaceID") // Get from middleware context
	userID := c.GetString("userID")           // Get from middleware context

	// Check if user owns the workspace
	var workspace models.Workspace
	if err := database.DB.First(&workspace, "id = ?", workspaceID).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Workspace not found"})
		return
	}

	if workspace.OwnerID != userID {
		c.JSON(http.StatusForbidden, gin.H{"error": "Access denied"})
		return
	}

	// Delete workspace using GORM with cascade (handled by model constraints)
	result := database.DB.Delete(&models.Workspace{}, "id = ?", workspaceID)

	if result.Error != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to delete workspace"})
		return
	}

	if result.RowsAffected == 0 {
		c.JSON(http.StatusNotFound, gin.H{"error": "Workspace not found"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Workspace deleted successfully"})
}

// GetAllWorkspaces retrieves all workspaces for a user
func GetAllWorkspaces(c *gin.Context) {
	userID := c.GetString("userID")

	// Pagination parameters
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "10"))
	offset := (page - 1) * limit

	var workspaces []models.Workspace
	var total int64

	// Get total count - only workspaces owned by user
	if err := database.DB.Model(&models.Workspace{}).Where("owner_id = ?", userID).Count(&total).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to count workspaces"})
		return
	}

	// Get workspaces with pagination - only workspaces owned by user
	if err := database.DB.Where("owner_id = ?", userID).
		// Preload("Owner").
		// Preload("Members").
		Order("created_at DESC").
		Limit(limit).
		Offset(offset).
		Find(&workspaces).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch workspaces"})
		return
	}

	response := map[string]interface{}{
		"workspaces": workspaces,
		"pagination": map[string]interface{}{
			"page":  page,
			"limit": limit,
			"total": total,
		},
	}

	c.JSON(http.StatusOK, response)
}
