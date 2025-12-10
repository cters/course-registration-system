package http

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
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

// Enroll godoc
// @Summary Enroll in a course
// @Description Đăng ký môn học (xử lý async, trả về Accepted)
// @Tags registration
// @Accept json
// @Produce json
// @Param request body dto.RegisterCourseReq true "Course registration request"
// @Success 202 {object} response.StatusResponse{data=dto.EnrollResponse} "Course enrolled in background"
// @Failure 400 {object} response.APIError "Invalid request data"
// @Failure 401 {object} response.APIError "Unauthorized"
// @Failure 500 {object} response.APIError "Failed to enroll course"
// @Router /registration/register [post]
func (rh *RegistrationHandler) Enroll(ctx *gin.Context) (res interface{}, err error) {
	token, err := rh.cookieManager.GetTokenFromCookie(ctx)
	if err != nil {
		return nil, response.NewUnauthorizedError("missing token")
	}
	tokenClaims, err := rh.tokenManager.ParseJwtTokenSubject(token)
	if err != nil {
		return nil, response.NewUnauthorizedError("invalid token")
	}

	var req dto.RegisterCourseReq
	if err := ctx.ShouldBindJSON(&req); err != nil {
		return nil, response.NewValidationError(err.Error())
	}
	validation, exists := ctx.Get("validation")
	if exists {
		if apiErr := utils.ValidateStruct(req, validation.(*validator.Validate)); apiErr != nil {
			return nil, apiErr
		}
	}

	code, err := rh.service.CheckUserRegisteredCourse(ctx.Request.Context(), req.CourseId, req.StudentId)
	if err != nil {
		return nil, response.NewAPIError(code, response.ErrConflict, "already registered", err.Error())
	}

	go func(courseID int32, userID int32) {
		btx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()

		ev := event.RegistrationEvent{
			CourseID:           courseID,
			RegistrationStatus: "ENROLLED",
		}
		err := rh.service.Enroll(btx, &req)
		if err != nil {
			ev.RegistrationStatus = "ENROLL_FAILED"
			ev.Error = err.Error()
		}
		ch := rh.eventBus.GetChannel(userID)
		select {
		case ch <- ev:
			// Successfully sent event
		default:
			// Do not block if client is not listening
		}
	}(req.CourseId, tokenClaims.UserID)

	return response.NewAcceptedResponse(dto.EnrollResponse{
		Status:   "started",
		ClassID:  req.ClassId,
		CourseID: req.CourseId,
	}), nil
}

// Withdraw godoc
// @Summary Withdraw from a course
// @Description Hủy đăng ký một môn học
// @Tags registration
// @Produce json
// @Param classID path int true "Class ID"
// @Param body body dto.WithdrawCourseReq true "Withdraw Request"
// @Success 202 {object} response.StatusResponse{data=dto.WithdrawResponse} "Withdraw in background"
// @Failure 400 {object} response.APIError "Invalid course ID"
// @Failure 401 {object} response.APIError "Unauthorized"
// @Failure 404 {object} response.APIError "Course not found"
// @Failure 500 {object} response.APIError "Failed to withdraw course"
// @Router /registration/{classID} [delete]
func (rh *RegistrationHandler) Withdraw(ctx *gin.Context) (res interface{}, err error) {
	token, err := rh.cookieManager.GetTokenFromCookie(ctx)
	if err != nil {
		return nil, response.NewUnauthorizedError("missing token")
	}
	tokenClaims, err := rh.tokenManager.ParseJwtTokenSubject(token)
	if err != nil {
		return nil, response.NewUnauthorizedError("invalid token")
	}

	classIDRaw := ctx.Param("classID")
	classIDInt64, err := strconv.ParseInt(classIDRaw, 10, 32)
	if err != nil {
		return nil, response.NewValidationError("classID must be integer")
	}
	classID := int32(classIDInt64)

	var req dto.WithdrawCourseReq
	if err := ctx.ShouldBindJSON(&req); err != nil {
		return nil, response.NewValidationError(err.Error())
	}

	statusCode, err := rh.service.CheckUserRegisteredCourse(ctx.Request.Context(), classID, req.StudentID)
	if err == nil {
		return nil, response.NewAPIError(http.StatusNotFound, response.ErrResourceNotFound, "user not registered for this class",
			map[string]any{"class_id": classID, "student_id": req.StudentID})
	} else if statusCode != http.StatusConflict {
		return nil, response.NewAPIError(statusCode, response.ErrInternalServer, "check registration failed", err.Error())
	}

	go func(classID, userID int32) {
		btx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()

		ev := event.RegistrationEvent{
			CourseID:           classID,
			RegistrationStatus: "WITHDRAWN",
		}
		err := rh.service.Withdraw(btx, classID, req.StudentID)
		if err != nil {
			ev.RegistrationStatus = "WITHDRAW_FAILED"
			ev.Error = err.Error()
			// fmt.Printf("Failed to withdraw class: %v\n", err)
		}
		ch := rh.eventBus.GetChannel(userID)
		select {
		case ch <- ev:
			// gửi thành công
		default:
			// không block nếu client không lắng nghe
		}
	}(classID, tokenClaims.UserID)

	// return dto.WithdrawResponse{
	// 	Status:   "started",
	// 	ClassID:  classID,
	// }, nil

	return response.NewAcceptedResponse(
		dto.WithdrawResponse{
			Status:  "started",
			ClassID: classID,
		},
	), nil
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

	// fmt.Printf("Streaming status for student ID: %d\n", tokenClaims.UserID)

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
			_, _ = fmt.Fprintf(w, "event: registration\ndata: %s\n\n", data)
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
		return nil, response.NewUnauthorizedError("missing token")
	}
	tokenClaims, err := rh.tokenManager.ParseJwtTokenSubject(token)
	if err != nil {
		return nil, response.NewUnauthorizedError("invalid token")
	}

	classIDRaw := ctx.Param("classID")
	classIDInt32, err := strconv.ParseInt(classIDRaw, 10, 32)
	if err != nil {
		return nil, response.NewValidationError("courseID must be integer")
	}
	classID := int32(classIDInt32)

	var req dto.ChangeCourseReq
	if err := ctx.ShouldBindJSON(&req); err != nil {
		return nil, response.NewValidationError(err.Error())
	}
	validation, exists := ctx.Get("validation")
	if exists {
		if apiErr := utils.ValidateStruct(req, validation.(*validator.Validate)); apiErr != nil {
			return nil, apiErr
		}
	}

	err = rh.service.CheckCanChangeCourse(ctx.Request.Context(), classID, req.StudentID, &req)
	if err != nil {
		return nil, err
	}

	go func(classID, userID int32) {
		btx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()

		ev := event.RegistrationEvent{
			CourseID:           classID,
			RegistrationStatus: "CHANGED",
		}
		err := rh.service.ChangeCourse(btx, classID, req.StudentID, &req)
		if err != nil {
			ev.RegistrationStatus = "CHANGE_FAILED"
			ev.Error = err.Error()
			// fmt.Printf("Failed to change class: %v\n", err)
		}

		ch := rh.eventBus.GetChannel(userID)
		select {
		case ch <- ev:
			// gửi thành công
		default:
			// không block nếu client không lắng nghe
		}
	}(classID, tokenClaims.UserID)

	return map[string]any{
		"status":        "started",
		"class_id":      classID,
		"new_course_id": req.NewCourseID,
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
	if studentID == "" {
		return nil, response.NewValidationError(map[string]string{"student_id": "required"})
	}

	periodIDRaw := ctx.Param("periodID")
	periodIDInt64, err := strconv.ParseInt(periodIDRaw, 10, 32)
	if err != nil {
		return nil, response.NewValidationError("periodID must be integer")
	}
	periodID := int32(periodIDInt64)

	classes, err := rh.service.GetStudentRegisteredClassesInPeriod(ctx.Request.Context(), studentID, periodID)
	if err != nil {
		return nil, response.AsAPIError(err)
	}

	return classes, nil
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
