package service

import (
	"fmt"
	"regexp"
	"strings"
	"unicode/utf8"
)

const (
	DefaultMaxMessageLength = 2000
	MinMessageLength        = 1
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

type SanitizeResult struct {
	Message  string
	Warnings []string
}

// SanitizeUserMessage validates and sanitizes message, truncating to maxLen runes (use DefaultMaxMessageLength if 0).
func SanitizeUserMessage(message string, maxLen int) (*SanitizeResult, error) {
	if maxLen <= 0 {
		maxLen = DefaultMaxMessageLength
	}
	trimmed := strings.TrimSpace(message)

	if utf8.RuneCountInString(trimmed) < MinMessageLength {
		return nil, fmt.Errorf("message is empty")
	}

	result := &SanitizeResult{}
	if utf8.RuneCountInString(trimmed) > maxLen {
		runes := []rune(trimmed)
		trimmed = string(runes[:maxLen])
		result.Warnings = append(result.Warnings, fmt.Sprintf("message truncated from %d to %d characters", len(runes), maxLen))
	}

	for _, pattern := range promptInjectionPatterns {
		if pattern.MatchString(trimmed) {
			return nil, fmt.Errorf("message contains disallowed content")
		}
	}

	cleaned := strings.Map(func(r rune) rune {
		if r == '\n' || r == '\t' || r == '\r' {
			return r
		}
		if r < 32 {
			return -1
		}
		return r
	}, trimmed)

	result.Message = cleaned
	return result, nil
}
