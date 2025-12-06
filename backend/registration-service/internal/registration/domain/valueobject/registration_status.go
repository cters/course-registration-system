package valueobject

// RegistrationStatus là value object đại diện cho trạng thái đăng ký trong domain.
type RegistrationStatus string

const (
	// NOTE: values are aligned with database and HTTP layer: 'pending', 'success', 'canceled'.
	StatusPending  RegistrationStatus = "pending"
	StatusApproved RegistrationStatus = "success"
	StatusRejected RegistrationStatus = "rejected"
	StatusCanceled RegistrationStatus = "canceled"
)

func (s RegistrationStatus) String() string {
	return string(s)
}

// IsFinal cho biết trạng thái này có phải trạng thái kết thúc vòng đời đăng ký không.
func (s RegistrationStatus) IsFinal() bool {
	return s == StatusApproved || s == StatusRejected || s == StatusCanceled
}
