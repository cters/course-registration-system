package http

import (
	"strconv"

	"github.com/gin-gonic/gin"
	"gitlab.com/dacn9315724/course-registration-ddd/backend/course-service/internal/course/application/service"
	"gitlab.com/dacn9315724/course-registration-ddd/backend/course-service/internal/course/controller/dto"
	"gitlab.com/dacn9315724/course-registration-ddd/backend/course-service/pkg/response"
	"gitlab.com/dacn9315724/course-registration-ddd/backend/course-service/utils"
)

type ScheduleHandler struct {
	scheduleService service.IScheduleService
}

// GetSchedulesByClassIDs godoc
// @Summary      Get schedules by class IDs
// @Description  Retrieve schedules for multiple class IDs
// @Tags         schedule
// @Accept       json
// @Produce      json
// @Param        request  body      dto.GetScheduleByClassIDsReq  true  "Class IDs Request"
// @Success      200 {object} response.StatusResponse{data=dto.GetSchedulesRes}
// @Failure      400 {object} response.APIError
// @Failure      404 {object} response.APIError
// @Failure      500 {object} response.APIError
// @Router       /schedule/classes [post]
func (h *ScheduleHandler) GetSchedulesByClassIDs(ctx *gin.Context) (res interface{}, err error) {
	var req dto.GetScheduleByClassIDsReq
	if err := ctx.ShouldBindJSON(&req); err != nil {
		return nil, response.NewValidationError(err.Error())
	}

	out, err := h.scheduleService.GetSchedulesByClassIDs(ctx.Request.Context(), req.ClassIDs)
	if err != nil {
		return nil, err
	}


	if out == nil {
		return []dto.GetScheduleRes{}, nil
	}
	return out.Schedules, nil
}


// GetSchedulesByStudentIdAndPeriodId godoc
// @Summary      Get schedules by student ID and period ID
// @Description  Retrieve schedules for a student in a specific period
// @Tags         schedule
// @Accept       json
// @Produce      json
// @Param        studentID  path      string  true  "Student ID"
// @Param        periodID   path      int32   true  "Period ID"
// @Success      200 {object} response.StatusResponse{data=dto.GetSchedulesRes}
// @Failure      400 {object} response.APIError
// @Failure      404 {object} response.APIError
// @Failure      500 {object} response.APIError
// @Router       /schedule/student/{studentID}/period/{periodID} [get]
func (h *ScheduleHandler) GetSchedulesByStudentIdAndPeriodId(ctx *gin.Context) (res interface{}, err error) {
	studentIDRaw := ctx.Param("studentID")
	periodIDRaw := ctx.Param("periodID")

	periodID, err := strconv.Atoi(periodIDRaw)
	if err != nil {
		return nil, response.NewValidationError(err.Error())
	}

	if err := utils.ValidateStudentID(studentIDRaw); err != nil {
		return nil, response.NewValidationError(err.Error())
	}

	out, err := h.scheduleService.GetSchedulesByStudentIdAndPeriodId(ctx.Request.Context(), studentIDRaw, int32(periodID))
	if err != nil {
		return nil, err
	}

	return out, nil
}

func NewScheduleHandler(scheduleService service.IScheduleService) *ScheduleHandler {
	return &ScheduleHandler{
		scheduleService: scheduleService,
	}
}