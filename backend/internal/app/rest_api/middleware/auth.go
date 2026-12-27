package middleware

import (
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
)

// jwtSecret signs and checks tokens. main sets it once at startup.
var jwtSecret []byte

// SetJWTSecret sets the secret used to sign and check tokens
func SetJWTSecret(secret string) {
	jwtSecret = []byte(secret)
}

// GetJWTSecret returns the JWT secret set at startup
func GetJWTSecret() []byte {
	return jwtSecret
}

// GenerateAccessToken creates a JWT token for user
func GenerateAccessToken(userID string, workspaceID *string) (string, error) {
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"user": map[string]interface{}{
			"id": userID,
		},
		"exp": time.Now().Add(time.Hour * 24).Unix(),
	})

	if workspaceID != nil {
		token.Claims.(jwt.MapClaims)["workspace_id"] = *workspaceID
	}

	tokenString, err := token.SignedString(GetJWTSecret())
	if err != nil {
		return "", err
	}

	return tokenString, nil
}

// GetCurrentAccessToken extracts user ID from JWT token
func GetCurrentAccessToken(c *gin.Context) map[string]string {
	// Get Authorization header
	authHeader := c.GetHeader("Authorization")
	if authHeader == "" {
		return map[string]string{}
	}

	// Extract token from "Bearer <token>"
	// Split by space and take the last part (handles "Bearer TOKEN" and "Bearer Bearer TOKEN")
	parts := strings.Fields(authHeader)
	if len(parts) == 0 {
		return map[string]string{}
	}

	tokenString := parts[len(parts)-1] // Take last part
	if tokenString == "" {
		fmt.Println("Token string is empty")
		return map[string]string{}
	}

	// Check if token has 3 parts (header.payload.signature)
	tokenParts := strings.Split(tokenString, ".")
	if len(tokenParts) != 3 {
		fmt.Println("Token doesn't have 3 parts:", len(tokenParts))
		return map[string]string{}
	}

	// Parse and validate token
	token, err := jwt.ParseWithClaims(tokenString, jwt.MapClaims{}, func(token *jwt.Token) (interface{}, error) {
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, jwt.ErrSignatureInvalid
		}
		return GetJWTSecret(), nil
	})

	if err != nil || token == nil {
		fmt.Println("Token validation error:", err)
		return map[string]string{}
	}

	Ids := make(map[string]string)
	// Extract user ID from claims
	if claims, ok := token.Claims.(jwt.MapClaims); ok {
		if user, exists := claims["user"].(map[string]any); exists {
			if userID, exists := user["id"]; exists {
				if id, ok := userID.(string); ok {
					Ids["user_id"] = id
				}
			}
		}
		if workspaceID, exists := claims["workspace_id"]; exists {
			if id, ok := workspaceID.(string); ok {
				Ids["workspace_id"] = id
			}
		}
	}

	return Ids
}

func CheckTokenExpiration(c *gin.Context) {
	IDs := GetCurrentAccessToken(c)
	if len(IDs) == 0 {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Authentication required"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"valid": true, "message": "Token is valid"})
}
