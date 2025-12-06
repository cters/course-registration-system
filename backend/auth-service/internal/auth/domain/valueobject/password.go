package valueobject

import (
	"fmt"
)

// ValidatePassword enforces a simple password policy at the domain level.
// Hashing/salting remains an infrastructure concern.
func ValidatePassword(raw string) error {
	// var (
	// 	hasUpper bool
	// 	hasLower bool
	// 	hasDigit bool
	// 	hasSymbol bool
	// )

	if len(raw) < 8 {
		return fmt.Errorf("password must be at least 8 characters")
	}

	// for _, r := range raw {
	// 	switch {
	// 	case unicode.IsLower(r):
	// 		hasLower = true
	// 	case unicode.IsDigit(r):
	// 		hasDigit = true
	// 	case unicode.IsPunct(r) || unicode.IsSymbol(r):
	// 		hasSymbol = true
	// 	}
	// }

	// if !hasLower || !hasDigit || !hasSymbol {
	// 	return fmt.Errorf("password must contain upper, lower, digit and symbol")
	// }
	return nil
}


