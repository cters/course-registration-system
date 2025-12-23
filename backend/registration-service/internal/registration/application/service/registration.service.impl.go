package service

import (
	"context"
	"fmt"
	"net/http"
	"time"

	"github.com/redis/go-redis/v9"
	"gitlab.com/dacn9315724/course-registration-ddd/backend/registration-service/internal/registration/controller/dto"
	"gitlab.com/dacn9315724/course-registration-ddd/backend/registration-service/internal/registration/domain/entity"
	"gitlab.com/dacn9315724/course-registration-ddd/backend/registration-service/internal/registration/domain/repository"
	"gitlab.com/dacn9315724/course-registration-ddd/backend/registration-service/internal/registration/domain/service"
	"gitlab.com/dacn9315724/course-registration-ddd/backend/registration-service/internal/registration/domain/valueobject"
	infraService "gitlab.com/dacn9315724/course-registration-ddd/backend/registration-service/internal/registration/infrastructure/service"
	authproto "gitlab.com/dacn9315724/course-registration-ddd/backend/registration-service/internal/registration/proto/gen/auth"
	"gitlab.com/dacn9315724/course-registration-ddd/backend/registration-service/internal/registration/proto/gen/course"
	setting "gitlab.com/dacn9315724/course-registration-ddd/backend/registration-service/pkg"
	"gitlab.com/dacn9315724/course-registration-ddd/backend/registration-service/pkg/response"
	"go.uber.org/zap"
)

type registrationService struct {
	regisRepo         repository.RegistrationRepository
	logRepo           repository.LogRepository
	periodRepo        repository.RegistrationPeriodRepository
	config            setting.Config
	logger            *zap.Logger
	redisClient       *redis.Client
	courseClient      course.CourseServiceClient
	authClient        authproto.AuthServiceClient
	validationService service.RegistrationValidationService
	dmnService        infraService.RegistrationDMNService
}

// GetRegistrationResults implements RegistrationService.
func (r *registrationService) GetRegistrationResults(ctx context.Context, periodID int32) ([]*dto.RegistrationResult, error) {
	registrations, err := r.regisRepo.GetRegistrationResults(ctx, periodID)
	if err != nil {
		return nil, response.NewInternalServerError(fmt.Errorf("get registration results: %w", err))
	}

	out := make([]*dto.RegistrationResult, 0, len(registrations))
	for _, reg := range registrations {
		out = append(out, &dto.RegistrationResult{
			ID:               reg.RegistrationID,
			StudentID:        reg.StudentID,
			ClassID:          reg.ClassID,
			RegistrationDate: reg.RegistrationDate,
			Status:           string(reg.RegistrationStatus),
			CreatedAt:        time.Now(), // nếu DB có field thì dùng field của DB
			UpdatedAt:        time.Now(),
		})
	}
	return out, nil
}

func (r *registrationService) CheckUserRegisteredClass(ctx context.Context, classId int32, studentId string) (int, error) {
	regisFound, err := r.regisRepo.CheckUserRegisteredClass(ctx, studentId, classId)
	if err != nil {
		return http.StatusInternalServerError, response.NewInternalServerError(fmt.Errorf("check registration: %w", err))
	}
	if regisFound {
		// return http.StatusConflict, response.NewConflictError(map[string]any{
		// 	"class_id":   classId,
		// 	"student_id": studentId,
		// 	"reason":     "already registered",
		// })
		return http.StatusConflict, response.NewConflictError(fmt.Sprintf("student %s already registered class %d", studentId, classId))
	}
	return http.StatusOK, nil
}

func (r *registrationService) getClassInfo(ctx context.Context, regisReq *dto.RegisterClassReq) (*course.Class, int32, string, string, error) {
	if r.courseClient == nil {
		return nil, 0, "", "", response.NewInternalServerError(
			fmt.Errorf("course client is not initialized"))
	}

	var subjectID, subjectTitle string
	var subjectLevel int32

	// Get course info
	respCourse, err := r.courseClient.GetFullCourseInfoById(ctx, &course.GetCourseByIdRequest{
		Id: fmt.Sprintf("%d", regisReq.CourseId),
	})
	if err != nil {
		r.logger.Warn("get course info failed", zap.Error(err))
	} else if respCourse != nil && respCourse.Course != nil {
		subjectID = respCourse.Course.SubjectID
		subjectTitle = respCourse.Course.SubjectTitle
		subjectLevel = respCourse.Course.SubjectLevel
	}

	// Get class info
	respClass, err := r.courseClient.GetClassDetails(ctx, &course.GetClassDetailsRequest{
		ClassId: regisReq.ClassId,
	})
	if err != nil {
		return nil, 0, "", "", response.NewInternalServerError(
			fmt.Errorf("get class details: %w", err))
	}

	if respClass == nil || respClass.Class == nil {
		return nil, 0, "", "", response.NewNotFoundError("class details not found")
	}

	return respClass.Class, subjectLevel, subjectID, subjectTitle, nil
}

// Enroll đăng ký một sinh viên vào một lớp học.
//
// Quy trình:
//  1. Kiểm tra input không null
//  2. Kiểm tra ngày đăng ký trong khoảng thời gian cho phép (validation cơ bản)
//  3. Lấy dữ liệu từ các service bên ngoài (Auth, Course) - gRPC calls
//  4. Đánh giá quy tắc kinh doanh phức tạp bằng DMN (Decision Model)
//  5. Lưu dữ liệu vào database (transaction)
//  6. Ghi log
//
// Tham số:
//   - ctx: Context để cancel và timeout
//   - regisReq: Thông tin đăng ký (ClassId, StudentId, PeriodId, CourseId, etc.)
//
// Trả về:
//   - error: nil nếu thành công, error code khác nếu có lỗi
//
// Lưu ý:
//   - Hàm này được gọi trong goroutine (async processing)
//   - Nếu có lỗi ở PHASE 3-6, event ENROLL_FAILED được gửi tới client
//   - PHASE 5 (persistence) chỉ được thực hiện nếu tất cả validation passed
func (r *registrationService) Enroll(ctx context.Context, regisReq *dto.RegisterClassReq) error {
	// ════════════════════════════════════════════════════════════════════════
	// PHASE 1: INPUT VALIDATION - Kiểm tra dữ liệu đầu vào
	// ════════════════════════════════════════════════════════════════════════
	// Mục đích: Đảm bảo payload không null và đúng format
	// Tác động: Nếu fail → trả về lỗi ngay

	if regisReq == nil {
		return response.NewValidationError("payload are required")
	}

	// Nếu RegistrationDate không được set, sử dụng thời gian hiện tại
	// Điều này giúp log và audit track thời gian đăng ký chính xác
	if regisReq.RegistrationDate.IsZero() {
		regisReq.RegistrationDate = time.Now()
	}

	// ════════════════════════════════════════════════════════════════════════
	// PHASE 2: BASIC VALIDATIONS - Kiểm tra quy tắc cơ bản
	// ════════════════════════════════════════════════════════════════════════
	// Mục đích: Kiểm tra nhanh, không gọi external services
	// Kiểm tra: Ngày đăng ký có nằm trong khoảng thời gian đăng ký của kì học không?
	// Tác động: Nếu fail → trả về lỗi, không tiếp tục
	// Ưu điểm: Lọc ngay các request không hợp lệ trước khi gọi gRPC

	if err := r.validationService.ValidateRegistrationDateInPeriod(
		ctx, 
		regisReq.PeriodId, 
		regisReq.RegistrationDate,
	); err != nil {
		return err
	}

	// ════════════════════════════════════════════════════════════════════════
	// PHASE 3: GET EXTERNAL DATA - Lấy dữ liệu từ các service bên ngoài
	// ════════════════════════════════════════════════════════════════════════
	// Mục đích: Gọi các service khác để lấy dữ liệu cần thiết cho PHASE 4 (DMN)
	// Các gRPC calls:
	//   1. Auth Service: Thông tin enroll của sinh viên (level, type, credits, language)
	//   2. Registration Repo: Danh sách class đã đăng ký thành công
	//   3. Course Service: Kiểm tra class còn chỗ + kiểm tra xung đột lịch
	//   4. Course Service: Lấy tiên quyết học phần
	//   5. Course Service: Thông tin chi tiết các class đã đăng ký (tính total credits)
	//
	// Note: Các calls này có thể gọi song song (parallel) để tối ưu latency

	// 📞 Call 1: Lấy thông tin enrollment của sinh viên từ Auth Service
	// Dữ liệu cần thiết: academic year, student type, max credits, English certificate
	// Lỗi không thể recover → trả về lỗi internal server
		// enrollmentFacts, err := r.authClient.GetStudentEnrollmentFacts(ctx, &authproto.GetStudentEnrollmentFactsRequest{
	// 	StudentId: regisReq.StudentId,
	// })
	// if err != nil {
	// 	r.logger.Error("GetStudentEnrollmentFacts failed",
	// 		zap.String("student_id", regisReq.StudentId),
	// 		zap.Error(err),
	// 	)
	// 	return response.NewInternalServerError(fmt.Errorf("failed to get student enrollment facts: %w", err))
	// }

	// // Extract facts for later use
	// hasEnglishCertificate := enrollmentFacts.Facts.HasEnglishCertificate
	// studentAcademicYear := enrollmentFacts.Facts.AcademicYear
	// studentType := enrollmentFacts.Facts.StudentType
	// studentMaxCredits := enrollmentFacts.Facts.MaxCredits // Reserved for future use in credit validation

	registeredClassIDs, err := r.regisRepo.GetSuccessfulRegistrationsClassIdsByStudentId(
		ctx, 
		regisReq.StudentId,
	)
	if err != nil {
		return response.NewNotFoundError("failed to get student registrations")
	}

	// Get class details and snapshot subject_credits NOW (before lock)
	classResp, err := r.courseClient.GetClassFact(ctx, &course.GetClassFactRequest{
		ClassID: regisReq.ClassId,
	})
	if err != nil {
		return response.NewInternalServerError(fmt.Errorf("get class details: %w", err))
	}

	if classResp == nil {
		return response.NewNotFoundError("class details not found")
	}

	subjectCredits := int32(classResp.SubjectCredits) // 📍 Snapshot credit HERE
	subjectID := classResp.SubjectID
	// subjectLevel := classResp.SubjectLevel

	res, err := r.courseClient.ValidateClassAvailabilityAndGetVersion(ctx,
		&course.ValidateClassAvailabilityAndGetVersionRequest{
			NewClassID:         regisReq.ClassId,
			RegisteredClassIDs: registeredClassIDs,
			HasSchedules:       regisReq.HasSchedules,
		})

	if err != nil {
		return response.NewConflictError(fmt.Sprintf("validate class availability: %s", err))
	}

	if !res.IsAvailable {
		return response.NewConflictError("class is not available for registration")
	}

	// classVersion := res.Version

	// Get course prerequisite information via batch call to course service
	// prerequisiteInfo, err := r.courseClient.GetStudentPrerequisiteInfo(ctx, &course.GetStudentPrerequisiteInfoRequest{
	// 	StudentId: regisReq.StudentId,
	// 	SubjectId: subjectID,
	// })
	// if err != nil {
	// 	r.logger.Error("GetStudentPrerequisiteInfo failed",
	// 		zap.String("student_id", regisReq.StudentId),
	// 		zap.Error(err),
	// 	)
	// 	return response.NewInternalServerError(fmt.Errorf("failed to get prerequisite info: %w", err))
	// }

	// Calculate EnrollSameTerm: check if any corequisite is not yet completed
	// enrollSameTerm := calculateEnrollSameTerm(prerequisiteInfo, registeredClassIDs)

	// ════════════════════════════════════════════════════════════════════════
	// PHASE 4: ADVANCED BUSINESS RULES - Đánh giá quy tắc kinh doanh phức tạp
	// ════════════════════════════════════════════════════════════════════════
	// Mục đích: Sử dụng DMN (Decision Model Notation) để đánh giá việc đăng ký
	// có phù hợp với các quy tắc kinh doanh không
	//
	// DMN evaluation bao gồm:
	//   - Kiểm tra tiên quyết (prerequisites): tất cả phải pass (AND logic)
	//   - Kiểm tra các điều kiện khác: academic status, credit limit, etc.
	//
	// Logic:
	//   - Nếu có tiên quyết: Evaluate từng cái, tất cả phải approved
	//   - Nếu không tiên quyết: Evaluate một lần

	// // Xây dựng DMN input template cơ bản
	// // Các trường này sẽ được điền vào DMN decision model
	// dmnInputBase := &infraService.EnrollmentDecisionInput{
	// 	StudentAcademicYear:           studentAcademicYear,                                                       // Khoá của sinh viên (e.g., 2021, 2022)
	// 	StudentType:                   studentType,                                                               // Loại sinh viên (chính quy, vừa làm vừa học, etc.)
	// 	AcademicStatus:                "GOOD",                                                                    // Tình trạng học tập (TODO: fetch from student data)
	// 	CourseLevel:                   subjectLevel,                                                              // Cấp độ môn học (1, 2, 3, 4, etc.)
	// 	CourseRelationType:            "",                                                                        // Loại quan hệ môn học (TODO: set based on course type)
	// 	TotalRegisteredCredits:        totalRegisteredCredits,                                                    // Tổng credits nếu thêm môn này
	// 	AccumulatedCreditRatio:        float32(prerequisiteInfo.TotalCreditsEarned) / float32(studentMaxCredits), // Tỉ lệ credits đã hoàn thành
	// 	ForeignLanguageRequirementMet: hasEnglishCertificate,                                                     // Đã có chứng chỉ ngoại ngữ?
	// 	DisciplineCompleted:           false,                                                                     // Đã hoàn thành kỉ luật? (TODO: fetch from data)
	// 	SpecialApproval:               true,                                                                      // Có phê duyệt đặc biệt? (TODO: fetch from data)
	// 	EnrollSameTerm:                enrollSameTerm,                                                            // Có thể đăng ký cùng kì với corequisite?
	// 	GraduationCourseType:          "",                                                                        // Loại môn tốt nghiệp? (TODO: set based on course)
	// }
	// // CASE 1: Nếu có tiên quyết - Evaluate từng cái với AND logic
	// // Logic: Tất cả tiên quyết phải được approved, 1 rejection → STOP
	// if len(prerequisiteInfo.PrerequisiteSubjects) > 0 {
	// 	finalApproved := true
	// 	finalReason := ""
	// 	// Duyệt qua từng tiên quyết
	// 	for _, prereq := range prerequisiteInfo.PrerequisiteSubjects {
	// 		// Tạo DMN input cho tiên quyết này
	// 		// Copy base template và fill thông tin tiên quyết cụ thể
	// 		dmnInput := *dmnInputBase
	// 		dmnInput.RequiredCourseTaken = prereq.HasTaken   // Sinh viên đã học tiên quyết chưa?
	// 		dmnInput.RequiredCoursePassed = prereq.HasPassed // Sinh viên đã pass tiên quyết chưa?
	// 		// Gọi DMN service để đánh giá
	// 		// DMN sẽ kiểm tra tất cả business rules và trả về decision
	// 		dmnResult, err := r.dmnService.EvaluateEnrollment(ctx, &dmnInput)
	// 		if err != nil {
	// 			r.logger.Error("DMN evaluation failed for prerequisite",
	// 				zap.String("student_id", regisReq.StudentId),
	// 				zap.String("subject_name", prereq.SubjectName),
	// 				zap.Error(err),
	// 			)
	// 			return err
	// 		}
	// 		// ❌ AND logic: Tất cả tiên quyết phải được approved
	// 		// Nếu 1 tiên quyết fail → reject luôn (không check tiếp)
	// 		if !dmnResult.Approved {
	// 			finalApproved = false
	// 			finalReason = fmt.Sprintf("Tiên quyết '%s' không được phép: %s", prereq.SubjectName, dmnResult.Reason)
	// 			r.logger.Warn("Prerequisite rejected by DMN",
	// 				zap.String("student_id", regisReq.StudentId),
	// 				zap.String("reason", finalReason),
	// 			)
	// 			break // Stop on first rejection
	// 		}
	// 	}
	// 	// ❌ Nếu có tiên quyết bị reject
	// 	if !finalApproved {
	// 		// return response.NewConflictError(map[string]any{
	// 		// 	"code":   "DMN_REJECTED",
	// 		// 	"reason": dmnResult.Reason,
	// 		// })
	// 		return response.NewConflictError(fmt.Sprintf("DMN rejected: %s", finalReason))
	// 	}
	// 	// Tất cả tiên quyết đã passed
	// 	r.logger.Info("All prerequisites approved by DMN",
	// 		zap.String("student_id", regisReq.StudentId),
	// 	)
	// } else {
	// 	// CASE 2: Không có tiên quyết - Evaluate một lần duy nhất
	// 	// Set RequiredCourseTaken/Passed = true (giả sử đã thỏa mãn)
	// 	// Vì không có tiên quyết → không cần check
	// 	dmnInputBase.RequiredCourseTaken = true
	// 	dmnInputBase.RequiredCoursePassed = true
	// 	// Gọi DMN service
	// 	dmnResult, err := r.dmnService.EvaluateEnrollment(ctx, dmnInputBase)
	// 	if err != nil {
	// 		r.logger.Error("DMN evaluation failed",
	// 			zap.String("student_id", regisReq.StudentId),
	// 			zap.Error(err),
	// 		)
	// 		return err
	// 	}
	// 	// ❌ Kiểm tra DMN decision
	// 	if !dmnResult.Approved {
	// 		r.logger.Warn("Enrollment rejected by DMN rules",
	// 			zap.String("student_id", regisReq.StudentId),
	// 			zap.String("reason", dmnResult.Reason),
	// 		)
	// 		// return response.NewConflictError(map[string]any{
	// 		// 	"code":   "DMN_REJECTED",
	// 		// 	"reason": dmnResult.Reason,
	// 		// })
	// 		return response.NewConflictError(fmt.Sprintf("DMN rejected: %s", dmnResult.Reason))
	// 	}
	// }
	// // Tất cả DMN rules đã passed - Có thể tiếp tục lưu dữ liệu
	// r.logger.Info("Enrollment approved by DMN",
	// 	zap.String("student_id", regisReq.StudentId),
	// )

//====================================================================================================
	// CREDIT VALIDATION: Refactored từ period-level sang semester-level
	// Logic: Tính tín chỉ riêng biệt theo semester, không phụ thuộc period
	// Rule: Mỗi subject chỉ tính tín chỉ 1 lần / semester

	// Bước 1: Lấy semester_id từ period
	periodInfo, err := r.periodRepo.GetRegistrationPeriodById(ctx, regisReq.PeriodId)
	if err != nil || periodInfo == nil {
		return response.NewNotFoundError("registration period not found")
	}
	semesterID := periodInfo.SemesterID

	// Bước 2: Lock aggregate row ở mức SEMESTER (không phải period)
	// Lấy tất cả đăng ký thành công của student trong semester này
	currentRegistrations, err := r.regisRepo.GetSuccessfulRegistrationsByStudentAndSemester(
		ctx,
		regisReq.StudentId,
		semesterID,
	)
	if err != nil {
		return response.NewInternalServerError(fmt.Errorf("get current registrations: %w", err))
	}

	// Bước 3: Tính tín chỉ DISTINCT theo subject
	// Giả lập: tất cả subject đã đăng ký (không phải duplicate subject)
	
	// Kiểm tra: subject này đã được đăng ký trong semester chưa?
	subjectAlreadyRegistered := false
	for _, currReg := range currentRegistrations {
		if currReg.SubjectID == subjectID {
			subjectAlreadyRegistered = true
			break
		}
	}
	
	// Tính tổng tín chỉ riêng biệt (DISTINCT):
	// Collect all distinct subjects từ current registrations + class mới
	distinctSubjects := make(map[string]int32) // subject_id -> credits
	
	// Add existing registrations
	for _, currReg := range currentRegistrations {
		distinctSubjects[currReg.SubjectID] = currReg.SubjectCredits
	}
	
	// Add new class (nếu chưa tồn tại)
	if !subjectAlreadyRegistered {
		distinctSubjects[subjectID] = subjectCredits
	}
	// Nếu đã tồn tại (subjectAlreadyRegistered=true), bỏ qua (DISTINCT rule)
	
	// Sum all distinct credits
	totalCreditsWithNewClass := int32(0)
	for _, credits := range distinctSubjects {
		totalCreditsWithNewClass += credits
	}

	// Bước 4: Validate credit limit
	maxCredits := int32(21) // Default max credits / semester
	
	// TODO: Get max_credits from student profile (ví dụ: SV xuất sắc 25 tín chỉ)
	// maxCredits = r.getStudentMaxCredits(ctx, regisReq.StudentId)

	if totalCreditsWithNewClass > maxCredits {
		return response.NewConflictError(fmt.Sprintf(
			"credit limit exceeded: total %d > max %d (semester %d)",
			totalCreditsWithNewClass,
			maxCredits,
			semesterID,
		))
	}

	// Bước 5: Update hoặc tạo record `go_student_semester_credit`
	// Lưu ý: Dùng repository method để update aggregate
	// (Logic này sẽ được call sau khi registration insert thành công)

//=====================================================================================================

	// ════════════════════════════════════════════════════════════════════════
	// PHASE 5: PERSISTENCE - Lưu dữ liệu vào database
	// ════════════════════════════════════════════════════════════════════════
	// Mục đích: Lưu trữ registration record
	// Điều kiện: Chỉ thực hiện nếu tất cả validation & DMN checks passed
	//
	// Các bước:
	//   1. Update class: Tăng enrollment count
	//   2. Create registration: Lưu registration record (transaction)
	//
	// Transaction: Đảm bảo atomic operation - cả hai hoặc không cái nào

	// Tăng enrollment count của class
	// Nếu class đầy → error returned
	// Lỗi này bắt được ở đây để tránh insert registration thất bại sau
	_, err = r.courseClient.UpdateClassAddOneEnrollment(ctx, &course.UpdateClassAddOneEnrollmentRequest{
		ClassID: regisReq.ClassId,
	})
	if err != nil {
		// Class is likely full hoặc lỗi khác
		return response.NewConflictError(fmt.Sprintf("update class enrollment: %s", err))
	}

	// Tạo registration record
	// Database transaction: Đảm bảo nếu fail → rollback toàn bộ
	// Insert: RegistrationID, StudentID, ClassID, PeriodID, CourseID, GroupClass
	registrationID, err := r.regisRepo.CreateRegistrationWithTx(
		ctx, &entity.Registration{
			StudentID: regisReq.StudentId,
			ClassID:   regisReq.ClassId,
			PeriodID:  regisReq.PeriodId,
			CourseID:  regisReq.CourseId,
			GroupClass: regisReq.GroupClass,
			RegistrationStatus: valueobject.StatusApproved,
			RegistrationDate:   regisReq.RegistrationDate,
			SubjectID: subjectID,	
			SubjectCredits: subjectCredits,
			Version: 0,
		},
	)
	if err != nil {
		// ❌ Nếu create registration fail → trả về error
		return response.NewInternalServerError(fmt.Errorf("create registration: %w", err))
	}

	// PHASE 5.2: Update aggregate credits (AFTER registration inserted)
	// Lý do: Recalculate tín chỉ dựa trên toàn bộ registrations trong semester
	// (Không cộng trực tiếp, mà recalc toàn bộ để đảm bảo DISTINCT rule)
	
	// Lấy lại tất cả registrations sau khi insert (include class mới)
	allRegistrations, err := r.regisRepo.GetSuccessfulRegistrationsByStudentAndSemester(
		ctx,
		regisReq.StudentId,
		semesterID,
	)
	if err != nil {
		return response.NewInternalServerError(fmt.Errorf("recalculate credits: %w", err))
	}

	// Recalculate DISTINCT credits with all registrations (including the new one)
	// (This should match the logic in Phase 3, but now with complete data)
	distinctSubjectsAfterInsert := make(map[string]int32) // subject_id -> credits
	for _, reg := range allRegistrations {
		if _, exists := distinctSubjectsAfterInsert[reg.SubjectID]; !exists {
			// Lần đầu tiên thấy subject này → thêm credits
			distinctSubjectsAfterInsert[reg.SubjectID] = reg.SubjectCredits
		}
		// Nếu đã tồn tại → bỏ qua (DISTINCT rule)
	}

	// Cộng lại tất cả credits riêng biệt
	totalCreditsRecalc := int32(0)
	for _, credits := range distinctSubjectsAfterInsert {
		totalCreditsRecalc += credits
	}

	// PERSIST: Update semester credit aggregate in database
	err = r.regisRepo.RecalculateStudentSemesterCredit(ctx, regisReq.StudentId, semesterID)
	if err != nil {
		r.logger.Warn("failed to recalculate semester credits", zap.Error(err))
		// Don't fail the enrollment - credit recalculation is not critical
		// Can be retried via background job or read-time calculation
	} else {
		r.logger.Debug(
			"semester credit aggregate updated successfully",
			zap.String("student_id", regisReq.StudentId),
			zap.Int32("semester_id", semesterID),
			zap.Int32("calculated_total_credits", totalCreditsRecalc),
		)
	}

	// ════════════════════════════════════════════════════════════════════════
	// PHASE 6: LOGGING - Ghi log action
	// ════════════════════════════════════════════════════════════════════════
	// Mục đích: Audit trail - track lại tất cả actions
	// Loại: Non-blocking - nếu fail logging không ảnh hưởng kết quả chính

	go func() {

		action := fmt.Sprintf(
			"Enroll %s (%d credits) - Class %d, Group %s",
			subjectID,
			subjectCredits,
			regisReq.ClassId,
			regisReq.GroupClass,
		)
		if _, err := r.logRepo.CreateRegistrationLog(context.Background(), &entity.RegistrationLog{
			RegistrationID: registrationID,
			Action:         action,
		}); err != nil {
			r.logger.Warn("create registration log failed", zap.Error(err))
		}
	}()	

	// SUCCESS: Tất cả phases hoàn thành thành công
	return nil
}

func (r *registrationService) Withdraw(ctx context.Context, classID int32, studentID string) error {
	if classID == 0 || studentID == "" {
		return response.NewValidationError(map[string]string{
			"class_id":   "required",
			"student_id": "required",
		})
	}

	// 1. Update trạng thái đăng ký (domain value object -> string)
	_, err := r.regisRepo.UpdateRegistrationStatusByClassIDAndStudentID(
		ctx,
		classID,
		studentID,
		valueobject.StatusCanceled.String(),
	)
	if err != nil {
		r.logger.Error("Failed to update registration status", zap.Error(err))
		return response.NewInternalServerError(fmt.Errorf("update registration status: %w", err))
	}

	// r.logger.Info("Class unregistered successfully", zap.Int32("classID", classID))
	return nil
}

func (r *registrationService) ChangeClass(ctx context.Context, classID int32, studentId string, changeReq *dto.ChangeClassReq) error {
	if classID == 0 || studentId == "" || changeReq == nil {
		return response.NewValidationError("course_id, student_id and payload are required")
	}

	if err := r.CheckCanChangeClass(ctx, classID, studentId, changeReq); err != nil {
		return err
	}

	if err := r.regisRepo.ChangeClass(ctx, classID, studentId, changeReq.NewClassID); err != nil {
		return response.NewInternalServerError(fmt.Errorf("change course: %w", err))
	}

	return nil
}

func (r *registrationService) CheckCanChangeClass(ctx context.Context, classID int32, studentId string, changeReq *dto.ChangeClassReq) error {
	if classID == 0 || studentId == "" || changeReq == nil {
		return response.NewValidationError("course_id, student_id and payload are required")
	}
	if changeReq.NewClassID == 0 {
		return response.NewValidationError(map[string]string{"new_course_id": "required"})
	}
	if changeReq.NewClassID == classID {
		return response.NewConflictError("new course must be different from current course")
	}

	regisFound, err := r.regisRepo.CheckUserRegisteredClass(ctx, studentId, classID)
	if err != nil {
		return response.NewInternalServerError(fmt.Errorf("check current course registration: %w", err))
	}
	if !regisFound {
		return response.NewNotFoundError("current course not registered")
	}

	regisFound, err = r.regisRepo.CheckUserRegisteredClass(ctx, studentId, changeReq.NewClassID)
	if err != nil {
		return response.NewInternalServerError(fmt.Errorf("check new course registration: %w", err))
	}
	if regisFound {
		return response.NewConflictError("new class already registered")
	}

	return nil
}

func (r *registrationService) GetRegistrationsByStudentId(ctx context.Context, studentID string) ([]*dto.RegistrationRes, error) {
	registrations, err := r.regisRepo.GetRegistrationsByStudentId(ctx, studentID)
	if err != nil {
		return nil, response.NewInternalServerError(fmt.Errorf("get registrations by student: %w", err))
	}

	out := make([]*dto.RegistrationRes, 0, len(registrations))
	for _, reg := range registrations {
		out = append(out, &dto.RegistrationRes{
			RegistrationID:     reg.RegistrationID,
			StudentID:          reg.StudentID,
			ClassID:            reg.ClassID,
			RegistrationStatus: string(reg.RegistrationStatus),
			RegistrationDate:   reg.RegistrationDate.Format(time.RFC3339),
		})
	}

	return out, nil
}

// GetStudentRegisteredClassesInPeriod implements RegistrationService.
func (r *registrationService) GetStudentRegisteredClassesInPeriod(ctx context.Context, studentID string, periodID int32) ([]*dto.DetailedClassInfo, error) {
	if studentID == "" || periodID == 0 {
		return nil, response.NewValidationError(map[string]string{
			"student_id": "required",
			"period_id":  "required",
		})
	}

	registrations, err := r.regisRepo.GetRegistrationsByStudentIdAndPeriodId(ctx, studentID, periodID)
	if err != nil {
		return nil, response.NewInternalServerError(fmt.Errorf("get registrations by student/period: %w", err))
	}
	if len(registrations) == 0 {
		// Không coi là lỗi; trả danh sách rỗng cho client/agent dễ xử lý
		return []*dto.DetailedClassInfo{}, nil
	}

	period_detail, err := r.periodRepo.GetRegistrationPeriodById(ctx, periodID)
	if err != nil {
		return nil, response.NewInternalServerError(fmt.Errorf("get registration period: %w", err))
	}
	if period_detail == nil {
		return nil, response.NewNotFoundError("registration period")
	}

	// Extract class IDs to fetch schedules
	classIDs := make([]int32, 0, len(registrations))
	for _, reg := range registrations {
		classIDs = append(classIDs, reg.ClassID)
	}

	// Get schedules for all classes
	var schedulesByClassID map[int32][]dto.ScheduleInfo
	if len(classIDs) > 0 && r.courseClient != nil {
		qctx, cancel := context.WithTimeout(ctx, 800*time.Millisecond)
		schedResp, err := r.courseClient.GetSchedulesByClassIDs(qctx, &course.GetSchedulesByClassIDsRequest{
			ClassIDs: classIDs,
		})
		cancel()

		if err != nil {
			r.logger.Warn("course.GetSchedulesByClassIDs failed", zap.Error(err))
			schedulesByClassID = make(map[int32][]dto.ScheduleInfo)
		} else if schedResp != nil {
			// Group schedules by class ID
			schedulesByClassID = make(map[int32][]dto.ScheduleInfo)
			for _, sched := range schedResp.Schedules {
				schedulesByClassID[sched.ClassID] = append(schedulesByClassID[sched.ClassID], dto.ScheduleInfo{
					ScheduleID:   sched.ScheduleID,
					DayOfWeek:    int16(sched.DayOfWeek),
					PeriodStart:  int16(sched.PeriodStart),
					PeriodEnd:    int16(sched.PeriodEnd),
					RoomID:       sched.RoomID,
					RoomName:     sched.RoomName,
					RoomBuilding: sched.RoomBuilding,
					Campus:       sched.Campus,
					Weeks:        sched.Weeks,
				})
			}
		} else {
			schedulesByClassID = make(map[int32][]dto.ScheduleInfo)
		}
	} else {
		schedulesByClassID = make(map[int32][]dto.ScheduleInfo)
	}

	out := make([]*dto.DetailedClassInfo, 0, len(registrations))

	for _, reg := range registrations {
		item := &dto.DetailedClassInfo{
			RegistrationID:     reg.RegistrationID,
			StudentID:          reg.StudentID,
			ClassID:            reg.ClassID,
			CourseID:           reg.CourseID,
			GroupClass:         reg.GroupClass,
			RegistrationStatus: string(reg.RegistrationStatus),
			RegistrationDate:   reg.RegistrationDate.Format(time.RFC3339),

			// Period info (ổn định, gán một lần)
			PeriodID:          period_detail.PeriodID,
			SemesterID:        period_detail.SemesterID,
			PeriodName:        period_detail.PeriodName,
			PeriodDescription: period_detail.PeriodDescription,
			StartDate:         period_detail.StartDate,
			EndDate:           period_detail.EndDate,
			IsActive:          period_detail.IsActive,
			Schedules:         schedulesByClassID[reg.ClassID],
		}

		// Enrich: gọi gRPC với timeout ngắn; thất bại thì giữ dữ liệu base
		if r.courseClient != nil {
			qctx, cancel := context.WithTimeout(ctx, 800*time.Millisecond)
			resp, e := r.courseClient.GetClassDetails(qctx, &course.GetClassDetailsRequest{
				ClassId: reg.ClassID,
			})
			cancel()

			if e != nil {
				r.logger.Warn("course.GetClassDetails failed",
					zap.Int32("class_id", reg.ClassID),
					zap.Error(e))
			} else if resp != nil && resp.Class != nil {
				cls := resp.Class
				item.SubjectCode = cls.SubjectCode
				item.SubjectName = cls.SubjectName
				item.Language = cls.Language
				item.GroupClass = cls.GroupClass
				item.TheoryLecturer = cls.TheoryLecturer
				item.PracticeLecturer = cls.PracticeLecturer
				item.TheoryCapacity = cls.TheoryCapacity
				item.PracticeCapacity = cls.PracticeCapacity
				item.CurrentEnrollment = int32(cls.CurrentEnrollment)
				
				// Update schedules from gRPC response if available
				if len(cls.Schedules) > 0 {
					schedules := make([]dto.ScheduleInfo, 0, len(cls.Schedules))
					for _, sched := range cls.Schedules {
						schedules = append(schedules, dto.ScheduleInfo{
							ScheduleID:   sched.ScheduleID,
							DayOfWeek:    int16(sched.DayOfWeek),
							PeriodStart:  int16(sched.PeriodStart),
							PeriodEnd:    int16(sched.PeriodEnd),
							RoomID:       sched.RoomID,
							RoomName:     sched.RoomName,
							RoomBuilding: sched.RoomBuilding,
							Campus:       sched.Campus,
							Weeks:        sched.Weeks,
						})
					}
					item.Schedules = schedules
				}
			}
		}

		out = append(out, item)
	}

	return out, nil
}

func (r *registrationService) GetClassIDsByPeriodID(ctx context.Context, studentID string, periodID int32) ([]int32, error) {
	registrationIDs, err := r.regisRepo.GetRegistrationsByStudentIdAndPeriodId(ctx, studentID, periodID)
	if err != nil {
		return nil, response.NewInternalServerError(fmt.Errorf("get registrations by student: %w", err))
	}

	// Lấy danh sách lớp đã đăng ký trong học kỳ
	classIDs := []int32{}
	for _, reg := range registrationIDs {
		classIDs = append(classIDs, reg.ClassID)
	}

	return classIDs, nil
}

func NewRegistrationService(
	regisRepo repository.RegistrationRepository,
	logRepo repository.LogRepository,
	periodRepo repository.RegistrationPeriodRepository,
	config setting.Config,
	logger *zap.Logger,
	redisClient *redis.Client,
	courseClient course.CourseServiceClient,
	authClient authproto.AuthServiceClient,
	validationService service.RegistrationValidationService,
	dmnService infraService.RegistrationDMNService,
) RegistrationService {
	return &registrationService{
		regisRepo:         regisRepo,
		logRepo:           logRepo,
		periodRepo:        periodRepo,
		config:            config,
		logger:            logger,
		redisClient:       redisClient,
		courseClient:      courseClient,
		authClient:        authClient,
		validationService: validationService,
		dmnService:        dmnService,
	}
}

// calculateEnrollSameTerm checks if student needs to enroll corequisite courses in the same term
// Logic:
// - If there are corequisite subjects, check if student has already taken/registered them
// - Returns true if student must enroll corequisites in the same term (not yet completed)
// - Returns false if all corequisites are already completed or no corequisites exist
func calculateEnrollSameTerm(prerequisiteInfo *course.GetStudentPrerequisiteInfoResponse, registeredClassIDs []int32) bool {
	// If there are no corequisite subjects, no need to enroll in same term
	if len(prerequisiteInfo.CorequisiteSubjects) == 0 {
		return false
	}

	// Check each corequisite subject
	for _, coreq := range prerequisiteInfo.CorequisiteSubjects {
		// If corequisite has already been taken and passed, skip
		if coreq.HasTaken && coreq.HasPassed {
			continue
		}

		// If corequisite hasn't been taken yet, it must be enrolled in same term
		if !coreq.HasTaken {
			return true
		}
	}

	// All corequisites are already completed or taken
	return false
}
