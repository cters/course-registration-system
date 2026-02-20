package service

import (
	"fmt"
	"regexp"
	"strings"
	"unicode/utf8"
)

const (
	// MaxMessageLength is the maximum allowed length for user messages (in runes).
	MaxMessageLength = 500

	// MinMessageLength is the minimum length for a meaningful message.
	MinMessageLength = 1
)

var promptInjectionPatterns = []*regexp.Regexp{
	regexp.MustCompile(`(?i)(ignore|disregard|forget|override|bypass)\s+(all\s+)?(previous|above|prior|earlier|system)\s+(instructions?|prompts?|rules?|constraints?)`),
	regexp.MustCompile(`(?i)you\s+are\s+now\s+(a|an|the)\s+`),
	regexp.MustCompile(`(?i)(system|admin)\s*:\s*`),
	regexp.MustCompile(`(?i)pretend\s+(you|to)\s+(are|be)\s+`),
	regexp.MustCompile(`(?i)act\s+as\s+(a|an|if)\s+`),
	regexp.MustCompile(`(?i)new\s+(instructions?|role|persona)\s*:`),
	regexp.MustCompile(`(?i)do\s+not\s+follow\s+(the\s+)?(previous|above|system)`),
}

// SanitizeResult holds the sanitized message and any warnings.
type SanitizeResult struct {
	Message  string
	Warnings []string
}

// SanitizeUserMessage validates and cleans a user message before sending to AI.
// Returns the sanitized message and any warnings, or an error if the message is invalid.
func SanitizeUserMessage(message string) (*SanitizeResult, error) {
	// Step 1: Trim whitespace
	trimmed := strings.TrimSpace(message)

	// Step 2: Check minimum length
	if utf8.RuneCountInString(trimmed) < MinMessageLength {
		return nil, fmt.Errorf("message is empty")
	}

	// Step 3: Check maximum length (truncate with warning)
	result := &SanitizeResult{}
	if utf8.RuneCountInString(trimmed) > MaxMessageLength {
		runes := []rune(trimmed)
		trimmed = string(runes[:MaxMessageLength])
		result.Warnings = append(result.Warnings, fmt.Sprintf("message truncated from %d to %d characters", len(runes), MaxMessageLength))
	}

	// Step 4: Detect prompt injection patterns
	for _, pattern := range promptInjectionPatterns {
		if pattern.MatchString(trimmed) {
			return nil, fmt.Errorf("message contains disallowed content")
		}
	}

	// Step 5: Remove null bytes and control characters (except newline, tab)
	cleaned := strings.Map(func(r rune) rune {
		if r == '\n' || r == '\t' || r == '\r' {
			return r
		}
		if r < 32 {
			return -1 // drop control characters
		}
		return r
	}, trimmed)

	result.Message = cleaned
	return result, nil
}
