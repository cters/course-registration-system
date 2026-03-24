package entity

type CacheableClassFact struct {
ClassID          int32  `json:"class_id"`
TheoryCapacity   int32  `json:"theory_capacity"`
PracticeCapacity int32  `json:"practice_capacity"`
SubjectID        string `json:"subject_id"`
SubjectCredits   int16  `json:"subject_credits"`
SubjectLevel     int16  `json:"subject_level"`
}

type CacheableSubjectPrereqMask struct {
SubjectID       string   `json:"subject_id"`
BitmaskIndex    int16    `json:"bitmask_index"`
RequiredMask    []uint64 `json:"required_mask"`
ParallelMask    []uint64 `json:"parallel_mask"`
RecommendedMask []uint64 `json:"recommended_mask"`
}

type CacheableStudentPassedMask struct {
StudentID          string   `json:"student_id"`
PassedSubjectsMask []uint64 `json:"passed_subjects_mask"`
PassedSubjectIDs   []string `json:"passed_subject_ids"`
TotalCreditsEarned float64  `json:"total_credits_earned"`
}

type CacheableStudentEnrollmentFacts struct {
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
