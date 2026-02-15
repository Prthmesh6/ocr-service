package service

import (
	"ocr-service/models"
	"ocr-service/repository"
)

// OCRService defines service interface
type OCRService interface {
	ProcessDocument(filePath string) (models.GenericDocumentResponse, error)
}

// OCRServiceImpl implements OCRService
type OCRServiceImpl struct {
	repo     repository.OCRRepository
	registry *ExtractorRegistry
}

// NewOCRService initializes service with repository
func NewOCRService(repo repository.OCRRepository, registry *ExtractorRegistry) OCRService {
	return &OCRServiceImpl{
		repo:     repo,
		registry: registry,
	}
}

// ProcessDocument handles OCR and post-processing
func (s *OCRServiceImpl) ProcessDocument(filePath string) (models.GenericDocumentResponse, error) {

	text, err := s.repo.ExtractText(filePath)
	if err != nil {
		return models.GenericDocumentResponse{}, err
	}

	docType := DetectDocumentType(text)

	extractor, exists := s.registry.Get(docType)
	if !exists {
		return models.GenericDocumentResponse{
			DocumentType: "UNKNOWN",
			ExtractedFields: map[string]string{
				"raw_text": text,
			},
			ConfidenceScore: 0,
		}, nil
	}

	return extractor.Extract(text), nil
}
