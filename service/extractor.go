package service

import (
	"regexp"
	"strings"

	"ocr-service/models"
)

// ExtractStructuredData extracts fields from raw OCR text
func ExtractStructuredData(text string) models.StructuredUANResponse {

	// Normalize text
	cleanText := strings.ReplaceAll(text, "\r", "")
	lines := strings.Split(cleanText, "\n")

	var response models.StructuredUANResponse

	// -------- Extract UAN (12 digit number) --------
	uanRegex := regexp.MustCompile(`\b\d{12}\b`)
	uanMatch := uanRegex.FindString(text)
	response.UANNumber = uanMatch

	// -------- Extract Printed Date --------
	dateRegex := regexp.MustCompile(`\b\d{2}\.\d{2}\.\d{4}\b`)
	dateMatch := dateRegex.FindString(text)
	response.PrintedOn = dateMatch

	// -------- Extract Name & Father Name --------
	for i, line := range lines {

		line = strings.TrimSpace(line)

		if line == "Name" && i > 0 {
			response.Name = strings.TrimSpace(lines[i-1])
		}

		if strings.Contains(line, "Father") && i > 0 {
			response.FatherName = strings.TrimSpace(lines[i-1])
		}
	}

	// -------- Simple Confidence Logic --------
	score := 0.0

	if response.UANNumber != "" {
		score += 0.4
	}
	if response.Name != "" {
		score += 0.2
	}
	if response.FatherName != "" {
		score += 0.2
	}
	if response.PrintedOn != "" {
		score += 0.2
	}

	response.ConfidenceScore = score

	return response
}
