package middleware

import (
	"context"
	"net/http"

	"github.com/gin-gonic/gin"
	"gitlab.com/dacn9315724/course-registration-ddd/backend/course-service/utils/auth"
)

type contextKey string

const (
	SubjectUUIDKey contextKey = "subjectUUID"
	Username       contextKey = "username"
	UserID         contextKey = "user_id"
)

func AuthenMiddleware(cookieManager *auth.CookieManager, tokenManager *auth.TokenManager) gin.HandlerFunc {
	return func(c *gin.Context) {
		jwtToken, valid := cookieManager.GetTokenFromCookie(c)
		if valid != nil {
			c.JSON(http.StatusUnauthorized, gin.H{
				"code":    http.StatusUnauthorized,
				"message": "Authentication required",
			})
			c.Abort()
			return
		}

		claims, err := tokenManager.ParseJwtTokenSubject(jwtToken)
		if err != nil {
			c.JSON(http.StatusUnauthorized, gin.H{
				"code":    http.StatusUnauthorized,
				"message": "Invalid token: " + err.Error(),
			})
			c.Abort()
			return
		}

		ctx := context.WithValue(c.Request.Context(), SubjectUUIDKey, claims.RegisteredClaims.Subject)
		ctx = context.WithValue(ctx, Username, claims.Username)
		ctx = context.WithValue(ctx, UserID, claims.UserID)

		c.Request = c.Request.WithContext(ctx)
		c.Next()
	}
}
