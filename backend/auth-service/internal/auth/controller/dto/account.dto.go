package dto

// CreateAccountReq yêu cầu đăng ký tài khoản
type CreateAccountReq struct {
	Email    string `json:"email" example:"user@example.com" validate:"required,email"`
	Password string `json:"password" example:"StrongP@ss1" validate:"required,min=6,max=50"`
	Phone    string `json:"phone" example:"0987654321" validate:"omitempty,min=10,max=15"`
	Role     string `json:"role" example:"user" validate:"required,oneof=admnin operator instructor student guest"`
	Name     string `json:"name" example:"Nguyen Van A" validate:"required,min=3,max=50"`
}

type CreateAccountRes struct {
	UserID      int32  `json:"id" example:"123"`
	UserAccount string `json:"account" example:"user123"`
	Username    string `json:"name" example:"Nguyen Van A"`
	UserEmail   string `json:"email" example:"example1@hcmut.edu.vn"`
	UserPhone   string `json:"phone" example:"0987654321"`
}

type MessageRes struct {
	Message string `json:"message" example:"Logout successfully"`
}

// UserLoginReq yêu cầu đăng nhập người dùng
type UserLoginReq struct {
	Email    string `json:"email" example:"user@example.com" validate:"required,email"`
	Password string `json:"password" example:"StrongP@ss1" validate:"required,min=6,max=50"`
}

// UserLoginRes phản hồi khi đăng nhập thành công
type UserLoginRes struct {
	UserID      int32  `json:"id" example:"123"`
	UserAccount string `json:"account" example:"user123"`
	Username    string `json:"name" example:"Nguyen Van A"`
	UserEmail   string `json:"email" example:"user@example.com"`
	UserPhone   string `json:"phone" example:"0987654321"`
	Token       string `json:"token" example:"eyJhbGciOi..."` // truncated JWT
}

// GetUserByIdRes phản hồi khi lấy thông tin người dùng theo ID
type GetUserByIdRes struct {
	UserID      int32  `json:"id" example:"123"`
	UserAccount string `json:"account" example:"user123"`
	Username    string `json:"name" example:"Nguyen Van A"`
	UserEmail   string `json:"email" example:"user@example.com"`
	UserPhone   string `json:"phone" example:"0987654321"`
	// Role        string `json:"role" example:"student"`
}

type MeRes struct {
	UserID      int64  `json:"user_id"`
	UserAccount string `json:"user_account"`
	Username    string `json:"username"`
	UserEmail   string `json:"user_email"`
	UserPhone   string `json:"user_phone"`
}
