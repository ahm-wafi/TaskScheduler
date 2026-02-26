package middleware

import (
	config "backend/configs"
	"fmt"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
)

// GetJWTSecret returns the JWT secret from config
func GetJWTSecret() []byte {
	cfg, err := config.LoadConfig("configs/dev.env")
	if err != nil {
		// Fallback to default if config fails
		return []byte("default-secret-change-in-production")
	}
	return []byte(cfg.JWT.Secret)
}

// GenerateJWT creates a JWT token for user
func GenerateJWT(userID string) (string, error) {
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"user": map[string]interface{}{
			"id": userID,
		},
		"exp": time.Now().Add(time.Hour * 24).Unix(),
	})

	tokenString, err := token.SignedString(GetJWTSecret())
	if err != nil {
		return "", err
	}

	return tokenString, nil
}

// GetCurrentUserID extracts user ID from JWT token
func GetCurrentUserID(c *gin.Context) string {
	// Get Authorization header
	authHeader := c.GetHeader("Authorization")
	if authHeader == "" {
		return ""
	}

	// Extract token from "Bearer <token>"
	// Split by space and take the last part (handles "Bearer TOKEN" and "Bearer Bearer TOKEN")
	parts := strings.Fields(authHeader)
	if len(parts) == 0 {
		return ""
	}

	tokenString := parts[len(parts)-1] // Take last part
	if tokenString == "" {
		fmt.Println("Token string is empty")
		return ""
	}

	// Check if token has 3 parts (header.payload.signature)
	tokenParts := strings.Split(tokenString, ".")
	if len(tokenParts) != 3 {
		fmt.Println("Token doesn't have 3 parts:", len(tokenParts))
		for i, part := range tokenParts {
			fmt.Printf("Part %d: %s (length: %d)\n", i, part, len(part))
		}
		return ""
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
		return ""
	}

	// Extract user ID from claims
	if claims, ok := token.Claims.(jwt.MapClaims); ok {
		if user, exists := claims["user"].(map[string]any); exists {
			if userID, exists := user["id"]; exists {
				if id, ok := userID.(string); ok {
					return id
				}
			}
		}
	}

	return ""
}
