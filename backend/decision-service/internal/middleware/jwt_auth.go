package middleware

import (
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v4"
	"gitlab.com/dacn9315724/course-registration-ddd/backend/decision-service/pkg/response"
)

// ContextKey constants for values stored in gin.Context.
const (
	ContextKeyUserID   = "user_id"
	ContextKeyUsername = "username"
)

// JWTClaims mirrors the auth-service PayloadClaims structure.
type JWTClaims struct {
	jwt.RegisteredClaims
	Username string `json:"username"`
	UserID   int32  `json:"user_id"`
}

func JWTAuthMiddleware(secretKey string) gin.HandlerFunc {
	return func(c *gin.Context) {
		// Step 1: Extract token from Authorization header
		token, ok := extractBearerToken(c)
		if !ok {
			c.AbortWithStatusJSON(http.StatusUnauthorized, response.APIResponse{
				Status:  http.StatusUnauthorized,
				Message: "Missing or invalid authorization header",
			})
			return
		}

		// Step 2: Parse and validate JWT
		claims, err := parseJWT(token, secretKey)
		if err != nil {
			c.AbortWithStatusJSON(http.StatusUnauthorized, response.APIResponse{
				Status:  http.StatusUnauthorized,
				Message: "Invalid or expired token",
			})
			return
		}

		// Step 3: Check expiration
		if claims.ExpiresAt != nil && claims.ExpiresAt.Time.Before(time.Now()) {
			c.AbortWithStatusJSON(http.StatusUnauthorized, response.APIResponse{
				Status:  http.StatusUnauthorized,
				Message: "Token has expired",
			})
			return
		}

		// Step 4: Store user info in context
		c.Set(ContextKeyUserID, claims.UserID)
		c.Set(ContextKeyUsername, claims.Username)

		c.Next()
	}
}

func extractBearerToken(c *gin.Context) (string, bool) {
	authHeader := c.GetHeader("Authorization")
	if authHeader == "" {
		return "", false
	}

	parts := strings.SplitN(authHeader, " ", 2)
	if len(parts) != 2 || !strings.EqualFold(parts[0], "Bearer") {
		return "", false
	}

	token := strings.TrimSpace(parts[1])
	if token == "" {
		return "", false
	}

	return token, true
}

// parseJWT parses a JWT token string and returns the claims.
func parseJWT(tokenString string, secretKey string) (*JWTClaims, error) {
	token, err := jwt.ParseWithClaims(tokenString, &JWTClaims{}, func(token *jwt.Token) (interface{}, error) {
		// Ensure signing method is HMAC
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("unexpected signing method: %v", token.Header["alg"])
		}
		return []byte(secretKey), nil
	})

	if err != nil {
		return nil, fmt.Errorf("token parsing failed: %w", err)
	}

	claims, ok := token.Claims.(*JWTClaims)
	if !ok || !token.Valid {
		return nil, fmt.Errorf("invalid token")
	}

	return claims, nil
}

// GetUserIDFromContext extracts the UserID stored by JWTAuthMiddleware.
func GetUserIDFromContext(c *gin.Context) (int32, bool) {
	val, exists := c.Get(ContextKeyUserID)
	if !exists {
		return 0, false
	}
	userID, ok := val.(int32)
	return userID, ok
}

// GetUsernameFromContext extracts the Username stored by JWTAuthMiddleware.
func GetUsernameFromContext(c *gin.Context) (string, bool) {
	val, exists := c.Get(ContextKeyUsername)
	if !exists {
		return "", false
	}
	username, ok := val.(string)
	return username, ok
}
