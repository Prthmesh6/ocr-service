// DetectDocumentType decides which extractor to use
package service

import (
	"regexp"
	"strings"
)

// DetectDocumentType decides which extractor to use
func DetectDocumentType(text string) string {

	if strings.Contains(text, "Universal Account Number") {
		return "UAN_CARD"
	}

	// Aadhaar detection
	if strings.Contains(text, "Government of India") ||
		strings.Contains(text, "भारत सरकार") {

		aadhaarRegex := regexp.MustCompile(`\b\d{4}\s?\d{4}\s?\d{4}\b`)
		if aadhaarRegex.MatchString(text) {
			return "AADHAAR_CARD"
		}
	}

	// PAN detection
	panRegex := regexp.MustCompile(`\b[A-Z]{5}[0-9]{4}[A-Z]\b`)
	if panRegex.MatchString(text) {
		return "PAN_CARD"
	}

	return "UNKNOWN"
}
