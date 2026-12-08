package handlers

import (
	"backend/internal/app/rest_api/database"
	"backend/internal/app/rest_api/models"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

// AddWorkspace creates a new workspace owned by the logged-in user
func AddWorkspace(c *gin.Context) {
	var req struct {
		Name string `json:"name" binding:"required,max=255"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// The owner is whoever is logged in, never an owner_id from the request body
	var owner models.User
	if err := database.DB.First(&owner, "id = ?", c.GetString("userID")).Error; err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "User not found"})
		return
	}

	workspace := models.Workspace{
		ID:      uuid.New().String(),
		Name:    req.Name,
		OwnerID: owner.ID,
	}

	// Create the workspace and add the owner as a member together, so one can't happen without the other
	err := database.DB.Transaction(func(tx *gorm.DB) error {
		if err := tx.Create(&workspace).Error; err != nil {
			return err
		}
		return tx.Model(&workspace).Association("Members").Append(&owner)
	})
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create workspace"})
		return
	}

	// assign user to workspace as owner
	workspace.Owner = owner

	c.JSON(http.StatusCreated, workspace)
}

// UpdateWorkspace updates an existing workspace
func UpdateWorkspace(c *gin.Context) {
	workspaceID := c.Param("id")
	userID := c.GetString("userID") // Get from middleware context

	// Only the name can change, so owner_id or id in the body can't hand the workspace to someone else
	var req struct {
		Name string `json:"name" binding:"required,max=255"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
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
	result := database.DB.Model(&models.Workspace{}).Where("id = ?", workspaceID).Update("name", req.Name)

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
	page, limit, offset := pageParams(c)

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
