package http

import (
	"github.com/gin-gonic/gin"
	"gitlab.com/dacn9315724/course-registration-ddd/backend/course-service/pkg/response"
)

func RegisterCourseRoutes(rg *gin.RouterGroup, handler *CourseHandler) {
	// Register the routes for course 
	courseGroupPublic := rg.Group("/course")
	{
		// Lấy thông tin cơ bản
		courseGroupPublic.GET("/:course_id", response.Wrap(handler.GetCourseById))

		// Lấy full thông tin 1 course (gọi service GetFullCourseInfoById)
		courseGroupPublic.GET("/full/:course_id", response.Wrap(handler.GetFullCourseInfoById))
		// courseGroupPublic.POST("/subject", response.Wrap(handler.GetCourseBySubjectIdAndTerm))
	}
	// Register the routes for subject
	subjectGroupPublic := rg.Group("/subject")
	{
		subjectGroupPublic.GET("/search", response.Wrap(handler.SearchSubjectsByCode))
	}
	courseGroupPrivate := rg.Group("/course")
	// courseGroupPrivate.Use(middleware.AuthenMiddleware(handler.cookieManager, handler.tokenManager))
	{
		courseGroupPrivate.POST("/create", response.Wrap(handler.CreateCourse))	
		courseGroupPrivate.POST("/update", response.Wrap(handler.UpdateCourse))	
		courseGroupPrivate.POST("/delete", response.Wrap(handler.DeleteCourse))
	}
}