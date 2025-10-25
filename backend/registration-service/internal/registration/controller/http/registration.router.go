package http

import (
	"github.com/gin-gonic/gin"
	"gitlab.com/dacn9315724/course-registration-ddd/backend/registration-service/pkg/response"
)

func RegisterRegistrationRoutes(rg *gin.RouterGroup, handler *RegistrationHandler) {
	// Public group cho đăng ký
	registrationGroup := rg.Group("/registration")
	{
		registrationGroup.POST("/register", response.Wrap(handler.Enroll))
		registrationGroup.DELETE("/:classID", response.Wrap(handler.Withdraw))
		registrationGroup.PATCH("/:classID", response.Wrap(handler.ChangeCourse))
		registrationGroup.GET("/events", handler.StreamStatus)
		registrationGroup.GET("/periods", response.Wrap(handler.GetRegistrationPeriods))
		registrationGroup.GET("/period/:periodID", response.Wrap(handler.GetRegistrationPeriodById))
		registrationGroup.GET("/student/:studentID/period/:periodID/classes", response.Wrap(handler.GetStudentRegisteredClassesInPeriod))
	}

	// Private group cho quản trị
	registrationAdminGroup := rg.Group("/registration")
	// registrationAdminGroup.Use(middleware.AuthenMiddleware(handler.cookieManager, handler.tokenManager))
	{
		// API tạo đợt đăng ký
		registrationAdminGroup.POST("/period/create", response.Wrap(handler.CreateRegistrationPeriod))
		registrationAdminGroup.PATCH("/period/:periodID/open", response.Wrap(handler.OpenRegistrationPeriod))
		registrationAdminGroup.PATCH("/period/:periodID/close", response.Wrap(handler.CloseRegistrationPeriod))
		registrationAdminGroup.POST("/semester/create", response.Wrap(handler.CreateSemester))
	}
}
