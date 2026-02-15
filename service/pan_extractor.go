package service

import (
	"regexp"

	"ocr-service/models"
)

// PANExtractor handles PAN cards
type PANExtractor struct{}

func (p *PANExtractor) Extract(text string) models.GenericDocumentResponse {

	fields := make(map[string]string)
	score := 0.0

	// PAN pattern
	panRegex := regexp.MustCompile(`\b[A-Z]{5}[0-9]{4}[A-Z]\b`)
	pan := panRegex.FindString(text)

	if pan != "" {
		fields["pan_number"] = pan
		score += 0.6
	}

	return models.GenericDocumentResponse{
		DocumentType:    "PAN_CARD",
		ExtractedFields: fields,
		ConfidenceScore: score,
	}
}
