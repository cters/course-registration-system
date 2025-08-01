package http

import (
	"github.com/gin-gonic/gin"
	"gitlab.com/dacn9315724/course-registration-ddd/backend/course-service/internal/middleware"
	"gitlab.com/dacn9315724/course-registration-ddd/backend/course-service/pkg/response"
)

func RegisterCourseRoutes(rg *gin.RouterGroup, handler *CourseHandler) {
	// Register the routes for authentication
	courseGroupPublic := rg.Group("/course")
	{
		courseGroupPublic.GET("/:course_id", response.Wrap(handler.GetCourseById))
		courseGroupPublic.POST("/subject", response.Wrap(handler.GetCourseBySubjectIdAndTerm))
	}
	courseGroupPrivate := rg.Group("/course")
	courseGroupPrivate.Use(middleware.AuthenMiddleware(handler.cookieManager, handler.tokenManager))
	{
		courseGroupPrivate.POST("/create", response.Wrap(handler.CreateCourse))	
		courseGroupPrivate.POST("/update", response.Wrap(handler.UpdateCourse))	
		courseGroupPrivate.POST("/delete", response.Wrap(handler.DeleteCourse))
	}
}