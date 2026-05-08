package http

import (
	"context"
	"fmt"
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/redis/go-redis/v9"
	"go.uber.org/zap"

	"gitlab.com/dacn9315724/course-registration-ddd/backend/registration-service/internal/registration/infrastructure/serialization"

	"gitlab.com/dacn9315724/course-registration-ddd/backend/registration-service/internal/registration/application/event"
	"gitlab.com/dacn9315724/course-registration-ddd/backend/registration-service/internal/registration/application/usecase/registration"
	"gitlab.com/dacn9315724/course-registration-ddd/backend/registration-service/internal/registration/controller/dto"
	"gitlab.com/dacn9315724/course-registration-ddd/backend/registration-service/internal/registration/domain/service"
	setting "gitlab.com/dacn9315724/course-registration-ddd/backend/registration-service/pkg"
	"gitlab.com/dacn9315724/course-registration-ddd/backend/registration-service/pkg/response"
	"gitlab.com/dacn9315724/course-registration-ddd/backend/registration-service/utils"
	"gitlab.com/dacn9315724/course-registration-ddd/backend/registration-service/utils/auth"
)

const (
	enrollLockTTL                 = 15 * time.Second
	defaultEnrollQueueSize        = 12000
	defaultEnrollWorkerCount      = 64
	defaultEnrollQueueWaitTTL     = 1 * time.Second
	defaultEnrollWorkerTotalTTL   = 45 * time.Second
	defaultEnrollLockReleaseTTL   = 2 * time.Second
	defaultEnrollSetCacheWriteTTL = 2 * time.Second
	defaultEnrollOverflowSlots    = 24
)

type enrollJob struct {
	req     dto.RegisterClassReq
	userID  int32
	lockKey string
}

// RegistrationHandler xử lý HTTP requests liên quan đến registration
type RegistrationHandler struct {
	enrollmentUsecase                   *registration.EnrollmentUsecase
	checkUserRegisteredClassUsecase     *registration.CheckUserRegisteredClassUsecase
	getClassEnrollmentCountsUsecase     *registration.GetClassEnrollmentCountsUsecase
	getDetailedRegisteredClassesUsecase *registration.GetDetailedRegisteredClassesUsecase
	getRegisteredClassIDsUsecase        *registration.GetRegisteredClassIDsUsecase
	getRegistrationResultUsecase        *registration.GetRegistrationResultUsecase
	getStudentRegistrationsUsecase      *registration.GetStudentRegistrationsUsecase
	withdrawUsecase                     *registration.WithdrawUsecase
	changeClassUsecase                  *registration.ChangeClassUsecase
	cookieManager                       *auth.CookieManager  // Quản lý cookies
	tokenManager                        *auth.TokenManager   // Quản lý JWT tokens
	eventBus                            event.EventBus       // Gửi events tới client (real-time updates)
	redisClient                         *redis.Client        // Redis client for SETNX gatekeeper
	cacheService                        service.CacheService // For enrolled-set operations (Layer 1)
	logger                              *zap.Logger          // Structured logging
	enrollQueue                         chan enrollJob
	enrollOverflowSem                   chan struct{}
	enrollQueueWaitTTL                  time.Duration
	enrollWorkerTotalTTL                time.Duration
	enrollLockReleaseTTL                time.Duration
	enrollSetCacheWriteTTL              time.Duration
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
	if apiErr := utils.ValidateStruct(req); apiErr != nil {
		return nil, apiErr
	}

	// ════ TWO-LAYER REDIS GATEKEEPER ═══════════════════════════════════
	// Layer 1 — Enrolled Set (SISMEMBER): reject if already enrolled
	// Layer 2 — Double-click Lock (SETNX): reject concurrent duplicate requests
	// Both are in-memory Redis ops (~0.1ms each), no DB I/O on hot path.

	// ── Layer 1: Check enrolled set (SISMEMBER) ────────────────────
	enrolled, err := rh.cacheService.IsEnrolled(ctx, req.StudentId, req.PeriodId, req.ClassId)
	if err != nil {
		rh.logger.Error("Redis SISMEMBER failed, skipping enrolled check",
			zap.String("student_id", req.StudentId), zap.Error(err))
		// Graceful degradation: Redis down → skip, DB unique constraint is safeguard
	} else if enrolled {
		return nil, response.NewConflictError(
			fmt.Sprintf("student %s already registered class %d", req.StudentId, req.ClassId))
	}

	// ── Layer 2: Double-click lock (SETNX) ───────────────────────
	lockKey := fmt.Sprintf("enroll_lock:%s:%d", req.StudentId, req.ClassId)
	ok, err := rh.redisClient.SetNX(ctx, lockKey, 1, enrollLockTTL).Result()
	if err != nil {
		rh.logger.Error("Redis SETNX failed, falling back to allow",
			zap.String("key", lockKey), zap.Error(err))
	} else if !ok {
		return nil, response.NewConflictError(
			fmt.Sprintf("student %s is already registering class %d", req.StudentId, req.ClassId))
	}

	job := enrollJob{
		req:     req,
		userID:  tokenClaims.UserID,
		lockKey: lockKey,
	}

	enqueueCtx, cancelEnqueue := context.WithTimeout(ctx.Request.Context(), rh.enrollQueueWaitTTL)
	defer cancelEnqueue()

	select {
	case rh.enrollQueue <- job:
		// queued successfully
	case <-enqueueCtx.Done():
		if rh.tryStartOverflow(job) {
			return response.NewAcceptedResponse(dto.EnrollResponse{
				Status:   "started",
				ClassID:  req.ClassId,
				CourseID: req.CourseId,
			}), nil
		}

		rh.logger.Debug("Enrollment queue saturated, rejecting request",
			zap.String("student_id", req.StudentId),
			zap.Int32("class_id", req.ClassId),
			zap.Int("queue_len", len(rh.enrollQueue)),
			zap.Int("queue_cap", cap(rh.enrollQueue)),
			zap.Int("overflow_inflight", len(rh.enrollOverflowSem)),
			zap.Int("overflow_cap", cap(rh.enrollOverflowSem)),
			zap.Duration("queue_wait_timeout", rh.enrollQueueWaitTTL),
			zap.Error(enqueueCtx.Err()),
		)
		if unlockErr := rh.releaseEnrollLock(lockKey); unlockErr != nil {
			rh.logger.Warn("Failed to release enroll lock after queue reject",
				zap.String("key", lockKey),
				zap.Error(unlockErr),
			)
		}
		return nil, response.NewServiceUnavailableError("Registration queue is overloaded. Please retry shortly.")
	}

	// Update: EventBus sẽ gửi RegistrationEvent khi xử lý xong

	return response.NewAcceptedResponse(dto.EnrollResponse{
		Status:   "started", // Processing started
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
			if apiErr, ok := err.(*response.APIError); ok {
				rh.logger.Info("Withdraw failed",
					zap.Int32("class_id", classID),
					zap.Int("status_code", apiErr.StatusCode),
					zap.String("error_code", apiErr.Code),
					zap.Any("details", apiErr.Details),
				)
			} else {
				rh.logger.Info("Withdraw failed",
					zap.Int32("class_id", classID),
					zap.Error(err),
				)
			}
			ev.RegistrationStatus = "WITHDRAW_FAILED"
			ev.Error = err.Error()
		}
		rh.eventBus.Publish(userID, ev)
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
		// Fallback to Authorization header (Bearer token)
		authHeader := ctx.GetHeader("Authorization")
		if len(authHeader) > 7 && authHeader[:7] == "Bearer " {
			token = authHeader[7:]
		} else {
			ctx.Status(http.StatusUnauthorized)
			return
		}
	}
	tokenClaims, err := rh.tokenManager.ParseJwtTokenSubject(token)
	if err != nil {
		ctx.Status(http.StatusUnauthorized)
		return
	}

	userID := tokenClaims.UserID
	sub := rh.eventBus.Subscribe(userID)
	defer rh.eventBus.Unsubscribe(userID, sub.ID)

	w := ctx.Writer
	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("Connection", "keep-alive")
	w.Header().Set("X-Accel-Buffering", "no") // Disable buffering for proxies
	flusher, ok := w.(http.Flusher)
	if !ok {
		ctx.Status(http.StatusInternalServerError)
		return
	}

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

		// Event from EventBus (fan-out: mỗi tab có channel riêng)
		case event := <-sub.Events:
			if !ok {
				// Channel closed (unsubscribed from another path)
				return
			}
			// Reset timeout when event arrives (stop before reset to avoid race per Go timer docs)
			if !timeout.Stop() {
				select {
				case <-timeout.C:
				default:
				}
			}
			timeout.Reset(30 * time.Minute)

			data, _ := serialization.JSON.Marshal(event)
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
	if apiErr := utils.ValidateStruct(req); apiErr != nil {
		return nil, apiErr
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
			if apiErr, ok := err.(*response.APIError); ok {
				rh.logger.Info("Change class failed",
					zap.Int32("class_id", classID),
					zap.Int("status_code", apiErr.StatusCode),
					zap.String("error_code", apiErr.Code),
					zap.Any("details", apiErr.Details),
				)
			} else {
				rh.logger.Info("Change class failed",
					zap.Int32("class_id", classID),
					zap.Error(err),
				)
			}
			ev.RegistrationStatus = "CHANGE_FAILED"
			ev.Error = err.Error()
		}

		rh.eventBus.Publish(userID, ev)
	}(classID, tokenClaims.UserID)

	return map[string]any{
		"status":       "started",
		"class_id":     classID,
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

func (rh *RegistrationHandler) startEnrollWorkers(workerCount int) {
	for i := 0; i < workerCount; i++ {
		go rh.runEnrollWorker(i)
	}

	rh.logger.Info("Enrollment worker pool started",
		zap.Int("workers", workerCount),
		zap.Int("queue_size", cap(rh.enrollQueue)),
	)
}

func (rh *RegistrationHandler) runEnrollWorker(workerID int) {
	for job := range rh.enrollQueue {
		rh.processEnrollJob(workerID, job)
	}
}

func (rh *RegistrationHandler) processEnrollJob(workerID int, job enrollJob) {
	btx, cancel := context.WithTimeout(context.Background(), rh.enrollWorkerTotalTTL)
	defer cancel()

	req := job.req
	ev := event.RegistrationEvent{
		CourseID:           req.CourseId,
		RegistrationStatus: "ENROLLED",
	}

	defer func() {
		if unlockErr := rh.releaseEnrollLock(job.lockKey); unlockErr != nil {
			rh.logger.Warn("Failed to release enroll lock",
				zap.String("key", job.lockKey),
				zap.Int("worker_id", workerID),
				zap.Error(unlockErr),
			)
		}
		rh.eventBus.Publish(job.userID, ev)
	}()

	if err := rh.enrollmentUsecase.Execute(btx, &req); err != nil {
		if apiErr, ok := err.(*response.APIError); ok {
			rh.logger.Info("Enrollment failed",
				zap.Int("worker_id", workerID),
				zap.String("student_id", req.StudentId),
				zap.Int32("class_id", req.ClassId),
				zap.Int32("course_id", req.CourseId),
				zap.Int("status_code", apiErr.StatusCode),
				zap.String("error_code", apiErr.Code),
				zap.Any("details", apiErr.Details),
			)
		} else {
			rh.logger.Info("Enrollment failed",
				zap.Int("worker_id", workerID),
				zap.String("student_id", req.StudentId),
				zap.Int32("class_id", req.ClassId),
				zap.Int32("course_id", req.CourseId),
				zap.Error(err),
			)
		}
		ev.RegistrationStatus = "ENROLL_FAILED"
		ev.Error = err.Error()
		return
	}

	addCtx, addCancel := context.WithTimeout(context.Background(), rh.enrollSetCacheWriteTTL)
	defer addCancel()
	if addErr := rh.cacheService.AddEnrolled(addCtx, req.StudentId, req.PeriodId, req.ClassId); addErr != nil {
		rh.logger.Warn("Failed to SADD enrolled set",
			zap.String("student_id", req.StudentId),
			zap.Int32("class_id", req.ClassId),
			zap.Int("worker_id", workerID),
			zap.Error(addErr),
		)
	}
}

func (rh *RegistrationHandler) tryStartOverflow(job enrollJob) bool {
	if rh.enrollOverflowSem == nil {
		return false
	}

	select {
	case rh.enrollOverflowSem <- struct{}{}:
		go func() {
			defer func() { <-rh.enrollOverflowSem }()
			rh.processEnrollJob(-1, job)
		}()
		return true
	default:
		return false
	}
}

func (rh *RegistrationHandler) releaseEnrollLock(lockKey string) error {
	if rh.redisClient == nil || lockKey == "" {
		return nil
	}

	releaseCtx, cancel := context.WithTimeout(context.Background(), rh.enrollLockReleaseTTL)
	defer cancel()
	return rh.redisClient.Del(releaseCtx, lockKey).Err()
}

func sanitizeIntConfig(logger *zap.Logger, key string, value int, fallback int, min int, max int) int {
	v := value
	if v <= 0 {
		v = fallback
	}

	if v < min {
		logger.Warn("Integer config below minimum, clamping",
			zap.String("key", key),
			zap.Int("value", v),
			zap.Int("min", min),
		)
		return min
	}
	if v > max {
		logger.Warn("Integer config above maximum, clamping",
			zap.String("key", key),
			zap.Int("value", v),
			zap.Int("max", max),
		)
		return max
	}

	return v
}

func sanitizeDurationConfig(logger *zap.Logger, key string, value time.Duration, fallback time.Duration, min time.Duration, max time.Duration) time.Duration {
	v := value
	if v <= 0 {
		v = fallback
	}

	if v < min {
		logger.Warn("Duration config below minimum, clamping",
			zap.String("key", key),
			zap.Duration("value", v),
			zap.Duration("min", min),
		)
		return min
	}
	if v > max {
		logger.Warn("Duration config above maximum, clamping",
			zap.String("key", key),
			zap.Duration("value", v),
			zap.Duration("max", max),
		)
		return max
	}

	return v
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
	redisClient *redis.Client,
	cacheService service.CacheService,
	logger *zap.Logger,
	config setting.Config,
) *RegistrationHandler {
	queueSize := sanitizeIntConfig(logger, "ENROLL_QUEUE_SIZE", config.EnrollQueueSize, defaultEnrollQueueSize, 1000, 100000)
	workerCount := sanitizeIntConfig(logger, "ENROLL_WORKER_COUNT", config.EnrollWorkerCount, defaultEnrollWorkerCount, 1, 512)
	queueWaitTTL := sanitizeDurationConfig(logger, "ENROLL_QUEUE_WAIT", config.EnrollQueueWait, defaultEnrollQueueWaitTTL, 50*time.Millisecond, 15*time.Second)
	workerTotalTTL := sanitizeDurationConfig(logger, "ENROLL_WORKER_TOTAL_TIMEOUT", config.EnrollWorkerTotalTimeout, defaultEnrollWorkerTotalTTL, 10*time.Second, 2*time.Minute)
	lockReleaseTTL := sanitizeDurationConfig(logger, "ENROLL_LOCK_RELEASE_TIMEOUT", config.EnrollLockReleaseTimeout, defaultEnrollLockReleaseTTL, 100*time.Millisecond, 10*time.Second)
	setCacheWriteTTL := sanitizeDurationConfig(logger, "ENROLL_SET_CACHE_WRITE_TIMEOUT", config.EnrollSetCacheWriteTimeout, defaultEnrollSetCacheWriteTTL, 100*time.Millisecond, 10*time.Second)
	overflowSlots := sanitizeIntConfig(logger, "ENROLL_OVERFLOW_SLOTS", config.EnrollOverflowSlots, defaultEnrollOverflowSlots, 0, 1024)

	var overflowSem chan struct{}
	if overflowSlots > 0 {
		overflowSem = make(chan struct{}, overflowSlots)
	}

	handler := &RegistrationHandler{
		enrollmentUsecase:                   enrollmentUsecase,
		checkUserRegisteredClassUsecase:     checkUserRegisteredClassUsecase,
		getClassEnrollmentCountsUsecase:     getClassEnrollmentCountsUsecase,
		getDetailedRegisteredClassesUsecase: getDetailedRegisteredClassesUsecase,
		getRegisteredClassIDsUsecase:        getRegisteredClassIDsUsecase,
		getRegistrationResultUsecase:        getRegistrationResultUsecase,
		getStudentRegistrationsUsecase:      getStudentRegistrationsUsecase,
		withdrawUsecase:                     withdrawUsecase,
		changeClassUsecase:                  changeClassUsecase,
		cookieManager:                       cookieManager,
		tokenManager:                        tokenManager,
		eventBus:                            eventBus,
		redisClient:                         redisClient,
		cacheService:                        cacheService,
		logger:                              logger,
		enrollQueue:                         make(chan enrollJob, queueSize),
		enrollOverflowSem:                   overflowSem,
		enrollQueueWaitTTL:                  queueWaitTTL,
		enrollWorkerTotalTTL:                workerTotalTTL,
		enrollLockReleaseTTL:                lockReleaseTTL,
		enrollSetCacheWriteTTL:              setCacheWriteTTL,
	}

	handler.startEnrollWorkers(workerCount)
	handler.logger.Info("Enrollment queue tuning applied",
		zap.Int("queue_size", queueSize),
		zap.Int("worker_count", workerCount),
		zap.Int("overflow_slots", overflowSlots),
		zap.Duration("queue_wait_timeout", queueWaitTTL),
		zap.Duration("worker_total_timeout", workerTotalTTL),
	)

	return handler
}
