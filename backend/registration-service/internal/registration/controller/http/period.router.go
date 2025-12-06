package http

import (
	"github.com/gin-gonic/gin"
	"gitlab.com/dacn9315724/course-registration-ddd/backend/registration-service/pkg/response"
)

func RegisterRegistrationPeriodRoutes(rg *gin.RouterGroup, handler *RegistrationPeriodHandler) {
	// ===========
	// PUBLIC APIs
	// ===========
	periodGroup := rg.Group("/period")
	{
		periodGroup.GET("/", response.Wrap(handler.GetRegistrationPeriods))
		periodGroup.GET("/:periodID", response.Wrap(handler.GetRegistrationPeriodById))
	}

	// ============
	// ADMIN APIs
	// ============
	periodAdminGroup := rg.Group("/period")
	// periodAdminGroup.Use(middleware.AuthenMiddleware(handler.cookieManager, handler.tokenManager))
	{
		// API tạo đợt đăng ký
		periodAdminGroup.POST("/create", response.Wrap(handler.CreateRegistrationPeriod))
		// periodAdminGroup.PATCH("/period/:periodID", response.Wrap(handler.UpdateRegistrationPeriod))
		periodAdminGroup.PATCH("/:periodID/open", response.Wrap(handler.OpenRegistrationPeriod))
		periodAdminGroup.PATCH("/:periodID/close", response.Wrap(handler.CloseRegistrationPeriod))
		// periodAdminGroup.DELETE("/period/:periodID", response.Wrap(handler.DeleteRegistrationPeriod))
	}
}
