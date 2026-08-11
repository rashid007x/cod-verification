package utils

import (
	"regexp"
	"strings"
)

// FormatPhoneNumber sanitizes raw input and ensures E.164 numerical format without '+'
func FormatPhoneNumber(phone string) string {
	// Remove all non-numeric characters
	re := regexp.MustCompile(`[^\d]`)
	cleaned := re.ReplaceAllString(phone, "")

	if cleaned == "" {
		return ""
	}

	// Example default for local Pakistan numbers (03xx -> 923xx)
	if strings.HasPrefix(cleaned, "0") && len(cleaned) == 11 {
		cleaned = "92" + cleaned[1:]
	}

	return cleaned
}
