package domain

import (
	"regexp"
	"strings"
)

var nonDigitPattern = regexp.MustCompile(`[^\d]`)

// NormalizePhone sanitizes raw input into the numeric MSISDN format
// (no leading '+') expected by the WhatsApp Cloud API.
func NormalizePhone(raw string) string {
	cleaned := nonDigitPattern.ReplaceAllString(raw, "")
	if cleaned == "" {
		return ""
	}

	// Local Pakistani numbers (03xxxxxxxxx) are dialed with a trunk prefix;
	// WhatsApp requires the country code (923xxxxxxxxx) instead.
	if strings.HasPrefix(cleaned, "0") && len(cleaned) == 11 {
		cleaned = "92" + cleaned[1:]
	}

	return cleaned
}
