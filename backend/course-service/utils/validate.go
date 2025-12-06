package utils

import (
	"errors"
	"regexp"
)

var studentIDRe = regexp.MustCompile(`^[0-9]{7}$`)

// ValidateStudentID checks basic format rules for student IDs.
// Adjust the regex to match your real student ID rules.
func ValidateStudentID(id string) error {
    if id == "" {
        return errors.New("studentID is required")
    }
    if !studentIDRe.MatchString(id) {
        return errors.New("invalid studentID format")
    }
    return nil
}
