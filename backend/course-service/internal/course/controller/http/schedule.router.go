package http

import (
	"github.com/gin-gonic/gin"
	"gitlab.com/dacn9315724/course-registration-ddd/backend/course-service/pkg/response"
)

func RegisterScheduleRoutes(rg *gin.RouterGroup, handler *ScheduleHandler) {
	// Register the routes for schedule
	scheduleGroupPublic := rg.Group("/schedule")
	{
		// Lấy thời khoá biểu theo các class IDs
		scheduleGroupPublic.POST("/classes", response.Wrap(handler.GetSchedulesByClassIDs))

		// Lấy thời khoá biểu theo student ID và period ID
		scheduleGroupPublic.GET("/student/:studentID/period/:periodID", response.Wrap(handler.GetSchedulesByStudentIdAndPeriodId))
	}
}
