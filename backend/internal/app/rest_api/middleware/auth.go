package middleware

import (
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
		return ""
	}

	// Check if token has 3 parts (header.payload.signature)
	if len(strings.Split(tokenString, ".")) != 3 {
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
