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
	"go.uber.org/zap"

	"gitlab.com/dacn9315724/course-registration-ddd/backend/registration-service/internal/registration/application/event"
	"gitlab.com/dacn9315724/course-registration-ddd/backend/registration-service/internal/registration/application/usecase/registration"
	"gitlab.com/dacn9315724/course-registration-ddd/backend/registration-service/internal/registration/controller/dto"
	"gitlab.com/dacn9315724/course-registration-ddd/backend/registration-service/pkg/response"
	"gitlab.com/dacn9315724/course-registration-ddd/backend/registration-service/utils"
	"gitlab.com/dacn9315724/course-registration-ddd/backend/registration-service/utils/auth"
)

// RegistrationHandler xử lý HTTP requests liên quan đến registration
type RegistrationHandler struct {
	enrollmentUsecase *registration.EnrollmentUsecase
	checkUserRegisteredClassUsecase *registration.CheckUserRegisteredClassUsecase
	getClassEnrollmentCountsUsecase *registration.GetClassEnrollmentCountsUsecase
	getDetailedRegisteredClassesUsecase *registration.GetDetailedRegisteredClassesUsecase
	getRegisteredClassIDsUsecase *registration.GetRegisteredClassIDsUsecase
	getRegistrationResultUsecase *registration.GetRegistrationResultUsecase
	getStudentRegistrationsUsecase *registration.GetStudentRegistrationsUsecase
	withdrawUsecase *registration.WithdrawUsecase
	changeClassUsecase *registration.ChangeClassUsecase
	cookieManager *auth.CookieManager         // Quản lý cookies
	tokenManager  *auth.TokenManager          // Quản lý JWT tokens
	eventBus      event.EventBus              // Gửi events tới client (real-time updates)
	logger        *zap.Logger                 // Structured logging
}

// Enroll godoc
// @Summary Enroll in a course
// @Description Đăng ký môn học (xử lý async, trả về Accepted ngay lập tức)
// @Tags registration
// @Accept json
// @Produce json
// @Param request body dto.RegisterClassReq true "Course registration request"
// @Success 202 {object} response.StatusResponse{data=dto.EnrollResponse} "Course enrolled in background"
// @Failure 400 {object} response.APIError "Invalid request data"
// @Failure 401 {object} response.APIError "Unauthorized"
// @Failure 409 {object} response.APIError "Already registered"
// @Router /registration/register [post]
func (rh *RegistrationHandler) Enroll(ctx *gin.Context) (res interface{}, err error) {
	// Lấy token từ cookie hoặc Authorization header
	// Có thể fail nếu: Cookie không tồn tại, cookie corrupt, etc.
	token, err := rh.cookieManager.GetTokenFromCookie(ctx)
	if err != nil {
		// Fallback to Authorization header (Bearer token)
		authHeader := ctx.GetHeader("Authorization")
		if len(authHeader) > 7 && authHeader[:7] == "Bearer " {
			token = authHeader[7:]
		} else {
			return nil, response.NewUnauthorizedError("missing token")
		}
	}
	
	// Parse JWT token để lấy claims (user info)
	// Extract: UserID, email, roles, exp, iat, etc.
	tokenClaims, err := rh.tokenManager.ParseJwtTokenSubject(token)
	if err != nil {
		return nil, response.NewUnauthorizedError("invalid token")
	}

	var req dto.RegisterClassReq
	// Parse JSON request body vào struct
	if err := ctx.ShouldBindJSON(&req); err != nil {
		return nil, response.NewValidationError(err.Error())
	}
	
	// Validate struct field theo rules (e.g., ClassID > 0, StudentID not empty)
	validation, exists := ctx.Get("validation")
	if exists {
		if apiErr := utils.ValidateStruct(req, validation.(*validator.Validate)); apiErr != nil {
			return nil, apiErr
		}
	}

	// PRE-CHECK: Verify student is not already registered for this class
	// This must happen synchronously in the handler so we can return error immediately
	if status, err := rh.checkUserRegisteredClassUsecase.Execute(ctx, req.ClassId, req.StudentId); err != nil || status != http.StatusOK {
		return nil, response.NewConflictError(fmt.Sprintf("student %s already registered class %d", req.StudentId, req.ClassId))
	}

	go func(courseID int32, userID int32) {
		// Background processing context
		// Timeout: 10 giây (để prevent hang/zombie goroutines)
		btx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()

		// Tạo event template (sẽ update status sau)
		ev := event.RegistrationEvent{
			CourseID:           courseID,
			RegistrationStatus: "ENROLLED", // Default: success
		}
		
		// Gọi service layer - xử lý 3 phases (Phase 1-3)
		// Nếu fail ở bất kì phase nào → set error status
		err := rh.enrollmentUsecase.Execute(btx, &req)
		if err != nil {
			ev.RegistrationStatus = "ENROLL_FAILED"
			ev.Error = err.Error()
		}
		
		// Gửi event qua EventBus tới client
		// EventBus maintain channel cho mỗi user
		ch := rh.eventBus.GetChannel(userID)
		select {
		case ch <- ev:
			// Event sent successfully
		default:
			// Channel full hoặc client không listening
			// Non-blocking: ignore, không error
		}
	}(req.CourseId, tokenClaims.UserID)

	// Update: EventBus sẽ gửi RegistrationEvent khi xử lý xong
	
	return response.NewAcceptedResponse(dto.EnrollResponse{
		Status:   "started",           // Processing started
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

	statusCode, err := rh.checkUserRegisteredClassUsecase.Execute(ctx.Request.Context(), classID, req.StudentID)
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
		err := rh.withdrawUsecase.Execute(btx, classID, req.StudentID)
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

// StreamStatus godoc
// @Summary Stream registration status updates
// @Description SSE stream gửi thông báo khi có thay đổi trạng thái đăng ký
// @Tags registration
// @Produce text/event-stream
// @Success 200 {string} string "stream of registration events"
// @Failure 401 {string} string "Unauthorized"
// @Router /registration/events [get]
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

	userID := tokenClaims.UserID
	ch := rh.eventBus.GetChannel(userID)
	defer func() {
		// 5.1 Cleanup: Phát hiện kết nối bị đóng, unsubscribe để giải phóng bộ nhớ
		rh.eventBus.RemoveChannel(userID)
	}()

	w := ctx.Writer
	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("Connection", "keep-alive")
	w.Header().Set("X-Accel-Buffering", "no") // Disable buffering for proxies
	flusher, _ := w.(http.Flusher)

	// 5.2 Timeout: 30 phút max để tránh zombie connection
	timeout := time.NewTimer(30 * time.Minute)
	defer timeout.Stop()

	// Heartbeat mỗi 30 giây để giữ kết nối sống
	heartbeat := time.NewTicker(30 * time.Second)
	defer heartbeat.Stop()

	for {
		select {
		// 5.1 Disconnection: Phát hiện kết nối bị đóng từ client
		case <-ctx.Request.Context().Done():
			// Log disconnection
			rh.logger.Info("SSE connection closed by client",
				zap.Int32("user_id", userID),
			)
			return

		// 5.2 Timeout: Kết nối quá lâu không có hoạt động
		case <-timeout.C:
			rh.logger.Info("SSE connection timeout after 30 minutes",
				zap.Int32("user_id", userID),
			)
			// Send timeout event before closing
			_, _ = fmt.Fprintf(w, "event: timeout\ndata: {\"error\": \"SSE connection timeout after 30 minutes, please reconnect\"}\n\n")
			flusher.Flush()
			return

		// Heartbeat: Giữ kết nối sống và phát hiện disconnection
		case <-heartbeat.C:
			// Send heartbeat comment to keep connection alive
			_, _ = fmt.Fprintf(w, ": heartbeat\n\n")
			flusher.Flush()

		// Event from EventBus
		case event := <-ch:
			// Reset timeout when event arrives
			timeout.Reset(30 * time.Minute)
			
			data, _ := json.Marshal(event)
			_, _ = fmt.Fprintf(w, "event: registration\ndata: %s\n\n", data)
			flusher.Flush()
			
			// Don't close connection after event - allow continuous streaming
			// This enables multiple events to be sent to the same client
		}
	}
}

// ChangeClass godoc
// @Summary Change registered class 
// @Description Đổi môn học đã đăng ký
// @Tags registration
// @Accept json
// @Produce json
// @Param courseID path int true "Current Course ID"
// @Param request body dto.ChangeClassReq true "Change course request"
// @Success 202 {object} response.StatusResponse "Change course in background"
// @Failure 400 {object} response.APIError "Invalid request data"
// @Failure 401 {object} response.APIError "Unauthorized"
// @Failure 404 {object} response.APIError "Course not found"
// @Failure 500 {object} response.APIError "Failed to change course"
// @Router /registration/{courseID} [patch]
func (rh *RegistrationHandler) ChangeClass(ctx *gin.Context) (res interface{}, err error) {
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
		return nil, response.NewValidationError("classID must be integer")
	}
	classID := int32(classIDInt32)

	var req dto.ChangeClassReq
	if err := ctx.ShouldBindJSON(&req); err != nil {
		return nil, response.NewValidationError(err.Error())
	}
	validation, exists := ctx.Get("validation")
	if exists {
		if apiErr := utils.ValidateStruct(req, validation.(*validator.Validate)); apiErr != nil {
			return nil, apiErr
		}
	}

	go func(classID, userID int32) {
		btx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()

		ev := event.RegistrationEvent{
			CourseID:           classID,
			RegistrationStatus: "CHANGED",
		}
		err := rh.changeClassUsecase.Execute(btx, classID, req.StudentID, &req)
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
		"new_class_id": req.NewClassID,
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

	classes, err := rh.getDetailedRegisteredClassesUsecase.Execute(ctx.Request.Context(), studentID, periodID)
	if err != nil {
		return nil, response.AsAPIError(err)
	}

	return classes, nil
}

func NewRegistrationHandler(
	enrollmentUsecase *registration.EnrollmentUsecase,
	checkUserRegisteredClassUsecase *registration.CheckUserRegisteredClassUsecase,
	getClassEnrollmentCountsUsecase *registration.GetClassEnrollmentCountsUsecase,
	getDetailedRegisteredClassesUsecase *registration.GetDetailedRegisteredClassesUsecase,
	getRegisteredClassIDsUsecase *registration.GetRegisteredClassIDsUsecase,
	getRegistrationResultUsecase *registration.GetRegistrationResultUsecase,
	getStudentRegistrationsUsecase *registration.GetStudentRegistrationsUsecase,
	withdrawUsecase *registration.WithdrawUsecase,
	changeClassUsecase *registration.ChangeClassUsecase,
	cookieManager *auth.CookieManager,
	tokenManager *auth.TokenManager,
	eventBus event.EventBus,
	logger *zap.Logger,
) *RegistrationHandler {
	return &RegistrationHandler{
		enrollmentUsecase: enrollmentUsecase,
		checkUserRegisteredClassUsecase: checkUserRegisteredClassUsecase,
		getClassEnrollmentCountsUsecase: getClassEnrollmentCountsUsecase,
		getDetailedRegisteredClassesUsecase: getDetailedRegisteredClassesUsecase,
		getRegisteredClassIDsUsecase: getRegisteredClassIDsUsecase,
		getRegistrationResultUsecase: getRegistrationResultUsecase,
		getStudentRegistrationsUsecase: getStudentRegistrationsUsecase,
		withdrawUsecase: withdrawUsecase,
		changeClassUsecase: changeClassUsecase,
		cookieManager: cookieManager,
		tokenManager:  tokenManager,
		eventBus:      eventBus,
		logger:        logger,
	}
}