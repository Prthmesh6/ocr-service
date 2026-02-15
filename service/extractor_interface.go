package service

import "ocr-service/models"

// DocumentExtractor defines interface for all extractors
type DocumentExtractor interface {
	Extract(text string) models.GenericDocumentResponse
}
