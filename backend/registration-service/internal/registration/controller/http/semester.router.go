package http

import (
	"github.com/gin-gonic/gin"
	"gitlab.com/dacn9315724/course-registration-ddd/backend/registration-service/pkg/response"
)

func RegisterSemesterRoutes(rg *gin.RouterGroup, handler *SemesterHandler) {
	// ===========
	// PUBLIC APIs
	// ===========
	// Semesters
	semGroup := rg.Group("/semester")
	{
		semGroup.GET("/", response.Wrap(handler.ListSemesters))
		semGroup.GET("/:semesterID", response.Wrap(handler.GetSemesterByID))
	}

	// ============
	// ADMIN APIs
	// ============
	semesterAdminGroup := rg.Group("/semester")
	// registrationAdminGroup.Use(middleware.AuthenMiddleware(handler.cookieManager, handler.tokenManager))
	{
		// Semesters
		semesterAdminGroup.POST("/create", response.Wrap(handler.CreateSemester))
		// registrationAdminGroup.PATCH("/semester/:semesterID", response.Wrap(handler.UpdateSemester))
	}
}
