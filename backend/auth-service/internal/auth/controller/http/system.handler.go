package http

import (
	"github.com/gin-gonic/gin"
	"gitlab.com/dacn9315724/course-registration-ddd/backend/auth-service/internal/auth/application/service"
	"gitlab.com/dacn9315724/course-registration-ddd/backend/auth-service/pkg/response"
)

type SystemHandler struct {
	authService service.AuthService
}

func NewSystemHandler(authService service.AuthService) *SystemHandler {
	return &SystemHandler{
		authService: authService,
	}
}

// WarmUpCache triggers background cache warmup operations
func (h *SystemHandler) WarmUpStudentFactsCache(c *gin.Context) {
	// Call synchronously or asynchronously. For an API, synchronously is fine if it takes a few seconds,
	// but asynchronously is safer to avoid context timeout.
	// We'll call it synchronously so the client gets success/fail status.
	err := h.authService.WarmUpStudentEnrollmentFacts(c.Request.Context())
	if err != nil {
		response.ErrorResponse(c, response.NewInternalServerError(err))
		return
	}

	response.OK(c, "Cache warmup completed successfully")
}
