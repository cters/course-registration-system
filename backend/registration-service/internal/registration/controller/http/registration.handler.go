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

	statusCode, err := rh.service.CheckUserRegisteredCourse(ctx.Request.Context(), req.CourseId, int32(tokenClaims.UserID))
	if err != nil {
		return nil, response.NewAPIError(statusCode, "Failed to enroll course", err.Error())
	}

	go func(courseID int32, userID int32) {
		btx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()

		_, err := rh.service.Enroll(btx, userID, &req)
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

	courseIDRaw := ctx.Param("courseID")
	courseIDInt64, err := strconv.ParseInt(courseIDRaw, 10, 32)
	if err != nil {
		return nil, response.NewAPIError(http.StatusBadRequest, "Invalid course ID", err.Error())
	}
	courseID := int32(courseIDInt64)

	statusCode, err := rh.service.CheckUserRegisteredCourse(ctx.Request.Context(), courseID, tokenClaims.UserID)
	if err != nil && statusCode != http.StatusConflict {
		return nil, response.NewAPIError(http.StatusNotFound, "Failed to change course", err.Error())
	}
	if statusCode == http.StatusAccepted {
		return nil, response.NewAPIError(http.StatusConflict, "User not registered for this course", "")
	}

	go func(courseID, userID int32) {
		btx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()

		_, err := rh.service.Withdraw(btx, courseID, userID)
		ev := event.RegistrationEvent{
			CourseID:           courseID,
			RegistrationStatus: "WITHDRAWN",
		}
		if err != nil {
			ev.RegistrationStatus = "WITHDRAW_FAILED"
			ev.Error = err.Error()
			fmt.Printf("Failed to withdraw course: %v\n", err)
		} else {
			fmt.Printf("Course %d withdrawn successfully for user %d\n", courseID, userID)
		}

		ch := rh.eventBus.GetChannel(userID)
		select {
		case ch <- ev:
			// gửi thành công
		default:
			// không block nếu client không lắng nghe
		}
	}(courseID, tokenClaims.UserID)

	return response.StatusResponse{
		Status:  http.StatusAccepted,
		Message: "Registration canceled in the background",
		Data:    nil,
	}, nil
}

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

	courseIDRaw := ctx.Param("courseID")
	courseIDInt64, err := strconv.ParseInt(courseIDRaw, 10, 64)
	if err != nil {
		return nil, response.NewAPIError(http.StatusBadRequest, "Invalid course ID", err.Error())
	}
	courseID := int32(courseIDInt64)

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

	statusCode, err := rh.service.CheckCanChangeCourse(ctx.Request.Context(), courseID, tokenClaims.UserID, &req)
	if err != nil {
		return nil, response.NewAPIError(statusCode, "Failed to change course", err.Error())
	}

	go func(courseID, userID int32) {
		btx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()

		_, err := rh.service.ChangeCourse(btx, courseID, userID, &req)
		ev := event.RegistrationEvent{
			CourseID:           courseID,
			RegistrationStatus: "CHANGED",
		}
		if err != nil {
			ev.RegistrationStatus = "CHANGE_FAILED"
			ev.Error = err.Error()
			fmt.Printf("Failed to change course: %v\n", err)
		} else {
			fmt.Printf("Course %d changed successfully for user %d\n", courseID, userID)
		}

		ch := rh.eventBus.GetChannel(userID)
		select {
		case ch <- ev:
			// gửi thành công
		default:
			// không block nếu client không lắng nghe
		}
	}(courseID, tokenClaims.UserID)

	return response.StatusResponse{
		Status:  http.StatusAccepted,
		Message: "Registration canceled in the background",
		Data:    nil,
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
