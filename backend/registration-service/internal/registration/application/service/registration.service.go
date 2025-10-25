package service

import (
	"context"

	"gitlab.com/dacn9315724/course-registration-ddd/backend/registration-service/internal/registration/controller/dto"
)

type RegistrationService interface {
	// Kiểm tra sinh viên đã đăng ký môn học chưa
	CheckUserRegisteredCourse(ctx context.Context, classId int32, studentId string) (int, error)

	// Đăng ký môn học với thông tin yêu cầu
	Enroll(ctx context.Context, regisReq *dto.RegisterCourseReq) (int, error)

	// Hủy đăng ký môn học
	Withdraw(ctx context.Context, courseId int32, studentId string) (int, error)

	// Thay đổi thông tin đăng ký môn học
	ChangeCourse(ctx context.Context, courseID int32, studentId string, changeReq *dto.ChangeCourseReq) (int, error)

	// Kiểm tra khả năng thay đổi môn học
	CheckCanChangeCourse(ctx context.Context, courseID int32, studentId string, changeReq *dto.ChangeCourseReq) (int, error)

	// Lấy danh sách kết quả đăng ký theo sinh viên
	GetRegistrationsByStudentId(ctx context.Context, studentID string) ([]*dto.RegistrationRes, error)

	// Lấy danh sách đợt đăng ký theo học kỳ (sai tên)
	// GetRegistrationPeriods(ctx context.Context, semesterID int32) ([]*dto.RegistrationPeriodsRes, error)

	// Lấy hết danh sách đợt đăng ký
	GetRegistrationPeriods(ctx context.Context) ([]*dto.RegistrationPeriodsRes, error)

	// Điều chỉnh kết quả đăng ký
	AdjustRegistration(ctx context.Context, resultID int32, classID int32, subjectID int32) (*dto.RegistrationResult, error)

	// Lấy dữ liệu form đăng ký môn học
	GetCourseRegistrationFormData(ctx context.Context, studentID string) (*dto.RegistrationForm, error)

	// Lấy kết quả đăng ký theo học kỳ
	GetRegistrationResults(ctx context.Context, semesterID int32) ([]*dto.RegistrationResult, error)

	// Xác nhận kết quả đăng ký
	ConfirmRegistrationResults(ctx context.Context, confirmationRequest *dto.ConfirmationRequest) error

	// Xóa kết quả đăng ký
	DeleteRegistrationResult(ctx context.Context, resultID int32, subjectCode string) error

	// Đăng ký vào nhóm lớp môn học cụ thể
	// RegisterForClass(ctx context.Context, studentID int32, classID int32, subjectID int32) (*dto.RegistrationResult, error)

	// Lấy lịch sử đăng ký của sinh viên
	// GetRegistrationHistory(ctx context.Context, studentID int32) ([]*dto.RegistrationHistoryItem, error)

	// Lấy thời khóa biểu dự kiến
	// GetProvisionalSchedule(ctx context.Context, studentID int33) ([]*dto.ScheduleItem, error)

	// Lấy kết quả đăng ký hiện tại
	GetCurrentRegistrationResults(ctx context.Context, studentID string) ([]*dto.RegistrationResult, error)

	// Lấy lịch đăng ký theo đợt và sinh viên
	GetRegistrationSchedule(ctx context.Context, periodID int32, studentID string) (*dto.RegistrationSchedule, error)

	// Lấy môn học đã đăng ký theo đợt
	GetRegisteredSubjects(ctx context.Context, periodID int32, studentID string) ([]*dto.RegisteredSubject, error)

	// Lấy lịch đăng ký theo ID đợt
	GetRegistrationScheduleById(ctx context.Context, periodID int32) ([]*dto.RegistrationScheduleRes, error)

	// Tạo đợt đăng ký
	CreateRegistrationPeriod(ctx context.Context, req *dto.CreateRegistrationPeriodReq) (*dto.RegistrationPeriodsRes, error)

	// Tạo học kỳ
	CreateSemester(ctx context.Context, req *dto.CreateSemesterReq) (*dto.CreateSemesterRes, error)

    // Mở đợt đăng ký
    OpenRegistrationPeriod(ctx context.Context, periodID int32) error

	// Đóng đợt đăng ký
	CloseRegistrationPeriod(ctx context.Context, periodID int32) error

	// Lấy đợt đăng ký theo ID
	GetRegistrationPeriodById(ctx context.Context, periodID int32) (*dto.RegistrationPeriodsRes, error)

	// Lấy danh sách lớp học mà sinh viên đã đăng ký trong một đợt cụ thể
	GetStudentRegisteredClassesInPeriod(ctx context.Context, studentID string, periodID int32) ([]*dto.DetailedClassInfo, error)
}
