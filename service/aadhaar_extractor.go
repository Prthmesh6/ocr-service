package service

import (
	"regexp"
	"strings"

	"ocr-service/models"
)

// AadhaarExtractor handles Aadhaar cards
type AadhaarExtractor struct{}

func (a *AadhaarExtractor) Extract(text string) models.GenericDocumentResponse {

	fields := make(map[string]string)
	score := 0.0

	// -------- Aadhaar Number --------
	// Aadhaar format: 12 digits (often grouped as 4-4-4)
	aadhaarRegex := regexp.MustCompile(`\b\d{4}\s?\d{4}\s?\d{4}\b`)
	aadhaar := aadhaarRegex.FindString(text)

	if aadhaar != "" {
		fields["aadhaar_number"] = strings.ReplaceAll(aadhaar, " ", "")
		score += 0.4
	}

	// -------- DOB --------
	dobRegex := regexp.MustCompile(`\b\d{2}/\d{2}/\d{4}\b`)
	dob := dobRegex.FindString(text)

	if dob != "" {
		fields["dob"] = dob
		score += 0.2
	}

	// -------- Gender --------
	if strings.Contains(strings.ToLower(text), "male") {
		fields["gender"] = "Male"
		score += 0.1
	} else if strings.Contains(strings.ToLower(text), "female") {
		fields["gender"] = "Female"
		score += 0.1
	}

	// -------- Name (Basic heuristic) --------
	lines := strings.Split(text, "\n")
	for _, line := range lines {

		line = strings.TrimSpace(line)

		// Skip common keywords
		if line == "" ||
			strings.Contains(line, "Government") ||
			strings.Contains(line, "भारत") ||
			strings.Contains(line, "DOB") ||
			strings.Contains(line, "Male") ||
			strings.Contains(line, "Female") {
			continue
		}

		// Heuristic: Name usually uppercase & not too long
		if len(line) > 5 && len(line) < 40 && strings.ToUpper(line) == line {
			fields["name"] = line
			score += 0.2
			break
		}
	}

	return models.GenericDocumentResponse{
		DocumentType:    "AADHAAR_CARD",
		ExtractedFields: fields,
		ConfidenceScore: score,
	}
}
