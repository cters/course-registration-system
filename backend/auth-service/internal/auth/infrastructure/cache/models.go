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

type CacheableUserLoginInfo struct {
	UserID           int32  `json:"user_id"`
	UserAccount      string `json:"user_account"`
	UserEmail        string `json:"user_email"`
	UserName         string `json:"user_name"`
	UserPhone        string `json:"user_phone"`
	UserPassword     string `json:"user_password"`
	UserSalt         string `json:"user_salt"`
	UserStatus       string `json:"user_status"`
	StudentID        string `json:"student_id"`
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
	StudentID             string `json:"student_id"`
	HasEnglishCertificate bool   `json:"has_english_certificate"`
	AcademicYear          int32  `json:"academic_year"`
	StudentType           string `json:"student_type"`
	MaxCredits            int32  `json:"max_credits"`
}
