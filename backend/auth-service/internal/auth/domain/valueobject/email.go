package valueobject

import (
	"fmt"
	"regexp"
	"strings"
)

// Email represents a validated and normalised email address in the domain.
type Email struct {
	value string
}

var emailRegex = regexp.MustCompile(`^[a-zA-Z0-9._%+\-]+@[a-zA-Z0-9.\-]+\.[a-zA-Z]{2,}$`)

// NewEmail validates and normalises a raw email string.
func NewEmail(raw string) (Email, error) {
	raw = strings.TrimSpace(raw)
	raw = strings.ToLower(raw)
	if raw == "" {
		return Email{}, fmt.Errorf("email is required")
	}
	if len(raw) > 255 {
		return Email{}, fmt.Errorf("email is too long")
	}
	if !emailRegex.MatchString(raw) {
		return Email{}, fmt.Errorf("invalid email format")
	}
	return Email{value: raw}, nil
}

func (e Email) String() string {
	return e.value
}

// UserAccountFromEmail generates a username from an email according to domain rules.
// This keeps the rule in the domain instead of scattering it in application services.
func UserAccountFromEmail(e Email) string {
	localPart := strings.SplitN(e.value, "@", 2)[0]
	localPart = strings.ToLower(localPart)
	if len(localPart) > 32 {
		localPart = localPart[:32]
	}
	return localPart
}


