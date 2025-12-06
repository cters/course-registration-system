package valueobject

import (
	"fmt"
	"regexp"
	"strings"
)

// Semester đại diện cho học kỳ ở domain layer, ví dụ "2025-1".
// Mục tiêu chính: gom validate/normalize vào một chỗ.
type Semester struct {
	value string
}

// simple pattern: NNN (N là 3 chữ số), ví dụ: 251, 242
var semesterPattern = regexp.MustCompile(`^[0-9]{3}$`)

func NewSemester(raw string) (Semester, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return Semester{}, fmt.Errorf("semester is required")
	}
	if !semesterPattern.MatchString(raw) {
		return Semester{}, fmt.Errorf("invalid semester format, expected NNN")
	}
	return Semester{value: raw}, nil
}

func (s Semester) String() string {
	return s.value
}
