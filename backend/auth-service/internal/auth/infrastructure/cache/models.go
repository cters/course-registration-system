package cache

type UserSessionData struct {
	SessionToken string
	UserID       int32
	UserAccount  string
	UserName     string
	UserEmail    string
	UserPhone    string
	StudentID   string
	Status       string
	CreatedAt    int64
}

type CacheableUserProfile struct {
	UserID           int32  `json:"user_id"`
	UserAccount      string `json:"user_account"`
	UserEmail        string `json:"user_email"`
	UserName         string `json:"user_name"`
	UserPhone        string `json:"user_phone"`
	UserGender       int16  `json:"user_gender"`
	UserAddress      string `json:"user_address"`
	UserStatus       string `json:"user_status"`
	UserIdentityCard string `json:"user_identity_card"`
	UserNationality  string `json:"user_nationality"`
	UserEthnicity    string `json:"user_ethnicity"`
	UserReligion     string `json:"user_religion"`
	UserIsForeign    bool   `json:"user_is_foreign"`
	StudentID        string `json:"student_id"`
}

type CacheableStudentFacts struct {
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
	MaxCredits              int32   `json:"max_credits"`
	StudentProgram          string  `json:"student_program"`
	WarningCount            int32   `json:"student_warning_count"`
	PriorityGroup           int32   `json:"student_priority_group"`
	HasMilitaryEducation    bool    `json:"has_military_education"`
	HasPhysicalEducation    bool    `json:"has_physical_education"`
}
