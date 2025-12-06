package http

import (
	"github.com/gin-gonic/gin"
	"gitlab.com/dacn9315724/course-registration-ddd/backend/registration-service/pkg/response"
)

func RegisterRegistrationRoutes(rg *gin.RouterGroup, handler *RegistrationHandler) {
	// ===========
	// PUBLIC APIs
	// ===========
	registrationGroup := rg.Group("/registration")
	{
		// Enroll / Withdraw / Change
		registrationGroup.POST("/register", response.Wrap(handler.Enroll))
		registrationGroup.DELETE("/:classID", response.Wrap(handler.Withdraw))
		registrationGroup.PATCH("/:classID", response.Wrap(handler.ChangeCourse))

		// Streaming trạng thái
		registrationGroup.GET("/events", handler.StreamStatus)

		// Lớp SV đã đăng ký trong một period
		registrationGroup.GET("/student/:studentID/period/:periodID/classes", response.Wrap(handler.GetStudentRegisteredClassesInPeriod))
	}

	// // Unified Search cho LLM/AI agent
	// rg.GET("/search", response.Wrap(handler.Search)) // ?q&types=semester,period,registration,log&... (các filter phụ)

	// // Optional: AI helper endpoints
	// rg.GET("/ai/schema", response.Wrap(handler.GetAISchema))         // JSON Schema cho DTO/filters
	// rg.POST("/ai/explain-query", response.Wrap(handler.ExplainAIQuery)) // nhận q -> trả filters/AST

	// ============
	// ADMIN APIs
	// ============
	// registrationAdminGroup := rg.Group("/registration")
	// // registrationAdminGroup.Use(middleware.AuthenMiddleware(handler.cookieManager, handler.tokenManager))
	// {
		
	// }
}
