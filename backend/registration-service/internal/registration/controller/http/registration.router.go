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

		// Periods
		registrationGroup.GET("/periods", response.Wrap(handler.GetRegistrationPeriods))
		registrationGroup.GET("/period/:periodID", response.Wrap(handler.GetRegistrationPeriodById))

		// Lớp SV đã đăng ký trong một period
		registrationGroup.GET("/student/:studentID/period/:periodID/classes", response.Wrap(handler.GetStudentRegisteredClassesInPeriod))
	}

	// Semesters
	// semGroup := rg.Group("/semesters")
	// {
	// 	semGroup.GET("", response.Wrap(handler.ListSemesters))             // ?code&name&is_active&date_contains&page&page_size&sort&fields
	// 	semGroup.GET("/:semesterID", response.Wrap(handler.GetSemester))   // ?fields&expand=periods
	// }

	// Registration Periods
	// periodsGroup := rg.Group("/periods")
	// {
	// 	periodsGroup.GET("", response.Wrap(handler.ListPeriods))                // ?semester_id&is_active&from&to&date_contains&q&page&page_size&sort&fields&expand=semester
	// 	periodsGroup.GET("/:periodID", response.Wrap(handler.GetPeriod))        // ?fields&expand=semester
	// 	periodsGroup.GET("/current", response.Wrap(handler.GetCurrentPeriods))  // ?at&semester_id
	// 	periodsGroup.GET("/:periodID/registrations", response.Wrap(handler.ListRegistrationsByPeriod)) // ?student_id&class_id&course_id&status&from&to&q&page&page_size&sort&fields&expand=period,semester
	// }

	// regsGroup := rg.Group("/registrations")
	// {
	// 	regsGroup.GET("", response.Wrap(handler.ListRegistrations))               // ?student_id&period_id&class_id&course_id&status&from&to&q&page&page_size&sort&fields&expand=period,semester
	// 	regsGroup.GET("/:registrationID", response.Wrap(handler.GetRegistration)) // ?fields&expand=period,semester

	// 	// Enroll/Withdraw/Change (RESTful rõ ràng)
	// 	regsGroup.POST("", response.Wrap(handler.Enroll)) // header: Idempotency-Key; body: RegisterCourseReq
	// 	regsGroup.POST("/bulk", response.Wrap(handler.BulkEnroll))
	// 	regsGroup.POST("/:registrationID/withdraw", response.Wrap(handler.WithdrawByRegistrationID))
	// 	regsGroup.POST("/:registrationID/change", response.Wrap(handler.ChangeCourseByRegistrationID))
	// }

	// logsGroup := rg.Group("/registration-logs")
	// {
	// 	logsGroup.GET("", response.Wrap(handler.ListRegistrationLogs)) // ?registration_id&period_id&student_id&action_contains&from&to&page&page_size&sort
	// 	logsGroup.GET("/stream", handler.StreamLogs)                   // SSE/WebSocket
	// }

	// // Unified Search cho LLM/AI agent
	// rg.GET("/search", response.Wrap(handler.Search)) // ?q&types=semester,period,registration,log&... (các filter phụ)

	// // Optional: AI helper endpoints
	// rg.GET("/ai/schema", response.Wrap(handler.GetAISchema))         // JSON Schema cho DTO/filters
	// rg.POST("/ai/explain-query", response.Wrap(handler.ExplainAIQuery)) // nhận q -> trả filters/AST

	// ============
	// ADMIN APIs
	// ============
	registrationAdminGroup := rg.Group("/registration")
	// registrationAdminGroup.Use(middleware.AuthenMiddleware(handler.cookieManager, handler.tokenManager))
	{
		// Semesters
		registrationAdminGroup.POST("/semester/create", response.Wrap(handler.CreateSemester))
		// registrationAdminGroup.PATCH("/semester/:semesterID", response.Wrap(handler.UpdateSemester))

		// API tạo đợt đăng ký
		registrationAdminGroup.POST("/period/create", response.Wrap(handler.CreateRegistrationPeriod))
		// registrationAdminGroup.PATCH("/period/:periodID", response.Wrap(handler.UpdateRegistrationPeriod))
		registrationAdminGroup.PATCH("/period/:periodID/open", response.Wrap(handler.OpenRegistrationPeriod))
		registrationAdminGroup.PATCH("/period/:periodID/close", response.Wrap(handler.CloseRegistrationPeriod))
		// registrationAdminGroup.DELETE("/period/:periodID", response.Wrap(handler.DeleteRegistrationPeriod))
	}
}
