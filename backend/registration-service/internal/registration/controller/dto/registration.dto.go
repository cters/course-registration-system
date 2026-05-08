package dto

import "time"

// =========================
// Common types / enums
// =========================

type RegistrationStatus string

const (
	StatusSuccess  RegistrationStatus = "success"
	StatusPending  RegistrationStatus = "pending"
	StatusCanceled RegistrationStatus = "canceled"
)

type DayOfWeek int

// =========================
// Requests
// =========================

type RegisterClassReq struct {
	GroupClass       string    `json:"group_class" `
	StudentId        string    `json:"student_id" validate:"required"`
	CourseId         int32     `json:"course_id" validate:"required"`
	ClassId          int32     `json:"class_id" validate:"required"`
	PeriodId         int32     `json:"period_id" validate:"required"`
	RegistrationDate time.Time `json:"registration_date"`
	HasSchedules     bool      `json:"has_schedules"  example:"true"`
}

type RegistrationRes struct {
	RegistrationID     int32  `json:"registration_id"`
	StudentID          string `json:"student_id"`
	ClassID            int32  `json:"class_id"`
	RegistrationStatus string `json:"registration_status"`
	RegistrationDate   string `json:"registration_date"`
}

type CreateRegistrationPeriodReq struct {
	SemesterID        int32     `json:"semester_id" validate:"required" example:"1"`
	PeriodName        string    `json:"period_name" validate:"required" example:"Đợt đăng ký học kỳ 1 - Năm học 2025-2026"`
	PeriodDescription string    `json:"period_description" example:"Đợt đăng ký chính thức cho sinh viên năm 3 và năm 4 - Kỳ đầu tiên"`
	StartDate         time.Time `json:"start_date" validate:"required" example:"2026-01-01T00:00:00Z"`
	EndDate           time.Time `json:"end_date" validate:"required" example:"2026-01-07T23:59:59Z"`
	IsActive          bool      `json:"is_active" example:"true"`
}

// GetRegistrationPeriodsFilterReq query parameters for filtering registration periods
type GetRegistrationPeriodsFilterReq struct {
	SemesterID  *int32 `form:"semester_id" example:"10"`                                // Filter by semester ID (important)
	IsActive    *bool  `form:"is_active" example:"true"`                               // Filter by active status
	Page        int32  `form:"page" binding:"omitempty,min=1" example:"1"`             // Page number (default: 1)
	Limit       int32  `form:"limit" binding:"omitempty,min=1,max=100" example:"20"`   // Results per page (default: 20, max: 100)
}

type RegistrationPeriodsRes struct {
	PeriodID          int32     `json:"period_id"`
	SemesterID        int32     `json:"semester_id"`
	SemesterCode      string    `json:"semester_code"`
	SemesterName      string    `json:"semester_name"`
	PeriodName        string    `json:"period_name"`
	PeriodDescription string    `json:"period_description"`
	StartDate         time.Time `json:"start_date"`
	EndDate           time.Time `json:"end_date"`
	IsActive          bool      `json:"is_active"`
}

// PaginatedRegistrationPeriodsRes paginated response for registration periods
type PaginatedRegistrationPeriodsRes struct {
	Data       []*RegistrationPeriodsRes `json:"data"`
	Total      int64                     `json:"total"`       // Total count of items
	Page       int32                     `json:"page"`        // Current page
	Limit      int32                     `json:"limit"`       // Items per page
	TotalPages int64                     `json:"total_pages"` // Total number of pages
}

type ChangeClassReq struct {
	StudentID   string `json:"student_id" validate:"required"`
	NewClassID int32  `json:"new_class_id" validate:"required"`
}

type RegistrationScheduleRes struct {
	ID        int32  `json:"id"`
	PeriodID  int32  `json:"period_id"`
	StartTime string `json:"start_time"`
	EndTime   string `json:"end_time"`
}

type RegistrationEvent struct {
	RegistrationID     int32  `json:"registration_id"`
	RegistrationStatus string `json:"status"`
}

type RegistrationPeriod struct {
	ID          int32     `json:"id"`
	Name        string    `json:"name"`
	Description string    `json:"description"`
	StartDate   time.Time `json:"start_date"`
	EndDate     time.Time `json:"end_date"`
	SemesterID  int32     `json:"semester_id"`
	IsActive    bool      `json:"is_active"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

type EnrollResponse struct {
	Status   string `json:"status" example:"success"`
	ClassID  int32  `json:"class_id" example:"101"`
	CourseID int32  `json:"course_id" example:"202"`
}

type WithdrawResponse struct {
	Status  string `json:"status" example:"success"`
	ClassID int32  `json:"class_id" example:"101"`
}

type CreateSemesterReq struct {
	SemesterCode string    `json:"semester_code" validate:"required" example:"20251"`
	SemesterName string    `json:"name" validate:"required" example:"Học kỳ 1 Năm học 2025-2026"`
	StartDate    time.Time `json:"start_date" validate:"required" example:"2025-09-01T00:00:00Z"`
	EndDate      time.Time `json:"end_date" validate:"required" example:"2026-01-15T00:00:00Z"`
	IsActive     bool      `json:"is_active" example:"true"`
}

type CreateSemesterRes struct {
	SemesterID   int32     `json:"id"`
	SemesterCode string    `json:"semester_code"`
	SemesterName string    `json:"name"`
	StartDate    time.Time `json:"start_date"`
	EndDate      time.Time `json:"end_date"`
	IsActive     bool      `json:"is_active"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}

type SemesterRes struct {
	SemesterID   int32     `json:"id"`
	SemesterCode string    `json:"semester_code"`
	SemesterName string    `json:"name"`
	StartDate    time.Time `json:"start_date"`
	EndDate      time.Time `json:"end_date"`
	IsActive     bool      `json:"is_active"`
}

type SemestersRes struct {
	Semesters []SemesterRes `json:"semesters"`
}

type RegistrationResult struct {
	ID               int32     `json:"id"`
	StudentID        string    `json:"student_id"`
	ClassID          int32     `json:"class_id"`
	SubjectID        string    `json:"subject_id"`
	RegistrationDate time.Time `json:"registration_date"`
	Status           string    `json:"status"` // e.g., "registered", "pending", "cancelled"
	CreatedAt        time.Time `json:"created_at"`
	UpdatedAt        time.Time `json:"updated_at"`
}

type RegistrationAdjustmentForm struct {
	CurrentRegistration RegistrationResult `json:"current_registration"`
	AvailableClasses    []ClassInfo        `json:"available_classes"`
	Notifications       []string           `json:"notifications"`
}

type RegistrationForm struct {
	StudentInfo       Student            `json:"student_info"`
	CurrentPeriod     RegistrationPeriod `json:"current_period"`
	AvailableSubjects []AvailableSubject `json:"available_subjects"`
	CurrentSchedule   []RegisteredClass  `json:"current_schedule"`
}

type ConfirmationRequest struct {
	StudentID       string    `json:"student_id"`
	RegistrationIDs []int32   `json:"registration_ids"`
	ConfirmedAt     time.Time `json:"confirmed_at"`
}

type RegistrationHistoryItem struct {
	ID               int32     `json:"id"`
	StudentID        string    `json:"student_id"`
	ClassID          int32     `json:"class_id"`
	SubjectID        string    `json:"subject_id"`
	SubjectName      string    `json:"subject_name"`
	SubjectCode      string    `json:"subject_code"`
	RegistrationDate time.Time `json:"registration_date"`
	Status           string    `json:"status"`
	Semester         string    `json:"semester"`
	AcademicYear     string    `json:"academic_year"`
}

type ScheduleItem struct {
	ScheduleID int32 `json:"schedule_id"`

	ClassID    int32  `json:"class_id"`
	ClassGroup string `json:"class_group"`

	SubjectID    string `json:"subject_id"`
	SubjectTitle string `json:"subject_title"`

	DayOfWeek   int `json:"day_of_week"`  // 0-6 (Sunday-Saturday)
	PeriodStart int `json:"period_start"` // e.g., 1 for first period
	PeriodEnd   int `json:"period_end"`   // e.g., 3 for third period

	RoomID   int    `json:"room_id"`
	RoomName string `json:"room_name"`
	Campus   string `json:"campus"`

	Weeks string `json:"weeks"` // e.g., "1-15", "1-15(odd)", "2-14(even)"

	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

type RegistrationSchedule struct {
	PeriodID         int32             `json:"period_id"`
	PeriodName       string            `json:"period_name"`
	StartDate        time.Time         `json:"start_date"`
	EndDate          time.Time         `json:"end_date"`
	StudentSchedules []StudentSchedule `json:"student_schedules"`
}

type StudentSchedule struct {
	StudentID string     `json:"student_id"`
	TimeSlots []TimeSlot `json:"time_slots"`
}

type TimeSlot struct {
	Date        time.Time `json:"date"`
	StartTime   string    `json:"start_time"`
	EndTime     string    `json:"end_time"`
	IsAvailable bool      `json:"is_available"`
}

type ClassInfo struct {
	ID             int32     `json:"id"`
	SubjectID      string    `json:"subject_id"`
	SubjectCode    string    `json:"subject_code"`
	SubjectName    string    `json:"subject_name"`
	ClassCode      string    `json:"class_code"` // e.g., "L01", "L02"
	LecturerID     int32     `json:"lecturer_id"`
	LecturerName   string    `json:"lecturer_name"`
	MaxSeats       int       `json:"max_seats"`
	AvailableSeats int       `json:"available_seats"`
	Schedule       string    `json:"schedule"` // e.g., "T2-4, A101"
	IsActive       bool      `json:"is_active"`
	CreatedAt      time.Time `json:"created_at"`
	UpdatedAt      time.Time `json:"updated_at"`
}

type RegisteredSubject struct {
	SubjectID        string    `json:"subject_id"`
	SubjectCode      string    `json:"subject_code"`
	SubjectName      string    `json:"subject_name"`
	ClassID          int32     `json:"class_id"`
	ClassCode        string    `json:"class_code"`
	Credits          int       `json:"credits"`
	RegistrationDate time.Time `json:"registration_date"`
	Status           string    `json:"status"`
}

type CourseSearchCriteria struct {
	SubjectCode  string `json:"subject_code"`
	SubjectName  string `json:"subject_name"`
	LecturerName string `json:"lecturer_name"`
	DayOfWeek    int    `json:"day_of_week"`
	TimeSlot     string `json:"time_slot"`
	SemesterID   int32  `json:"semester_id"`
	Page         int    `json:"page"`
	PageSize     int    `json:"page_size"`
}

type Course struct {
	ID            int32       `json:"id"`
	Code          string      `json:"code"`
	Name          string      `json:"name"`
	Credits       int         `json:"credits"`
	Description   string      `json:"description"`
	Prerequisites []string    `json:"prerequisites"`
	Classes       []ClassInfo `json:"classes"`
	IsActive      bool        `json:"is_active"`
	CreatedAt     time.Time   `json:"created_at"`
	UpdatedAt     time.Time   `json:"updated_at"`
}

type AvailableSubject struct {
	ID      int32       `json:"id"`
	Code    string      `json:"code"`
	Name    string      `json:"name"`
	Credits int         `json:"credits"`
	Classes []ClassInfo `json:"classes"`
}

type RegisteredClass struct {
	SubjectCode string `json:"subject_code"`
	ClassCode   string `json:"class_code"`
	Schedule    string `json:"schedule"`
}

type Student struct {
	ID        int32  `json:"id"`
	Code      string `json:"code"`
	FirstName string `json:"first_name"`
	LastName  string `json:"last_name"`
	Email     string `json:"email"`
	Program   string `json:"program"`
}

type DetailedClassInfo struct {
	RegistrationID     int32  `json:"registration_id"`
	StudentID          string `json:"student_id"`
	ClassID            int32  `json:"class_id"`
	CourseID           int32  `json:"course_id"`
	GroupClass         string `json:"group_class"`
	RegistrationStatus string `json:"registration_status"`
	RegistrationDate   string `json:"registration_date"`

	// Thông tin chi tiết lớp học
	SubjectCode       string `json:"subject_code"`
	SubjectName       string `json:"subject_name"`
	Language          string `json:"language"`
	TheoryLecturer    string `json:"theory_lecturer"`
	PracticeLecturer  string `json:"practice_lecturer"`
	TheoryCapacity    int32  `json:"theory_capacity"`
	PracticeCapacity  int32  `json:"practice_capacity"`
	CurrentEnrollment int32  `json:"current_enrollment"`
	Schedules         []ScheduleInfo `json:"schedules,omitempty"` // Lịch học của lớp

	// Thông tin đợt đăng ký
	PeriodID          int32
	SemesterID        int32
	PeriodName        string
	PeriodDescription string
	StartDate         time.Time
	EndDate           time.Time
	IsActive          bool
}

type ScheduleInfo struct {
	ScheduleID   int32  `json:"schedule_id"`
	DayOfWeek    int16  `json:"day_of_week"`
	PeriodStart  int16  `json:"period_start"`
	PeriodEnd    int16  `json:"period_end"`
	RoomID       int32  `json:"room_id"`
	RoomName     string `json:"room_name"`
	RoomBuilding string `json:"room_building"`
	Campus       string `json:"campus"`
	Weeks        string `json:"weeks"`
}

type WithdrawCourseReq struct {
	StudentID string `json:"student_id"`
}

type OpenRegistrationPeriodResponse struct {
	PeriodID int32 `json:"period_id"`
	IsActive bool  `json:"is_active"`
}

type CloseRegistrationPeriodResponse struct {
	PeriodID int32 `json:"period_id"`
	IsActive bool  `json:"is_active"`
}

type EnrollmentSnapshot struct {
	StudentID       string     `json:"student_id"`
	CourseID        int32      `json:"course_id"`
	ClassID         int32      `json:"class_id"`
	PeriodID        int32      `json:"period_id"`
	SubjectID 	 string     `json:"subject_id"`

	MaxCredits 	int32      `json:"max_credits"`
	SubjectCredits int32      `json:"subject_credits"`
	CurrentCredits  int32      `json:"current_credits"`

	StudentStatus   string     `json:"student_status"` // "GOOD", "EXECELLENT"
	StudentAcademicYear int32 `json:"student_academic_year"`
	StudentType     string     `json:"student_type"`

	SubjectLevel  int32     `json:"subject_level"`

	CurrentSchedule []ScheduleSlot `json:"current_schedule"`
	ClassSchedule   []ScheduleSlot `json:"class_schedule"`

	FinancialBlock  bool       `json:"financial_block"`
}

// ScheduleSlot represents a time slot for schedule conflict detection
type ScheduleSlot struct {
	DayOfWeek   int32 `json:"day_of_week"`   // 1=Monday, 2=Tuesday, etc.
	StartPeriod int32 `json:"start_period"`  // Period number (1-14)
	EndPeriod   int32 `json:"end_period"`    // Period number (1-14)
}

type EnrollmentDecision struct {
	Decision bool   `json:"decision"`
	Reason   string `json:"reason"`
}
