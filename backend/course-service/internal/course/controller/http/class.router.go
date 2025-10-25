package http

import (
	"github.com/gin-gonic/gin"
	"gitlab.com/dacn9315724/course-registration-ddd/backend/course-service/pkg/response"
)

func RegisterClassRoutes(rg *gin.RouterGroup, handler *ClassHandler) {
	// Register the routes for course
	classGroupPublic := rg.Group("/class")
	{
		classGroupPublic.GET("/:class_id", response.Wrap(handler.GetClassById))
		classGroupPublic.GET("/:class_id/details", response.Wrap(handler.GetClassDetails))
		classGroupPublic.GET("/course/:course_id", response.Wrap(handler.GetClassesByCourse))
	}
	classGroupPrivate := rg.Group("/class")
	// courseGroupPrivate.Use(middleware.AuthenMiddleware(handler.cookieManager, handler.tokenManager))
	{
		classGroupPrivate.POST("/create", response.Wrap(handler.CreateClass))
		classGroupPrivate.POST("/update", response.Wrap(handler.UpdateClass))
		classGroupPrivate.POST("/delete", response.Wrap(handler.DeleteClass))
	}
}
