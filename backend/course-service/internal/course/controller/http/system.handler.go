package http

import (
	"github.com/gin-gonic/gin"
	"gitlab.com/dacn9315724/course-registration-ddd/backend/course-service/internal/course/application/service"
	"gitlab.com/dacn9315724/course-registration-ddd/backend/course-service/pkg/response"
)

type SystemHandler struct {
	courseAdminService service.ICourseAdmin
}

func NewSystemHandler(courseAdminService service.ICourseAdmin) *SystemHandler {
	return &SystemHandler{
		courseAdminService: courseAdminService,
	}
}

// WarmUpSubjectFactsCache triggers background cache warmup operations for subject rules
func (h *SystemHandler) WarmUpSubjectFactsCache(c *gin.Context) {
	err := h.courseAdminService.WarmUpSubjectRuleFacts(c.Request.Context())
	if err != nil {
		response.ErrorResponse(c, response.NewInternalServerError(err))
		return
	}

	response.OK(c, "Cache warmup completed successfully")
}
