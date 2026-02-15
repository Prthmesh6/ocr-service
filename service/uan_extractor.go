package service

import (
	"regexp"
	"strings"

	"ocr-service/models"
)

// UANExtractor handles UAN documents
type UANExtractor struct{}

func (u *UANExtractor) Extract(text string) models.GenericDocumentResponse {

	fields := make(map[string]string)

	score := 0.0

	// UAN number
	uanRegex := regexp.MustCompile(`\b\d{12}\b`)
	uan := uanRegex.FindString(text)
	if uan != "" {
		fields["uan_number"] = uan
		score += 0.4
	}

	// Date
	dateRegex := regexp.MustCompile(`\b\d{2}\.\d{2}\.\d{4}\b`)
	date := dateRegex.FindString(text)
	if date != "" {
		fields["printed_on"] = date
		score += 0.2
	}

	// Name logic
	lines := strings.Split(text, "\n")
	for i, line := range lines {
		line = strings.TrimSpace(line)

		if line == "Name" && i > 0 {
			fields["name"] = strings.TrimSpace(lines[i-1])
			score += 0.2
		}

		if strings.Contains(line, "Father") && i > 0 {
			fields["father_name"] = strings.TrimSpace(lines[i-1])
			score += 0.2
		}
	}

	return models.GenericDocumentResponse{
		DocumentType:    "UAN_CARD",
		ExtractedFields: fields,
		ConfidenceScore: score,
	}
}
