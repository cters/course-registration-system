package entity

// Account là aggregate root đơn giản cho minh hoạ domain logic.
// Ta sẽ thêm một số phương thức domain cơ bản mà không thay đổi behaviour hiện tại.
type Account struct {
	UserID              int32
	UserAccount         string
	UserPassword        string
	UserEmail           string
	UserName            string
	UserPhone           string
	UserSalt            string
	UserGender          int16
	UserAddress         string
	UserStatus          string
	UserIdentityCard    string
	UserNationality     string
	UserEthnicity       string
	UserReligion        string
	UserIsForeign       bool
	StudentID 	   string
}

// ChangeName thể hiện rule đổi tên ở domain layer (ví dụ: trim khoảng trắng).
func (a *Account) ChangeName(newName string) {
	// Ở đây chỉ minh hoạ, thực tế có thể thêm validate độ dài, ký tự hợp lệ,...
	if newName == "" {
		return
	}
	a.UserName = newName
}

