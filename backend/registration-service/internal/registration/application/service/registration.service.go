package service

import (
	"context"

	"gitlab.com/dacn9315724/course-registration-ddd/backend/registration-service/internal/registration/controller/dto"
)

type RegistrationService interface {
	// Kiểm tra sinh viên đã đăng ký môn học chưa
	CheckUserRegisteredCourse(ctx context.Context, classId int32, studentId string) (int, error)

	// Đăng ký môn học với thông tin yêu cầu
	Enroll(ctx context.Context, regisReq *dto.RegisterCourseReq) (error)

	// Hủy đăng ký môn học
	Withdraw(ctx context.Context, courseId int32, studentId string) (error)

	// Thay đổi thông tin đăng ký môn học
	ChangeCourse(ctx context.Context, courseID int32, studentId string, changeReq *dto.ChangeCourseReq) (error)

	// Kiểm tra khả năng thay đổi môn học
	CheckCanChangeCourse(ctx context.Context, courseID int32, studentId string, changeReq *dto.ChangeCourseReq) (error)

	// Lấy danh sách kết quả đăng ký theo sinh viên
	GetRegistrationsByStudentId(ctx context.Context, studentID string) ([]*dto.RegistrationRes, error)

	// Điều chỉnh kết quả đăng ký
	AdjustRegistration(ctx context.Context, resultID int32, classID int32, subjectID int32) (*dto.RegistrationResult, error)

	// Lấy kết quả đăng ký theo học kỳ
	GetRegistrationResults(ctx context.Context, semesterID int32) ([]*dto.RegistrationResult, error)

	// Xác nhận kết quả đăng ký
	ConfirmRegistrationResults(ctx context.Context, confirmationRequest *dto.ConfirmationRequest) error

	// Xóa kết quả đăng ký
	DeleteRegistrationResult(ctx context.Context, resultID int32, subjectCode string) error

	// Lấy kết quả đăng ký hiện tại
	GetCurrentRegistrationResults(ctx context.Context, studentID string) ([]*dto.RegistrationResult, error)

	// Lấy môn học đã đăng ký theo đợt
	GetRegisteredSubjects(ctx context.Context, periodID int32, studentID string) ([]*dto.RegisteredSubject, error)

	// Lấy danh sách lớp học mà sinh viên đã đăng ký trong một đợt cụ thể
	GetStudentRegisteredClassesInPeriod(ctx context.Context, studentID string, periodID int32) ([]*dto.DetailedClassInfo, error)

	// Lấy danh sách ID lớp học đã đăng ký trong một đợt đăng ký cụ thể
	GetClassIDsByPeriodID(ctx context.Context, studentID string, periodID int32) ([]int32, error)
}
