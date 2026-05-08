package entity

type StudentEnrollmentFacts struct {
UserID                  int32   `json:"user_id"`
StudentID               string  `json:"student_id"`
UserAccount             string  `json:"user_account"`
UserEmail               string  `json:"user_email"`
UserStatus              string  `json:"user_status"` 
UserIsForeign           bool    `json:"user_is_foreign"`
DepartmentID            int32   `json:"department_id"`
DepartmentCode          string  `json:"department_code"`
DepartmentName          string  `json:"department_name"`
StudentType             string  `json:"student_type"`
AcademicStatus          string  `json:"academic_status"`
AcademicYear            int32   `json:"academic_year"`
StudentAcademicLevel    string  `json:"student_academic_level"`
HasEnglishCertificate   bool    `json:"has_english_certificate"`
HasItCertificate        bool    `json:"has_it_certificate"`
StudentGPA              float64 `json:"student_gpa"`
StudentCredit           int32   `json:"student_credit"`
MaxCredits              int32   `json:"student_max_credits"`
StudentProgram          string  `json:"student_program"`
WarningCount            int32   `json:"student_warning_count"`
PriorityGroup           int32   `json:"student_priority_group"`
HasMilitaryEducation    bool    `json:"has_military_education"`
HasPhysicalEducation    bool    `json:"has_physical_education"`
}
