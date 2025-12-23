package service

// import (
// 	"context"
// 	"database/sql"
// 	"fmt"
// 	"time"

// 	"gitlab.com/dacn9315724/course-registration-ddd/backend/registration-service/internal/registration/controller/dto"
// 	"gitlab.com/dacn9315724/course-registration-ddd/backend/registration-service/internal/registration/domain/entity"
// 	"gitlab.com/dacn9315724/course-registration-ddd/backend/registration-service/internal/registration/domain/valueobject"
// 	"gitlab.com/dacn9315724/course-registration-ddd/backend/registration-service/internal/registration/proto/gen/course"
// 	"gitlab.com/dacn9315724/course-registration-ddd/backend/registration-service/pkg/response"
// 	"go.uber.org/zap"
// )

// // WithdrawRefactored atomically withdraws registration and updates aggregate credits
// //
// // Transaction:
// //   1. Lock Student_Period_Credit aggregate (same student/period)
// //   2. Update Registration status → canceled
// //   3. Reduce aggregate total_credits
// //   4. Commit
// //   5. Async: Update class enrollment count (non-blocking)
// func (r *registrationService) WithdrawRefactored(ctx context.Context, classID int32, studentID string) error {
// 	if classID == 0 || studentID == "" {
// 		return response.NewValidationError("class_id and student_id are required")
// 	}

// 	// Fetch registration and get period + credits
// 	registration, err := r.regisRepo.GetRegistrationByClassIdAndStudentId(ctx, classID, studentID)
// 	if err != nil || registration == nil {
// 		return response.NewNotFoundError("registration not found")
// 	}

// 	periodID := registration.PeriodID
// 	subjectCredits := registration.SubjectCredits // 📍 Already snapshot!

// 	// ═══════════════════════════════════════════════════════════════════════
// 	// PHASE 1: LOCK AGGREGATE + UPDATE BOTH (ATOMIC)
// 	// ═══════════════════════════════════════════════════════════════════════
// 	aggregateRow, err := r.studentPeriodCreditRepo.GetStudentPeriodCreditForUpdate(
// 		ctx,
// 		studentID,
// 		periodID,
// 	)
// 	if err != nil {
// 		return response.NewInternalServerError(fmt.Errorf("lock aggregate: %w", err))
// 	}

// 	// Update registration status
// 	err = r.regisRepo.UpdateRegistrationStatusByClassIDAndStudentID(
// 		ctx,
// 		classID,
// 		studentID,
// 		valueobject.StatusCanceled.String(),
// 	)
// 	if err != nil {
// 		return response.NewInternalServerError(fmt.Errorf("update registration: %w", err))
// 	}

// 	// Update aggregate credits (reduce)
// 	if aggregateRow != nil {
// 		newTotal := aggregateRow.TotalCredits - subjectCredits
// 		if newTotal < 0 {
// 			newTotal = 0 // Safety check
// 		}
// 		aggregateRow.TotalCredits = newTotal
// 		aggregateRow.UpdatedAt = time.Now()

// 		err = r.studentPeriodCreditRepo.UpdateStudentPeriodCredit(ctx, aggregateRow)
// 		if err != nil {
// 			return response.NewInternalServerError(fmt.Errorf("update aggregate: %w", err))
// 		}
// 	}

// 	// ✅ Transaction commits

// 	// ═══════════════════════════════════════════════════════════════════════
// 	// PHASE 2: ASYNC CLASS ENROLLMENT UPDATE
// 	// ═══════════════════════════════════════════════════════════════════════
// 	go func() {
// 		_, err := r.courseClient.UpdateClassSubtractOneEnrollment(context.Background(), &course.UpdateClassSubtractOneEnrollmentRequest{
// 			ClassID: classID,
// 		})
// 		if err != nil {
// 			r.logger.Warn("class enrollment update failed",
// 				zap.Int32("class_id", classID),
// 				zap.Error(err),
// 			)
// 		}
// 	}()

// 	return nil
// }

// // ChangeClassRefactored atomically changes enrollment from old class to new class
// // with credit transfer and optimistic locking
// //
// // Transaction:
// //   1. Lock Student_Period_Credit aggregate
// //   2. Check credit limit with new class credits
// //   3. Update Registration: new class, increment version
// //   4. Update aggregate: credit difference
// //   5. Commit
// //   6. Async: Update class enrollments (non-blocking)
// func (r *registrationService) ChangeClassRefactored(ctx context.Context, oldClassID int32, studentID string,
// 	changeReq *dto.ChangeClassReq) error {

// 	newClassID := changeReq.NewClassID

// 	if oldClassID == 0 || newClassID == 0 || studentID == "" {
// 		return response.NewValidationError("class_id, student_id are required")
// 	}

// 	if oldClassID == newClassID {
// 		return response.NewConflictError("new class must be different from old")
// 	}

// 	// ═══════════════════════════════════════════════════════════════════════
// 	// PHASE 1: FETCH OLD AND NEW CLASS INFO (parallel)
// 	// ═══════════════════════════════════════════════════════════════════════
// 	oldRegistration, err := r.regisRepo.GetRegistrationByClassIdAndStudentId(ctx, oldClassID, studentID)
// 	if err != nil || oldRegistration == nil {
// 		return response.NewNotFoundError("current registration not found")
// 	}

// 	newClassResp, err := r.courseClient.GetClassDetails(ctx, &course.GetClassDetailsRequest{
// 		ClassId: newClassID,
// 	})
// 	if err != nil || newClassResp.Class == nil {
// 		return response.NewNotFoundError("new class not found")
// 	}

// 	// Check: not already enrolled in new class
// 	alreadyEnrolled, _ := r.regisRepo.CheckUserRegisteredClass(ctx, studentID, newClassID)
// 	if alreadyEnrolled {
// 		return response.NewConflictError("already enrolled in new class")
// 	}

// 	periodID := oldRegistration.PeriodID
// 	oldCredits := oldRegistration.SubjectCredits
// 	newCredits := int32(newClassResp.Class.SubjectCredit)
// 	creditDiff := newCredits - oldCredits // Can be +, -, or 0

// 	// ═══════════════════════════════════════════════════════════════════════
// 	// PHASE 2: UPDATE AGGREGATE & REGISTRATION (ATOMIC TX)
// 	// ═══════════════════════════════════════════════════════════════════════
// 	aggregateRow, err := r.studentPeriodCreditRepo.GetStudentPeriodCreditForUpdate(
// 		ctx,
// 		studentID,
// 		periodID,
// 	)
// 	if err != nil {
// 		return response.NewInternalServerError(fmt.Errorf("lock aggregate: %w", err))
// 	}

// 	// Check: new total within limit
// 	if aggregateRow != nil {
// 		newTotal := aggregateRow.TotalCredits + creditDiff
// 		if newTotal < 0 {
// 			return response.NewConflictError("credit calculation error")
// 		}
// 		if newTotal > aggregateRow.MaxCredits {
// 			return response.NewConflictError(fmt.Sprintf(
// 				"credit exceeded: %d > %d",
// 				newTotal,
// 				aggregateRow.MaxCredits,
// 			))
// 		}

// 		// Update aggregate with credit difference
// 		aggregateRow.TotalCredits = newTotal
// 		aggregateRow.UpdatedAt = time.Now()

// 		err = r.studentPeriodCreditRepo.UpdateStudentPeriodCredit(ctx, aggregateRow)
// 		if err != nil {
// 			return response.NewInternalServerError(fmt.Errorf("update aggregate: %w", err))
// 		}
// 	}

// 	// Update registration with new class + increment version (optimistic lock)
// 	err = r.regisRepo.UpdateRegistrationChangeClass(ctx, &entity.RegistrationChangeClassRequest{
// 		RegistrationID:    oldRegistration.RegistrationID,
// 		NewClassID:        newClassID,
// 		NewSubjectCredits: newCredits,
// 		NewSubjectID:      newClassResp.Class.SubjectID,
// 		OldVersion:        oldRegistration.Version,
// 	})
// 	if err != nil {
// 		if err == sql.ErrNoRows {
// 			// Version mismatch: registration was modified
// 			return response.NewConflictError("registration was modified, retry")
// 		}
// 		return response.NewInternalServerError(fmt.Errorf("update registration: %w", err))
// 	}

// 	// ✅ Transaction commits

// 	// ═══════════════════════════════════════════════════════════════════════
// 	// PHASE 3: ASYNC CLASS UPDATES (non-blocking)
// 	// ═══════════════════════════════════════════════════════════════════════
// 	go func() {
// 		ctx := context.Background()
// 		// Withdraw from old class
// 		_, _ = r.courseClient.UpdateClassSubtractOneEnrollment(ctx, &course.UpdateClassSubtractOneEnrollmentRequest{
// 			ClassID: oldClassID,
// 		})
// 		// Enroll in new class
// 		_, _ = r.courseClient.UpdateClassAddOneEnrollment(ctx, &course.UpdateClassAddOneEnrollmentRequest{
// 			ClassID: newClassID,
// 		})
// 	}()

// 	return nil
// }
