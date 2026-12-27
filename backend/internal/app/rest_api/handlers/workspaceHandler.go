package handlers

import (
	"backend/internal/app/rest_api/database"
	"backend/internal/app/rest_api/models"
	"errors"
	"fmt"
	"html"
	"log"
	"net/http"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

const invitationTTL = 7 * 24 * time.Hour

type workspaceRequest struct {
	Name string `json:"name" binding:"required,max=255"`
}

// bindWorkspaceName reads the trimmed workspace name, replying 400 if it is missing or blank.
func bindWorkspaceName(c *gin.Context) (string, bool) {
	var req workspaceRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return "", false
	}
	name := strings.TrimSpace(req.Name)
	if name == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Workspace name is required"})
		return "", false
	}
	return name, true
}

// workspaceSummary is a workspace as seen by one user.
type workspaceSummary struct {
	models.Workspace
	IsOwner bool `json:"is_owner"`
}

// AddWorkspace creates a new workspace owned by the current user
func AddWorkspace(c *gin.Context) {
	userID := c.GetString("userID")

	name, ok := bindWorkspaceName(c)
	if !ok {
		return
	}

	var owner models.User
	if err := database.DB.First(&owner, "id = ?", userID).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Owner not found"})
		return
	}

	workspace := models.Workspace{
		ID:      uuid.New().String(),
		Name:    name,
		OwnerID: owner.ID,
	}

	err := database.DB.Transaction(func(tx *gorm.DB) error {
		if err := tx.Omit("Owner", "Members", "Events").Create(&workspace).Error; err != nil {
			return err
		}
		return tx.Exec("INSERT INTO workspace_members (workspace_id, user_id) VALUES (?, ?)", workspace.ID, owner.ID).Error
	})
	if err != nil {
		log.Printf("Failed to create workspace: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create workspace"})
		return
	}

	workspace.Owner = owner
	c.JSON(http.StatusCreated, workspaceSummary{Workspace: workspace, IsOwner: true})
}

// UpdateWorkspace renames a workspace (owner only)
func UpdateWorkspace(c *gin.Context) {
	workspaceID := c.GetString("workspaceID")

	name, ok := bindWorkspaceName(c)
	if !ok {
		return
	}

	// Only the name can change; ownership is never taken from the request body
	result := database.DB.Model(&models.Workspace{}).
		Where("id = ?", workspaceID).
		Update("name", name)
	if result.Error != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to update workspace"})
		return
	}
	if result.RowsAffected == 0 {
		c.JSON(http.StatusNotFound, gin.H{"error": "Workspace not found"})
		return
	}

	var updated models.Workspace
	if err := database.DB.Preload("Owner").Preload("Members").First(&updated, "id = ?", workspaceID).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch updated workspace"})
		return
	}

	c.JSON(http.StatusOK, workspaceSummary{Workspace: updated, IsOwner: true})
}

// DeleteWorkspace deletes a workspace and everything in it (owner only)
func DeleteWorkspace(c *gin.Context) {
	workspaceID := c.GetString("workspaceID")

	err := database.DB.Transaction(func(tx *gorm.DB) error {
		if err := tx.Where("workspace_id = ?", workspaceID).Delete(&models.Event{}).Error; err != nil {
			return err
		}
		if err := tx.Where("workspace_id = ?", workspaceID).Delete(&models.WorkspaceInvitation{}).Error; err != nil {
			return err
		}
		if err := tx.Exec("DELETE FROM workspace_members WHERE workspace_id = ?", workspaceID).Error; err != nil {
			return err
		}
		result := tx.Delete(&models.Workspace{}, "id = ?", workspaceID)
		if result.Error != nil {
			return result.Error
		}
		if result.RowsAffected == 0 {
			return gorm.ErrRecordNotFound
		}
		return nil
	})
	if errors.Is(err, gorm.ErrRecordNotFound) {
		c.JSON(http.StatusNotFound, gin.H{"error": "Workspace not found"})
		return
	}
	if err != nil {
		log.Printf("Failed to delete workspace %s: %v", workspaceID, err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to delete workspace"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Workspace deleted successfully"})
}

// GetAllWorkspaces lists every workspace the user belongs to (owned or joined)
func GetAllWorkspaces(c *gin.Context) {
	userID := c.GetString("userID")

	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "10"))
	if page < 1 {
		page = 1
	}
	if limit < 1 || limit > 100 {
		limit = 10
	}
	offset := (page - 1) * limit

	memberOf := func() *gorm.DB {
		return database.DB.Model(&models.Workspace{}).
			Where("workspaces.owner_id = ? OR workspaces.id IN (SELECT workspace_id FROM workspace_members WHERE user_id = ?)", userID, userID)
	}

	var total int64
	if err := memberOf().Count(&total).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to count workspaces"})
		return
	}

	var workspaces []models.Workspace
	if err := memberOf().
		Preload("Owner").
		Order("workspaces.created_at ASC").
		Limit(limit).
		Offset(offset).
		Find(&workspaces).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch workspaces"})
		return
	}

	summaries := make([]workspaceSummary, 0, len(workspaces))
	for _, w := range workspaces {
		summaries = append(summaries, workspaceSummary{Workspace: w, IsOwner: w.OwnerID == userID})
	}

	c.JSON(http.StatusOK, gin.H{
		"workspaces": summaries,
		"pagination": gin.H{
			"page":  page,
			"limit": limit,
			"total": total,
		},
	})
}

// GetWorkspaceMembers lists the members of a workspace (members only)
func GetWorkspaceMembers(c *gin.Context) {
	workspaceID := c.GetString("workspaceID")

	var workspace models.Workspace
	if err := database.DB.Preload("Members").First(&workspace, "id = ?", workspaceID).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Workspace not found"})
		return
	}

	type member struct {
		ID        string `json:"id"`
		FirstName string `json:"first_name"`
		LastName  string `json:"last_name"`
		Email     string `json:"email"`
		Role      string `json:"role"`
	}
	members := make([]member, 0, len(workspace.Members))
	for _, u := range workspace.Members {
		role := "member"
		if u.ID == workspace.OwnerID {
			role = "owner"
		}
		members = append(members, member{u.ID, u.FirstName, u.LastName, u.Email, role})
	}

	c.JSON(http.StatusOK, gin.H{"members": members})
}

// RemoveWorkspaceMember removes a member from a workspace (owner only)
func RemoveWorkspaceMember(c *gin.Context) {
	workspaceID := c.GetString("workspaceID")
	ownerID := c.GetString("userID")
	memberID := c.Param("userId")

	if memberID == ownerID {
		c.JSON(http.StatusBadRequest, gin.H{"error": "The owner cannot be removed from the workspace"})
		return
	}

	err := database.DB.Transaction(func(tx *gorm.DB) error {
		// Drop any open invitation first, so it can't be used to get back in
		if err := tx.Exec(`DELETE FROM workspace_invitations WHERE workspace_id = ? AND status = ?
			AND email = (SELECT LOWER(email) FROM users WHERE id = ?)`,
			workspaceID, models.InvitationStatusPending, memberID).Error; err != nil {
			return err
		}
		result := tx.Exec("DELETE FROM workspace_members WHERE workspace_id = ? AND user_id = ?", workspaceID, memberID)
		if result.Error == nil && result.RowsAffected == 0 {
			return gorm.ErrRecordNotFound
		}
		return result.Error
	})
	if errors.Is(err, gorm.ErrRecordNotFound) {
		c.JSON(http.StatusNotFound, gin.H{"error": "Member not found"})
		return
	}
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to remove member"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Member removed"})
}

// LeaveWorkspace removes the current user from a workspace they don't own
func LeaveWorkspace(c *gin.Context) {
	workspaceID := c.GetString("workspaceID")
	userID := c.GetString("userID")

	var workspace models.Workspace
	if err := database.DB.First(&workspace, "id = ?", workspaceID).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Workspace not found"})
		return
	}
	if workspace.OwnerID == userID {
		c.JSON(http.StatusBadRequest, gin.H{"error": "The owner cannot leave; delete the workspace instead"})
		return
	}

	if err := database.DB.Exec("DELETE FROM workspace_members WHERE workspace_id = ? AND user_id = ?", workspaceID, userID).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to leave workspace"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "You left the workspace"})
}

// InviteToWorkspace invites a user by email to a workspace (owner only)
func InviteToWorkspace(c *gin.Context) {
	workspaceID := c.GetString("workspaceID")
	ownerID := c.GetString("userID")

	var req struct {
		Email string `json:"email" binding:"required,email"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	email := strings.ToLower(strings.TrimSpace(req.Email))

	var workspace models.Workspace
	if err := database.DB.Preload("Owner").First(&workspace, "id = ?", workspaceID).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Workspace not found"})
		return
	}

	// Already a member?
	var existing models.User
	if err := database.DB.Where("LOWER(email) = ?", email).First(&existing).Error; err == nil {
		if existing.ID == ownerID {
			c.JSON(http.StatusBadRequest, gin.H{"error": "You are already the owner of this workspace"})
			return
		}
		var count int64
		database.DB.Table("workspace_members").Where("workspace_id = ? AND user_id = ?", workspaceID, existing.ID).Count(&count)
		if count > 0 {
			c.JSON(http.StatusConflict, gin.H{"error": "This user is already a member of the workspace"})
			return
		}
	}

	// Create the invite, or refresh the open one. uq_workspace_invitations_pending makes
	// this safe when the same invite is sent several times at once.
	invitation := models.WorkspaceInvitation{
		ID:          uuid.New().String(),
		WorkspaceID: workspaceID,
		Email:       email,
		InvitedByID: ownerID,
		Status:      models.InvitationStatusPending,
		ExpiresAt:   time.Now().Add(invitationTTL),
	}
	if err := database.DB.Omit("Workspace", "InvitedBy").Clauses(
		clause.OnConflict{
			Columns:     []clause.Column{{Name: "workspace_id"}, {Name: "email"}},
			TargetWhere: clause.Where{Exprs: []clause.Expression{clause.Expr{SQL: "status = 'pending'"}}},
			DoUpdates:   clause.AssignmentColumns([]string{"invited_by_id", "expires_at", "updated_at"}),
		},
		clause.Returning{},
	).Create(&invitation).Error; err != nil {
		log.Printf("Failed to create invitation: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create invitation"})
		return
	}

	// Email is a courtesy; the invite also shows up in-app when the user logs in
	emailErr := sendInvitationEmail(email, workspace)
	if emailErr != nil {
		log.Printf("Failed to send invitation email to %s: %v", email, emailErr)
	}

	c.JSON(http.StatusCreated, struct {
		models.WorkspaceInvitation
		EmailSent bool `json:"email_sent"`
	}{invitation, emailErr == nil})
}

// GetWorkspaceInvitations lists pending invitations of a workspace (owner only)
func GetWorkspaceInvitations(c *gin.Context) {
	workspaceID := c.GetString("workspaceID")

	var invitations []models.WorkspaceInvitation
	if err := database.DB.
		Where("workspace_id = ? AND status = ? AND expires_at > ?", workspaceID, models.InvitationStatusPending, time.Now()).
		Order("created_at DESC").
		Find(&invitations).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch invitations"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"invitations": invitations})
}

// CancelWorkspaceInvitation deletes a pending invitation (owner only)
func CancelWorkspaceInvitation(c *gin.Context) {
	workspaceID := c.GetString("workspaceID")
	invitationID := c.Param("invitationId")

	result := database.DB.Where("id = ? AND workspace_id = ? AND status = ?", invitationID, workspaceID, models.InvitationStatusPending).
		Delete(&models.WorkspaceInvitation{})
	if result.Error != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to cancel invitation"})
		return
	}
	if result.RowsAffected == 0 {
		c.JSON(http.StatusNotFound, gin.H{"error": "Invitation not found"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Invitation cancelled"})
}

// GetMyInvitations lists pending invitations addressed to the current user's email
func GetMyInvitations(c *gin.Context) {
	user, ok := currentUser(c)
	if !ok {
		return
	}

	var invitations []models.WorkspaceInvitation
	if err := database.DB.
		Preload("Workspace").
		Preload("InvitedBy").
		Where("email = ? AND status = ? AND expires_at > ?", strings.ToLower(user.Email), models.InvitationStatusPending, time.Now()).
		Order("created_at DESC").
		Find(&invitations).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch invitations"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"invitations": invitations})
}

// AcceptInvitation joins the workspace of an invitation sent to the current user
func AcceptInvitation(c *gin.Context) {
	respondToInvitation(c, true)
}

// DeclineInvitation declines an invitation sent to the current user
func DeclineInvitation(c *gin.Context) {
	respondToInvitation(c, false)
}

func respondToInvitation(c *gin.Context, accept bool) {
	user, ok := currentUser(c)
	if !ok {
		return
	}

	var invitation models.WorkspaceInvitation
	if err := database.DB.Where("id = ? AND email = ? AND status = ?", c.Param("id"), strings.ToLower(user.Email), models.InvitationStatusPending).
		First(&invitation).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Invitation not found"})
		return
	}
	if time.Now().After(invitation.ExpiresAt) {
		c.JSON(http.StatusGone, gin.H{"error": "This invitation has expired"})
		return
	}

	status := models.InvitationStatusDeclined
	if accept {
		status = models.InvitationStatusAccepted
	}

	err := database.DB.Transaction(func(tx *gorm.DB) error {
		// Claim the invitation first: it may have been cancelled or answered meanwhile
		result := tx.Model(&models.WorkspaceInvitation{}).
			Where("id = ? AND status = ?", invitation.ID, models.InvitationStatusPending).
			Update("status", status)
		if result.Error != nil {
			return result.Error
		}
		if result.RowsAffected == 0 {
			return gorm.ErrRecordNotFound
		}
		if accept {
			if err := tx.Exec("INSERT INTO workspace_members (workspace_id, user_id) VALUES (?, ?) ON CONFLICT DO NOTHING",
				invitation.WorkspaceID, user.ID).Error; err != nil {
				return err
			}
		}
		return nil
	})
	if errors.Is(err, gorm.ErrRecordNotFound) {
		c.JSON(http.StatusNotFound, gin.H{"error": "Invitation not found"})
		return
	}
	if err != nil {
		log.Printf("Failed to respond to invitation %s: %v", invitation.ID, err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to update invitation"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"workspace_id": invitation.WorkspaceID, "status": status})
}

func currentUser(c *gin.Context) (models.User, bool) {
	var user models.User
	if err := database.DB.First(&user, "id = ?", c.GetString("userID")).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "User not found"})
		return user, false
	}
	return user, true
}

func sendInvitationEmail(email string, workspace models.Workspace) error {
	inviter := strings.TrimSpace(workspace.Owner.FirstName + " " + workspace.Owner.LastName)
	subject := fmt.Sprintf("You've been invited to %s on TaskScheduler", workspace.Name)
	body := fmt.Sprintf(`
		<html>
		<body>
			<h2>You've been invited to a workspace</h2>
			<p>%s invited you to join <strong>%s</strong> on TaskScheduler.</p>
			<p><a href="%s">Log in or sign up with this email address</a> to accept the invitation.</p>
			<p>This invitation expires in 7 days.</p>
		</body>
		</html>
	`, html.EscapeString(inviter), html.EscapeString(workspace.Name), os.Getenv("FRONTEND_URL"))

	return sendEmail(email, subject, body)
}
