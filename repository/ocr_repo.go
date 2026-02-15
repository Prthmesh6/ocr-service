package repository

import (
	"os/exec"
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

// ExtractText calls system tesseract command
func (t *TesseractRepository) ExtractText(filePath string) (string, error) {

	// Create command: tesseract input.png stdout
	cmd := exec.Command("tesseract", filePath, "stdout")

	// Execute command and capture output
	output, err := cmd.Output()
	if err != nil {
		return "", err
	}

	// Convert byte output to string
	return string(output), nil
}
