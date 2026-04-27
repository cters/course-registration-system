package http

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

const (
	headerRequestID = "X-Request-ID"
	keyRequestID    = "request_id"

	// DefaultBodyLimit is the maximum accepted request body size (1 MiB).
	DefaultBodyLimit int64 = 1 << 20
)

// RequestID reads X-Request-ID from the incoming request, generates one if absent,
// echoes it in the response header, and stores it in the Gin context under "request_id".
func RequestID() gin.HandlerFunc {
	return func(c *gin.Context) {
		id := c.GetHeader(headerRequestID)
		if id == "" {
			id = uuid.New().String()
		}
		c.Set(keyRequestID, id)
		c.Header(headerRequestID, id)
		c.Next()
	}
}

// BodySizeLimit wraps the request body with http.MaxBytesReader so oversized
// payloads are rejected before binding. Gin's ShouldBindJSON will return an
// error and the handler will respond 400 automatically.
func BodySizeLimit(limit int64) gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, limit)
		c.Next()
	}
}

// CORS handles Cross-Origin Resource Sharing.
func CORS() gin.HandlerFunc {
	return func(ctx *gin.Context) {
		method := ctx.Request.Method

		// set response header
		ctx.Header("Access-Control-Allow-Origin", ctx.Request.Header.Get("Origin"))
		ctx.Header("Access-Control-Allow-Credentials", "true")
		ctx.Header("Access-Control-Allow-Headers", "Content-Type, Access-Control-Allow-Headers, Authorization, X-Requested-With")
		ctx.Header("Access-Control-Allow-Methods", "GET,POST,PUT,PATCH,DELETE,OPTIONS")

		if method == "OPTIONS" || method == "HEAD" {
			ctx.AbortWithStatus(204)
			return
		}

		ctx.Next()
	}
}
