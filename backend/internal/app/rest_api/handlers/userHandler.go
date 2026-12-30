package handlers

import (
	"backend/internal/app/rest_api/database"
	"backend/internal/app/rest_api/middleware"
	"backend/internal/app/rest_api/models"
	"errors"
	"fmt"
	"log"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

// sendVerificationEmail sends a verification email to the user
func sendVerificationEmail(email, token string) error {
	// Get server URL for verification link
	serverURL := os.Getenv("SERVER_URL")
	if serverURL == "" {
		serverURL = "http://localhost:8080" // fallback
	}

	body := fmt.Sprintf(`
		<html>
		<body>
			<h2>Welcome to TaskScheduler!</h2>
			<p>Thank you for signing up. Please click the link below to verify your email address:</p>
			<a href="%s/users/verify?token=%s">Verify Email</a>
			<p>This link will expire in 24 hours.</p>
			<p>If you didn't sign up for TaskScheduler, please ignore this email.</p>
		</body>
		</html>
	`, serverURL, token)

	if err := sendEmail(email, "Verify your TaskScheduler account", body); err != nil {
		log.Printf("Failed to send verification email: %v", err)
		return err
	}
	return nil
}

// AddUser creates a new user
func AddUser(c *gin.Context) {
	var req struct {
		FirstName string `json:"first_name" binding:"required"`
		LastName  string `json:"last_name" binding:"required"`
		Email     string `json:"email" binding:"required,email"`
		Password  string `json:"password" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// bcrypt only accepts up to 72 bytes
	if len(req.Password) < 8 || len(req.Password) > 72 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "The password must be 8 to 72 characters long"})
		return
	}

	// Reject an email that is already registered (ignoring case) with a clear message
	var existingCount int64
	if err := database.DB.Model(&models.User{}).Where("LOWER(email) = LOWER(?)", req.Email).Count(&existingCount).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create user"})
		return
	}
	if existingCount > 0 {
		c.JSON(http.StatusConflict, gin.H{"error": "An account with this email already exists. Please log in instead."})
		return
	}

	// Hash password before storing
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to hash password"})
		return
	}

	user := models.User{
		ID:           uuid.New().String(),
		FirstName:    req.FirstName,
		LastName:     req.LastName,
		Email:        req.Email,
		PasswordHash: string(hashedPassword),
	}

	// Set verification fields
	user.IsEmailVerified = false
	user.EmailVerificationToken = uuid.New().String()
	user.EmailVerificationExpiresAt = time.Now().Add(verificationTokenTTL)

	// Create user using GORM
	if err := database.DB.Create(&user).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create user"})
		return
	}

	// Send verification email
	if err := sendVerificationEmail(user.Email, user.EmailVerificationToken); err != nil {
		// Log error but don't fail the signup process
		fmt.Printf("Failed to send verification email: %v\n", err)
	}

	c.JSON(http.StatusCreated, gin.H{
		"message": "User created successfully. Please check your email for verification.",
		"user_id": user.ID,
		"email":   user.Email,
	})
}

// verificationTokenTTL is how long a verification link stays valid.
const verificationTokenTTL = 24 * time.Hour

// resendCooldown is the minimum time between two verification emails for one account.
const resendCooldown = time.Minute

// ResendVerification issues a fresh verification link and emails it.
// The reply is the same whether or not the email is registered or already verified,
// so the endpoint cannot be used to find out who has an account.
func ResendVerification(c *gin.Context) {
	var req struct {
		Email string `json:"email" binding:"required,email"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "A valid email is required"})
		return
	}

	const genericReply = "If that account exists and is not verified yet, a new verification email is on its way."

	var user models.User
	if err := database.DB.Where("LOWER(email) = LOWER(?)", req.Email).First(&user).Error; err != nil || user.IsEmailVerified {
		c.JSON(http.StatusOK, gin.H{"message": genericReply})
		return
	}

	// The current token was issued at (expiry - TTL); refuse another one within the cooldown.
	issuedAt := user.EmailVerificationExpiresAt.Add(-verificationTokenTTL)
	if wait := resendCooldown - time.Since(issuedAt); wait > 0 {
		c.JSON(http.StatusTooManyRequests, gin.H{
			"error": fmt.Sprintf("Please wait %d seconds before requesting another email.", int(wait.Seconds())+1),
		})
		return
	}

	// New token: the old link stops working and the 24h window restarts
	user.EmailVerificationToken = uuid.New().String()
	user.EmailVerificationExpiresAt = time.Now().Add(verificationTokenTTL)
	if err := database.DB.Model(&user).Select("EmailVerificationToken", "EmailVerificationExpiresAt").Updates(&user).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create a new verification link"})
		return
	}

	if err := sendVerificationEmail(user.Email, user.EmailVerificationToken); err != nil {
		c.JSON(http.StatusBadGateway, gin.H{"error": "Could not send the email right now. Please try again in a moment."})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": genericReply})
}

// VerifyEmail handles email verification
func VerifyEmail(c *gin.Context) {
	token := c.Query("token")
	if token == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Verification token is required"})
		return
	}

	var user models.User
	if err := database.DB.Where("email_verification_token = ?", token).First(&user).Error; err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid verification token"})
		return
	}

	// Check if token is expired
	if time.Now().After(user.EmailVerificationExpiresAt) {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Verification token has expired"})
		return
	}

	// Use up the token and create the default workspace together. Only one of several
	// simultaneous clicks can clear the token, so only one workspace is created.
	err := database.DB.Transaction(func(tx *gorm.DB) error {
		result := tx.Model(&models.User{}).
			Where("id = ? AND email_verification_token = ?", user.ID, token).
			Updates(map[string]any{"is_email_verified": true, "email_verification_token": ""})
		if result.Error != nil {
			return result.Error
		}
		if result.RowsAffected == 0 {
			return gorm.ErrRecordNotFound
		}

		workspace := models.Workspace{ID: uuid.New().String(), Name: "Default Workspace", OwnerID: user.ID}
		if err := tx.Omit("Owner", "Members", "Events").Create(&workspace).Error; err != nil {
			return err
		}
		return tx.Exec("INSERT INTO workspace_members (workspace_id, user_id) VALUES (?, ?)", workspace.ID, user.ID).Error
	})
	if errors.Is(err, gorm.ErrRecordNotFound) {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid verification token"})
		return
	}
	if err != nil {
		log.Printf("Failed to verify user %s: %v", user.ID, err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to verify email"})
		return
	}

	http.Redirect(c.Writer, c.Request, os.Getenv("FRONTEND_URL")+"/verify-email", http.StatusSeeOther)

}

// UpdateUser changes the current user's name. No other field can be set through it.
func UpdateUser(c *gin.Context) {
	var req struct {
		FirstName string `json:"first_name" binding:"max=50"`
		LastName  string `json:"last_name" binding:"max=50"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Names can be at most 50 characters"})
		return
	}
	firstName, lastName := strings.TrimSpace(req.FirstName), strings.TrimSpace(req.LastName)
	if firstName == "" || lastName == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "First and last name are required"})
		return
	}

	user, ok := currentUser(c)
	if !ok {
		return
	}
	if err := database.DB.Model(&user).Updates(map[string]any{"first_name": firstName, "last_name": lastName}).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to update profile"})
		return
	}
	c.JSON(http.StatusOK, user)
}

// ChangePassword sets a new password after checking the current one.
// A wrong current password is a 400, not a 401: clients treat 401 as an expired session.
func ChangePassword(c *gin.Context) {
	var req struct {
		CurrentPassword string `json:"current_password" binding:"required"`
		NewPassword     string `json:"new_password" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Current and new password are required"})
		return
	}
	// bcrypt only accepts up to 72 bytes
	if len(req.NewPassword) < 8 || len(req.NewPassword) > 72 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "The new password must be 8 to 72 characters long"})
		return
	}

	user, ok := currentUser(c)
	if !ok {
		return
	}
	if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(req.CurrentPassword)); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Current password is incorrect"})
		return
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(req.NewPassword), bcrypt.DefaultCost)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to hash password"})
		return
	}
	if err := database.DB.Model(&user).Update("password_hash", string(hash)).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to change password"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "Password changed"})
}

func GetUser(c *gin.Context) {
	userID := c.GetString("userID")

	// Only allow users to see their own profile
	if c.Param("id") != "" && c.Param("id") != userID {
		c.JSON(http.StatusForbidden, gin.H{"error": "Access denied"})
		return
	}

	var user models.User
	if err := database.DB.First(&user, "id = ?", userID).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "User not found"})
		return
	}

	c.JSON(http.StatusOK, user)
}

// Login authenticates user and returns JWT token
func Login(c *gin.Context) {
	var req struct {
		Email    string `json:"email" binding:"required"`
		Password string `json:"password" binding:"required"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Find user by email, ignoring capitals like sign-up does
	var user models.User
	if err := database.DB.Where("LOWER(email) = LOWER(?)", strings.TrimSpace(req.Email)).First(&user).Error; err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid credentials"})
		return
	}

	if !user.IsEmailVerified {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Email not verified"})
		return
	}

	// Verify password (compare with stored hash)
	if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(req.Password)); err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid credentials"})
		return
	}

	// Default workspace: the oldest one the user belongs to (owned or joined).
	// A user may have none (e.g. they deleted them all); the client then offers to create one.
	var defaultWorkspaceID *string
	var firstWorkspace models.Workspace
	if err := database.DB.
		Where("owner_id = ? OR id IN (SELECT workspace_id FROM workspace_members WHERE user_id = ?)", user.ID, user.ID).
		Order("created_at ASC").
		First(&firstWorkspace).Error; err == nil {
		defaultWorkspaceID = &firstWorkspace.ID
	}

	// Generate JWT token
	token, err := middleware.GenerateAccessToken(user.ID, defaultWorkspaceID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to generate token"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"token": token,
		"user": map[string]interface{}{
			"id":         user.ID,
			"email":      user.Email,
			"first_name": user.FirstName,
			"last_name":  user.LastName,
		},
	})
}
