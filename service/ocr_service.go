package service

import (
	"fmt"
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
	llm      LLMClient
}

// NewOCRService initializes service with repository
func NewOCRService(repo repository.OCRRepository, registry *ExtractorRegistry, llm LLMClient) OCRService {
	return &OCRServiceImpl{
		repo:     repo,
		registry: registry,
		llm:      llm,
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

	var result models.GenericDocumentResponse

	if exists {
		result = extractor.Extract(text)
	} else {
		result = models.GenericDocumentResponse{
			DocumentType:    "UNKNOWN",
			ExtractedFields: map[string]string{},
			ConfidenceScore: 0,
		}
	}

	// If high confidence, return immediately
	if result.ConfidenceScore >= 0.7 {
		return result, nil
	}

	fmt.Println("LLM FALLBACK TRIGGERED")

	// --- LLM Fallback ---
	llmFields, err := s.llm.Extract(docType, text)
	if err == nil && len(llmFields) > 0 {
		result.DocumentType = "LLM_INFERRED"
		result.ExtractedFields = llmFields
		result.ConfidenceScore = 0.9
	}

	return result, err
}
