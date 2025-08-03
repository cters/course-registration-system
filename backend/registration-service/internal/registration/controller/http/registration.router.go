package http

import (
	"github.com/gin-gonic/gin"
	"gitlab.com/dacn9315724/course-registration-ddd/backend/registration-service/pkg/response"
)

func RegisterRegistrationRoutes(rg *gin.RouterGroup, handler *RegistrationHandler) {
	// Register the routes for registration
	registrationGroup := rg.Group("/registration")
	{
		registrationGroup.POST("/register", response.Wrap(handler.Enroll))
		registrationGroup.DELETE("/:courseID", response.Wrap(handler.Withdraw))
		registrationGroup.PATCH("/:courseID", response.Wrap(handler.ChangeCourse))
		registrationGroup.GET("/events", handler.StreamStatus)
	}
}
