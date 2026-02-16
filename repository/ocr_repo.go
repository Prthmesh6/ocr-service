package repository

import (
	"fmt"
	"os/exec"
	"strings"
)

// OCRRepository defines interface for OCR engine
type OCRRepository interface {
	ExtractText(filePath string) (string, error)
}

// TesseractRepository implements OCRRepository
type TesseractRepository struct{}

// NewTesseractRepository creates new repository instance
func NewTesseractRepository() OCRRepository {
	return &TesseractRepository{}
}

func (t *TesseractRepository) ExtractText(filePath string) (string, error) {

	cmd := exec.Command("tesseract", filePath, "stdout")

	output, err := cmd.CombinedOutput()

	text := string(output)

	// If we got some text, return it even if err != nil
	if len(strings.TrimSpace(text)) > 0 {
		return text, nil
	}

	// Only fail if truly no output
	return "", fmt.Errorf("OCR command failed: %v | Output: %s", err, text)
}
