package dto

// CreateCourseReq đại diện cho request tạo một học phần (course) mới.
type CreateCourseReq struct {
	SubjectID     string `json:"subject_id" validate:"required"`           // ID của môn học
	SemesterID    int32 `json:"semester_id" validate:"required"`          // Học kỳ (VD: "2025-1")
}

// CreateCourseRes đại diện cho response sau khi tạo học phần thành công.
type CreateCourseRes struct {
	CourseID int32 `json:"course_id"` // ID của học phần vừa được tạo
	SubjectID    string `json:"subject_id"`          // ID của môn học
	SemesterID   int32 `json:"semester_id"`        // Học kỳ
}

// GetCourseBySubjectIdAndTermReq là request để lấy danh sách học phần theo môn học và học kỳ.
type GetCourseBySubjectIdAndTermReq struct {
	SubjectID string `json:"subject_id" validate:"required"` // ID của môn học
	Term      string `json:"term" validate:"required"`       // Học kỳ (VD: "2025-1")
}

// GetCourseBySubjectIdAndTermRes là response chứa danh sách các học phần theo môn học và học kỳ.
type GetCourseBySubjectIdAndTermRes struct {
	Courses []SearchCourseBySubjectIdAndTerm `json:"courses"` // Danh sách các học phần tương ứng
}

type SearchCourseBySubjectIdAndTerm struct {
	CourseID      int32
	SemesterID int32
	SubjectID     string
	SubjectTitle  string
	SubjectCredit int32
}

// Course đại diện cho thông tin chi tiết của một học phần.
type Course struct {
	CourseID          int32  `json:"course_id"`            // ID của học phần
	SubjectID         string `json:"subject_id"`           // ID của môn học
	SemesterID    int32 `json:"semester_id"`          // Học kỳ
}

type Courses []Course 

// GetCourseByIdRes là response trả về chi tiết học phần theo CourseID.
type GetCourseByIdRes struct {
	CourseID          int32  `json:"course_id"`            // ID của học phần
	SubjectID         string `json:"subject_id"`           // ID của môn học
	SemesterID    int32 `json:"semester_id"`          // Học kỳ
}


type GetFullCourseInfoByIdRes struct {
	CourseID          int32  `json:"course_id"`
	SubjectID         string `json:"subject_id"`
	SemesterID    int32 `json:"semester_id"`
	SubjectTitle      string `json:"subject_title"`
	SubjectCredit     int32 `json:"subject_credit"`
	SubjectNote       string `json:"subject_note"`
}

// UpdateCourseReq đại diện cho request cập nhật thông tin một học phần.
type UpdateCourseReq struct {
	CourseID          int32  `json:"course_id" validate:"required"`              // ID của học phần
	SubjectID         string `json:"subject_id" validate:"required"`             // ID của môn học
	SemesterID    int32 `json:"semester_id" validate:"required"`            // Học kỳ
}

// UpdateCourseRes đại diện cho response sau khi cập nhật học phần thành công.
type UpdateCourseRes struct {
	CourseID          int32  `json:"course_id"`           // ID của học phần
	SubjectID         string `json:"subject_id"`          // ID của môn học
	SemesterID    int32 `json:"semester_id"`         // Học kỳ
}

// DeleteCourseReq là request dùng để xóa một học phần theo CourseID.
type DeleteCourseReq struct {
	CourseID int32 `json:"course_id" validate:"required"` // ID của học phần cần xóa
}

type SearchSubjectRes struct {
	SubjectID     string `json:"subject_id"`
	SubjectTitle  string `json:"subject_title"`
	SubjectCredit int16  `json:"subject_credit"`
	SubjectNote   string `json:"subject_note"`
}