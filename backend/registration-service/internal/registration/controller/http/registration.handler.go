package http

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/go-playground/validator"

	"gitlab.com/dacn9315724/course-registration-ddd/backend/registration-service/internal/registration/application/event"
	"gitlab.com/dacn9315724/course-registration-ddd/backend/registration-service/internal/registration/application/service"
	"gitlab.com/dacn9315724/course-registration-ddd/backend/registration-service/internal/registration/controller/dto"
	"gitlab.com/dacn9315724/course-registration-ddd/backend/registration-service/pkg/response"
	"gitlab.com/dacn9315724/course-registration-ddd/backend/registration-service/utils"
	"gitlab.com/dacn9315724/course-registration-ddd/backend/registration-service/utils/auth"
)

type RegistrationHandler struct {
	service       service.RegistrationService
	cookieManager *auth.CookieManager
	tokenManager  *auth.TokenManager
	eventBus      event.EventBus
}

// GetRegistrationPeriods godoc
// @Summary Get registration periods
// @Description Lấy danh sách đợt đăng ký môn học
// @Tags registration
// @Accept json
// @Produce json
// @Success 200 {object} response.StatusResponse{data=[]dto.RegistrationPeriodsRes} "List of registration periods"
// @Failure 400 {object} response.APIError "Invalid request data"
// @Failure 500 {object} response.APIError "Failed to get registration periods"
// @Router /registration/periods [get]
func (rh *RegistrationHandler) GetRegistrationPeriods(ctx *gin.Context) (res interface{}, err error) {
	periods, err := rh.service.GetRegistrationPeriods(ctx.Request.Context())
	if err != nil {
		return nil, response.NewAPIError(http.StatusInternalServerError, "Failed to get registration periods", err.Error())
	}
	return response.StatusResponse{
		Status:  http.StatusOK,
		Message: "Registration periods fetched successfully",
		Data:    periods,
	}, nil
}

// Enroll godoc
// @Summary Enroll in a course
// @Description Đăng ký môn học (xử lý async, trả về Accepted)
// @Tags registration
// @Accept json
// @Produce json
// @Param request body dto.RegisterCourseReq true "Course registration request"
// @Success 202 {object} response.StatusResponse "Course enrolled in background"
// @Failure 400 {object} response.APIError "Invalid request data"
// @Failure 401 {object} response.APIError "Unauthorized"
// @Failure 500 {object} response.APIError "Failed to enroll course"
// @Router /registration/register [post]
func (rh *RegistrationHandler) Enroll(ctx *gin.Context) (res interface{}, err error) {
	token, err := rh.cookieManager.GetTokenFromCookie(ctx)
	if err != nil {
		return nil, response.NewAPIError(http.StatusUnauthorized, "Unauthorized", "Invalid or missing token")
	}
	tokenClaims, err := rh.tokenManager.ParseJwtTokenSubject(token)
	if err != nil {
		return nil, response.NewAPIError(http.StatusUnauthorized, "Unauthorized", "Invalid or missing token")
	}

	var req dto.RegisterCourseReq
	if err := ctx.ShouldBindJSON(&req); err != nil {
		return nil, response.NewAPIError(http.StatusBadRequest, "Invalid request data", err.Error())
	}
	validation, exists := ctx.Get("validation")
	if !exists {
		return nil, response.NewAPIError(http.StatusBadRequest, "Invalid request", "Validation not found")
	}
	if apiErr := utils.ValidateStruct(req, validation.(*validator.Validate)); apiErr != nil {
		return nil, apiErr
	}

	statusCode, err := rh.service.CheckUserRegisteredCourse(ctx.Request.Context(), req.CourseId, req.StudentId)
	if err != nil {
		return nil, response.NewAPIError(statusCode, "Failed to enroll course", err.Error())
	}

	go func(courseID int32, userID int32) {
		btx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()

		_, err := rh.service.Enroll(btx, &req)
		ev := event.RegistrationEvent{
			CourseID:           courseID,
			RegistrationStatus: "ENROLLED",
		}
		if err != nil {
			ev.RegistrationStatus = "ENROLL_FAILED"
			ev.Error = err.Error()
			fmt.Printf("Failed to enroll course: %v\n", err)
		} else {
			fmt.Printf("Course %d enrolled successfully for user %d\n", courseID, userID)
		}

		ch := rh.eventBus.GetChannel(userID)
		select {
		case ch <- ev:
			// Successfully sent event
		default:
			// Do not block if client is not listening
		}
	}(req.CourseId, tokenClaims.UserID)

	return response.StatusResponse{
		Status:  http.StatusAccepted,
		Message: "Course enrolled in the background",
		Data:    nil,
	}, nil
}

// Withdraw godoc
// @Summary Withdraw from a course
// @Description Hủy đăng ký một môn học
// @Tags registration
// @Produce json
// @Param classID path int true "Class ID"
// @Param body body dto.WithdrawCourseReq true "Withdraw Request"
// @Success 202 {object} response.StatusResponse "Withdraw in background"
// @Failure 400 {object} response.APIError "Invalid course ID"
// @Failure 401 {object} response.APIError "Unauthorized"
// @Failure 404 {object} response.APIError "Course not found"
// @Failure 500 {object} response.APIError "Failed to withdraw course"
// @Router /registration/{classID} [delete]
func (rh *RegistrationHandler) Withdraw(ctx *gin.Context) (res interface{}, err error) {
	token, err := rh.cookieManager.GetTokenFromCookie(ctx)
	if err != nil {
		ctx.Status(http.StatusUnauthorized)
		return
	}
	tokenClaims, err := rh.tokenManager.ParseJwtTokenSubject(token)
	if err != nil {
		ctx.Status(http.StatusUnauthorized)
		return
	}

	classIDRaw := ctx.Param("classID")
	classIDInt64, err := strconv.ParseInt(classIDRaw, 10, 32)
	if err != nil {
		return nil, response.NewAPIError(http.StatusBadRequest, "Invalid class ID", err.Error())
	}
	classID := int32(classIDInt64)

	var req dto.WithdrawCourseReq
	if err := ctx.ShouldBindJSON(&req); err != nil {
		return nil, response.NewAPIError(http.StatusBadRequest, "Invalid request body", err.Error())
	}

	statusCode, err := rh.service.CheckUserRegisteredCourse(ctx.Request.Context(), classID, req.StudentID)
	if err != nil && statusCode != http.StatusConflict {
		return nil, response.NewAPIError(http.StatusNotFound, "Failed to change class", err.Error())
	}
	if statusCode == http.StatusAccepted {
		return nil, response.NewAPIError(http.StatusConflict, "User not registered for this class", "")
	}

	go func(classID, userID int32) {
		btx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()

		_, err := rh.service.Withdraw(btx, classID, req.StudentID)
		ev := event.RegistrationEvent{
			CourseID:           classID,
			RegistrationStatus: "WITHDRAWN",
		}
		if err != nil {
			ev.RegistrationStatus = "WITHDRAW_FAILED"
			ev.Error = err.Error()
			fmt.Printf("Failed to withdraw class: %v\n", err)
		} else {
			fmt.Printf("Class %d withdrawn successfully for user %d\n", classID, userID)
		}

		ch := rh.eventBus.GetChannel(userID)
		select {
		case ch <- ev:
			// gửi thành công
		default:
			// không block nếu client không lắng nghe
		}
	}(classID, tokenClaims.UserID)

	return response.StatusResponse{
		Status:  http.StatusAccepted,
		Message: "Registration canceled in the background",
		Data:    nil,
	}, nil
}

// ChangeCourse godoc
// @Summary Change registered course
// @Description Đổi môn học đã đăng ký
// @Tags registration
// @Accept json
// @Produce json
// @Param courseID path int true "Current Course ID"
// @Param request body dto.ChangeCourseReq true "Change course request"
// @Success 202 {object} response.StatusResponse "Change course in background"
// @Failure 400 {object} response.APIError "Invalid request data"
// @Failure 401 {object} response.APIError "Unauthorized"
// @Failure 404 {object} response.APIError "Course not found"
// @Failure 500 {object} response.APIError "Failed to change course"
// @Router /registration/{courseID} [patch]
func (rh *RegistrationHandler) StreamStatus(ctx *gin.Context) {
	token, err := rh.cookieManager.GetTokenFromCookie(ctx)
	if err != nil {
		ctx.Status(http.StatusUnauthorized)
		return
	}
	tokenClaims, err := rh.tokenManager.ParseJwtTokenSubject(token)
	if err != nil {
		ctx.Status(http.StatusUnauthorized)
		return
	}

	fmt.Printf("Streaming status for student ID: %d\n", tokenClaims.UserID)

	ch := rh.eventBus.GetChannel(tokenClaims.UserID)
	defer rh.eventBus.RemoveChannel(tokenClaims.UserID)

	w := ctx.Writer
	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("Connection", "keep-alive")
	flusher, _ := w.(http.Flusher)

	for {
		select {
		case <-ctx.Request.Context().Done():
			return
		case event := <-ch:
			data, _ := json.Marshal(event)
			fmt.Fprintf(w, "event: registration\ndata: %s\n\n", data)
			flusher.Flush()
		}
	}

	// ticker := time.NewTicker(500 * time.Millisecond)
	// defer ticker.Stop()
	// lastStatus := make(map[int64]string)
	// for {
	// 	select {
	// 	case <-ctx.Request.Context().Done():
	// 		return
	// 	case <-ticker.C:
	// 		// 4) Lấy tất cả registrations của student
	// 		regs, err := rh.service.GetRegistrationsByStudentId(ctx.Request.Context(), int64(tokenClaims.UserID))
	// 		if err != nil {
	// 			fmt.Fprintf(w, "event: error\ndata: %q\n\n", err.Error())
	// 			flusher.Flush()
	// 			return
	// 		}
	// 		// 5) Với mỗi reg, compare vs lastStatus, nếu khác thì gửi event
	// 		for _, reg := range regs {
	// 			old, seen := lastStatus[reg.RegistrationID]
	// 			fmt.Printf("Registration ID: %d, Status: %s\n", reg.RegistrationID, reg.RegistrationStatus)
	// 			fmt.Printf("Old Status: %s, Seen: %t\n", old, seen)
	// 			if !seen || old != reg.RegistrationStatus {
	// 				// gửi qua SSE: bạn có thể include cả ID lẫn status
	// 				fmt.Fprintf(w,
	// 					"event: registration\n"+
	// 						"data: {\"registration_id\":%d, \"status\":%q}\n\n",
	// 					reg.RegistrationID,
	// 					reg.RegistrationStatus,
	// 				)
	// 				flusher.Flush()
	// 				lastStatus[reg.RegistrationID] = reg.RegistrationStatus
	// 			}
	// 		}
	// 	}
	// }
}

// StreamStatus godoc
// @Summary Stream registration status updates
// @Description SSE stream gửi thông báo khi có thay đổi trạng thái đăng ký
// @Tags registration
// @Produce text/event-stream
// @Success 200 {string} string "stream of registration events"
// @Failure 401 {string} string "Unauthorized"
// @Router /registration/events [get]
func (rh *RegistrationHandler) ChangeCourse(ctx *gin.Context) (res interface{}, err error) {
	token, err := rh.cookieManager.GetTokenFromCookie(ctx)
	if err != nil {
		ctx.Status(http.StatusUnauthorized)
		return
	}
	tokenClaims, err := rh.tokenManager.ParseJwtTokenSubject(token)
	if err != nil {
		ctx.Status(http.StatusUnauthorized)
		return
	}

	classIDRaw := ctx.Param("classID")
	classIDInt32, err := strconv.ParseInt(classIDRaw, 10, 32)
	if err != nil {
		return nil, response.NewAPIError(http.StatusBadRequest, "Invalid class ID", err.Error())
	}
	classID := int32(classIDInt32)

	var req dto.ChangeCourseReq
	if err := ctx.ShouldBindJSON(&req); err != nil {
		return nil, response.NewAPIError(http.StatusBadRequest, "Invalid request data", err.Error())
	}
	validation, exists := ctx.Get("validation")
	if !exists {
		return nil, response.NewAPIError(http.StatusBadRequest, "Invalid request", "Validation not found")
	}
	if apiErr := utils.ValidateStruct(req, validation.(*validator.Validate)); apiErr != nil {
		return nil, apiErr
	}

	statusCode, err := rh.service.CheckCanChangeCourse(ctx.Request.Context(), classID, req.StudentID, &req)
	if err != nil {
		return nil, response.NewAPIError(statusCode, "Failed to change course", err.Error())
	}

	go func(classID, userID int32) {
		btx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()

		_, err := rh.service.ChangeCourse(btx, classID, req.StudentID, &req)
		ev := event.RegistrationEvent{
			CourseID:           classID,
			RegistrationStatus: "CHANGED",
		}
		if err != nil {
			ev.RegistrationStatus = "CHANGE_FAILED"
			ev.Error = err.Error()
			fmt.Printf("Failed to change class: %v\n", err)
		} else {
			fmt.Printf("Class %d changed successfully for user %d\n", classID, userID)
		}

		ch := rh.eventBus.GetChannel(userID)
		select {
		case ch <- ev:
			// gửi thành công
		default:
			// không block nếu client không lắng nghe
		}
	}(classID, tokenClaims.UserID)

	return response.StatusResponse{
		Status:  http.StatusAccepted,
		Message: "Registration canceled in the background",
		Data:    nil,
	}, nil
}

// CreateRegistrationPeriod godoc
// @Summary Create registration period
// @Description Admin tạo đợt đăng ký mới
// @Tags registration
// @Accept json
// @Produce json
// @Param request body dto.CreateRegistrationPeriodReq true "Create registration period request"
// @Success 201 {object} response.StatusResponse "Registration period created"
// @Failure 400 {object} response.APIError "Invalid request"
// @Failure 401 {object} response.APIError "Unauthorized"
// @Failure 500 {object} response.APIError "Failed to create registration period"
// @Router /registration/period/create [post]
func (rh *RegistrationHandler) CreateRegistrationPeriod(ctx *gin.Context) (res interface{}, err error) {
	var req dto.CreateRegistrationPeriodReq
	if err := ctx.ShouldBindJSON(&req); err != nil {
		return nil, response.NewAPIError(http.StatusBadRequest, "Invalid request data", err.Error())
	}
	validation, exists := ctx.Get("validation")
	if !exists {
		return nil, response.NewAPIError(http.StatusBadRequest, "Invalid request", "Validation not found")
	}
	if apiErr := utils.ValidateStruct(req, validation.(*validator.Validate)); apiErr != nil {
		return nil, apiErr
	}

	period, err := rh.service.CreateRegistrationPeriod(ctx.Request.Context(), &req)
	if err != nil {
		return nil, response.NewAPIError(http.StatusInternalServerError, "Failed to create registration period", err.Error())
	}

	return response.StatusResponse{
		Status:  http.StatusCreated,
		Message: "Registration period created successfully",
		Data:    period,
	}, nil
}

// OpenRegistrationPeriod godoc
// @Summary Open a registration period
// @Description Admin mở đợt đăng ký (đặt is_active = true)
// @Tags registration
// @Produce json
// @Param periodID path int true "Period ID"
// @Success 200 {object} response.StatusResponse "Registration period opened"
// @Failure 400 {object} response.APIError "Invalid period ID"
// @Failure 500 {object} response.APIError "Failed to open period"
// @Router /registration/period/{periodID}/open [patch]
func (rh *RegistrationHandler) OpenRegistrationPeriod(ctx *gin.Context) (res interface{}, err error) {
    periodIDRaw := ctx.Param("periodID")
    periodIDInt64, err := strconv.ParseInt(periodIDRaw, 10, 32)
    if err != nil {
        return nil, response.NewAPIError(http.StatusBadRequest, "Invalid period ID", err.Error())
    }
    periodID := int32(periodIDInt64)

    if err := rh.service.OpenRegistrationPeriod(ctx.Request.Context(), periodID); err != nil {
        return nil, response.NewAPIError(http.StatusInternalServerError, "Failed to open registration period", err.Error())
    }

    return response.StatusResponse{
        Status:  http.StatusOK,
        Message: "Registration period opened",
        Data:    map[string]interface{}{"period_id": periodID, "is_active": true},
    }, nil
}

// CloseRegistrationPeriod godoc
// @Summary Close a registration period
// @Description Admin đóng đợt đăng ký (đặt is_active = false)
// @Tags registration
// @Produce json
// @Param periodID path int true "Period ID"
// @Success 200 {object} response.StatusResponse "Registration period closed"
// @Failure 400 {object} response.APIError "Invalid period ID"
// @Failure 500 {object} response.APIError "Failed to close period"
// @Router /registration/period/{periodID}/close [patch]
func (rh *RegistrationHandler) CloseRegistrationPeriod(ctx *gin.Context) (res interface{}, err error) {
	periodIDRaw := ctx.Param("periodID")
	periodIDInt64, err := strconv.ParseInt(periodIDRaw, 10, 32)
	if err != nil {
		return nil, response.NewAPIError(http.StatusBadRequest, "Invalid period ID", err.Error())
	}
	periodID := int32(periodIDInt64)

	if err := rh.service.CloseRegistrationPeriod(ctx.Request.Context(), periodID); err != nil {
		return nil, response.NewAPIError(http.StatusInternalServerError, "Failed to close registration period", err.Error())
	}

	return response.StatusResponse{
		Status:  http.StatusOK,
		Message: "Registration period closed",
		Data:    map[string]interface{}{"period_id": periodID, "is_active": false},
	}, nil
}

// GetRegistrationPeriodById godoc
// @Summary Get registration period by ID
// @Description Lấy thông tin đợt đăng ký theo ID
// @Tags registration
// @Produce json
// @Param periodID path int true "Period ID"
// @Success 200 {object} response.StatusResponse{data=dto.RegistrationPeriodsRes} "Registration period details"
// @Failure 400 {object} response.APIError "Invalid period ID"
// @Failure 404 {object} response.APIError "Period not found"
// @Failure 500 {object} response.APIError "Failed to get registration period"
// @Router /registration/period/{periodID} [get]
func (rh *RegistrationHandler) GetRegistrationPeriodById(ctx *gin.Context) (res interface{}, err error) {
	periodIDRaw := ctx.Param("periodID")
	periodIDInt64, err := strconv.ParseInt(periodIDRaw, 10, 32)
	if err != nil {
		return nil, response.NewAPIError(http.StatusBadRequest, "Invalid period ID", err.Error())
	}
	periodID := int32(periodIDInt64)

	period, err := rh.service.GetRegistrationPeriodById(ctx.Request.Context(), periodID)
	if err != nil {
		if strings.Contains(err.Error(), "not found") {
			return nil, response.NewAPIError(http.StatusNotFound, "Registration period not found", err.Error())
		}
		return nil, response.NewAPIError(http.StatusInternalServerError, "Failed to get registration period", err.Error())
	}

	return response.StatusResponse{
		Status:  http.StatusOK,
		Message: "Registration period fetched successfully",
		Data:    period,
	}, nil
}

// GetStudentRegisteredClassesInPeriod godoc
// @Summary Get student registered classes in a specific period
// @Description Lấy danh sách lớp học mà sinh viên đã đăng ký trong một đợt cụ thể
// @Tags registration
// @Produce json
// @Param studentID path int true "Student ID"
// @Param periodID path int true "Period ID"
// @Success 200 {object} response.StatusResponse{data=[]dto.DetailedClassInfo} "List of registered classes with detailed information"
// @Failure 400 {object} response.APIError "Invalid student ID or period ID"
// @Failure 500 {object} response.APIError "Failed to get registered classes"
// @Router /registration/student/{studentID}/period/{periodID}/classes [get]
func (rh *RegistrationHandler) GetStudentRegisteredClassesInPeriod(ctx *gin.Context) (res interface{}, err error) {
	studentID := ctx.Param("studentID")

	periodIDRaw := ctx.Param("periodID")
	periodIDInt64, err := strconv.ParseInt(periodIDRaw, 10, 32)
	if err != nil {
		return nil, response.NewAPIError(http.StatusBadRequest, "Invalid period ID", err.Error())
	}
	periodID := int32(periodIDInt64)

	classes, err := rh.service.GetStudentRegisteredClassesInPeriod(ctx.Request.Context(), studentID, periodID)
	if err != nil {
		return nil, response.NewAPIError(http.StatusInternalServerError, "Failed to get registered classes", err.Error())
	}

	return response.StatusResponse{
		Status:  http.StatusOK,
		Message: "Student registered classes fetched successfully",
		Data:    classes,
	}, nil
}

// CreateSemester godoc
// @Summary Create semester
// @Description Admin tạo học kỳ mới
// @Tags semester
// @Accept json
// @Produce json
// @Param request body dto.CreateSemesterReq true "Create semester request"
// @Success 201 {object} response.StatusResponse "Semester created"
// @Failure 400 {object} response.APIError "Invalid request"
// @Failure 401 {object} response.APIError "Unauthorized"
// @Failure 500 {object} response.APIError "Failed to create semester"
// @Router /registration/semester/create [post]
func (rh *RegistrationHandler) CreateSemester(ctx *gin.Context) (res interface{}, err error) {
	var req dto.CreateSemesterReq
	if err := ctx.ShouldBindJSON(&req); err != nil {
		return nil, response.NewAPIError(http.StatusBadRequest, "Invalid request data", err.Error())
	}
	validation, exists := ctx.Get("validation")
	if !exists {
		return nil, response.NewAPIError(http.StatusBadRequest, "Invalid request", "Validation not found")
	}
	if apiErr := utils.ValidateStruct(req, validation.(*validator.Validate)); apiErr != nil {
		return nil, apiErr
	}

	semester, err := rh.service.CreateSemester(ctx.Request.Context(), &req)
	if err != nil {
		return nil, response.NewAPIError(http.StatusInternalServerError, "Failed to create semester", err.Error())
	}

	return response.StatusResponse{
		Status:  http.StatusCreated,
		Message: "Semester created successfully",
		Data:    semester,
	}, nil
}

func NewRegistrationHandler(
	service service.RegistrationService,
	cookieManager *auth.CookieManager,
	tokenManager *auth.TokenManager,
	eventBus event.EventBus,
) *RegistrationHandler {
	return &RegistrationHandler{
		service:       service,
		cookieManager: cookieManager,
		tokenManager:  tokenManager,
		eventBus:      eventBus,
	}
}

// GetService returns the service for demo purposes
func (rh *RegistrationHandler) GetService() service.RegistrationService {
	return rh.service
}
