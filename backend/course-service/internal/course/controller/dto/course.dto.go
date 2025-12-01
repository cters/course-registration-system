package dto

// CreateCourseReq đại diện cho request tạo một học phần (course) mới.
type CreateCourseReq struct {
	SubjectID     string `json:"subject_id" validate:"required"`           // ID của môn học
	CourseSemester    string `json:"course_semester" validate:"required"`          // Học kỳ (VD: "2025-1")
	CourseCurrentSlot int16  `json:"course_current_slot" validate:"required,min=0"` // Số lượng sinh viên hiện tại
	CourseMaxSlot int16  `json:"course_max_slot" validate:"required,min=1"` // Số lượng sinh viên tối đa
}

// CreateCourseRes đại diện cho response sau khi tạo học phần thành công.
type CreateCourseRes struct {
	CourseID int32 `json:"course_id"` // ID của học phần vừa được tạo
	SubjectID    string `json:"subject_id"`          // ID của môn học
	CourseSemester   string `json:"course_semester"`        // Học kỳ
	CourseCurrentSlot int16  `json:"course_current_slot"` // Số lượng sinh viên hiện tại
	CourseMaxSlot int16  `json:"course_max_slot"`     // Số lượng sinh viên tối đa
}

// GetCourseBySubjectIdAndTermReq là request để lấy danh sách học phần theo môn học và học kỳ.
type GetCourseBySubjectIdAndTermReq struct {
	SubjectID string `json:"subject_id" validate:"required"` // ID của môn học
	Term      string `json:"term" validate:"required"`       // Học kỳ (VD: "2025-1")
}

// GetCourseBySubjectIdAndTermRes là response chứa danh sách các học phần theo môn học và học kỳ.
type GetCourseBySubjectIdAndTermRes struct {
	Courses []Course `json:"courses"` // Danh sách các học phần tương ứng
}

// Course đại diện cho thông tin chi tiết của một học phần.
type Course struct {
	CourseID          int32  `json:"course_id"`            // ID của học phần
	SubjectID         string `json:"subject_id"`           // ID của môn học
	CourseSemester    string `json:"course_semester"`          // Học kỳ
	CourseMaxSlot     int16  `json:"course_max_slot"`      // Số lượng sinh viên tối đa
	CourseCurrentSlot int16  `json:"course_current_slot"`  // Số lượng sinh viên hiện tại đã đăng ký
}

type Courses []Course 

// GetCourseByIdRes là response trả về chi tiết học phần theo CourseID.
type GetCourseByIdRes struct {
	CourseID          int32  `json:"course_id"`            // ID của học phần
	SubjectID         string `json:"subject_id"`           // ID của môn học
	CourseSemester    string `json:"course_semester"`          // Học kỳ
	CourseMaxSlot	 int16  `json:"course_max_slot"`      // Số lượng sinh viên tối đa
	CourseCurrentSlot int16  `json:"course_current_slot"`  // Số lượng sinh viên hiện tại đã đăng ký
}


type GetFullCourseInfoByIdRes struct {
	CourseID          int32  `json:"course_id"`
	SubjectID         string `json:"subject_id"`
	CourseSemester    string `json:"course_semester"`
	CourseMaxSlot     int32  `json:"course_max_slot"`
	CourseCurrentSlot int32  `json:"course_current_slot"`
	SubjectTitle      string `json:"subject_title"`
	SubjectCredit     int32 `json:"subject_credit"`
	SubjectNote       string `json:"subject_note"`
}

// UpdateCourseReq đại diện cho request cập nhật thông tin một học phần.
type UpdateCourseReq struct {
	CourseID          int32  `json:"course_id" validate:"required"`              // ID của học phần
	SubjectID         string `json:"subject_id" validate:"required"`             // ID của môn học
	CourseSemester    string `json:"course_semester" validate:"required"`            // Học kỳ
	CourseMaxSlot     int16  `json:"course_max_slot" validate:"required,min=1"`  // Số lượng sinh viên tối đa
	CourseCurrentSlot int16  `json:"course_current_slot" validate:"required,min=0"` // Số lượng sinh viên hiện tại
}

// UpdateCourseRes đại diện cho response sau khi cập nhật học phần thành công.
type UpdateCourseRes struct {
	CourseID          int32  `json:"course_id"`           // ID của học phần
	SubjectID         string `json:"subject_id"`          // ID của môn học
	CourseSemester    string `json:"course_semester"`         // Học kỳ
	CourseMaxSlot     int16  `json:"course_max_slot"`     // Số lượng sinh viên tối đa
	CourseCurrentSlot int16  `json:"course_current_slot"` // Số lượng sinh viên hiện tại
}

// DeleteCourseReq là request dùng để xóa một học phần theo CourseID.
type DeleteCourseReq struct {
	CourseID int32 `json:"course_id" validate:"required"` // ID của học phần cần xóa
}

type SearchSubjectRes struct {
	SubjectID     string `json:"subject_id"`
	SubjectTitle  string `json:"subject_title"`
	SubjectCredit int16  `json:"subject_credit"`
	SubjectNote   *string `json:"subject_note"`
}