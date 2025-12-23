package dto

// CreateAccountReq yêu cầu đăng ký tài khoản
type CreateAccountReq struct {
	Email        string `json:"email" example:"user@example.com" validate:"required,email"`
	Password     string `json:"password" example:"StrongP@ss1" validate:"required,min=6,max=50"`
	Phone        string `json:"phone" example:"0987654321" validate:"omitempty,min=10,max=15"`
	Role         string `json:"role" example:"user" validate:"required,oneof=admnin operator instructor student guest"`
	Name         string `json:"name" example:"Nguyen Van A" validate:"required,min=3,max=50"`
	IdentityCard string `json:"identity_card" example:"001234567890" validate:"required,len=12"`
	Gender       int16  `json:"gender" example:"1" validate:"omitempty,min=0,max=1"`
	Address      string `json:"address" example:"123 Main St" validate:"omitempty,max=255"`
	Nationality  string `json:"nationality" example:"Vietnamese" validate:"omitempty,max=50"`
	Ethnicity    string `json:"ethnicity" example:"Kinh" validate:"omitempty,max=50"`
	Religion     string `json:"religion" example:"None" validate:"omitempty,max=50"`
	IsForeign    bool   `json:"is_foreign" example:"false" validate:"omitempty"`
}

type CreateAccountRes struct {
	UserID      int32  `json:"id" example:"123"`
	UserAccount string `json:"account" example:"user123"`
	Username    string `json:"name" example:"Nguyen Van A"`
	UserEmail   string `json:"email" example:"example1@hcmut.edu.vn"`
	UserPhone   string `json:"phone" example:"0987654321"`
	StudentID   string `json:"student_id" example:"2212001"`
}

type MessageRes struct {
	Message string `json:"message" example:"Logout successfully"`
}

// UserLoginReq yêu cầu đăng nhập người dùng
type UserLoginReq struct {
	Email    string `json:"email" example:"student1@hcmut.edu.vn" validate:"required,email"`
	Password string `json:"password" example:"student1" validate:"required,min=6,max=50"`
}

// UserLoginRes phản hồi khi đăng nhập thành công
type UserLoginRes struct {
	UserID      int32  `json:"id" example:"123"`
	UserAccount string `json:"account" example:"user123"`
	Username    string `json:"name" example:"Nguyen Van A"`
	UserEmail   string `json:"email" example:"user@example.com"`
	UserPhone   string `json:"phone" example:"0987654321"`
	StudentID   string `json:"student_id " example:"2212001"`
	Token       string `json:"token" example:"eyJhbGciOi..."` // truncated JWT
}

// GetUserByIdRes phản hồi khi lấy thông tin người dùng theo ID
type GetUserByIdRes struct {
	UserID      int32  `json:"id" example:"123"`
	UserAccount string `json:"account" example:"user123"`
	Username    string `json:"name" example:"Nguyen Van A"`
	UserEmail   string `json:"email" example:"user@example.com"`
	UserPhone   string `json:"phone" example:"0987654321"`
	StudentID   string `json:"student_id" example:"S12345678"`
	// Role        string `json:"role" example:"student"`
}

type MeRes struct {
	UserID      int64  `json:"user_id"`
	UserAccount string `json:"user_account"`
	Username    string `json:"username"`
	UserEmail   string `json:"user_email"`
	UserPhone   string `json:"user_phone"`
	StudentID   string `json:"student_id"`
}
