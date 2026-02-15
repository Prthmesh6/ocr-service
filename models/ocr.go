package models

// OCRRequest represents input document metadata
type OCRRequest struct {
	FilePath string `json:"file_path"` // path of the file to OCR
}

// OCRResponse represents extracted text response
type OCRResponse struct {
	Text string `json:"text"` // extracted text from image
}

// StructuredUANResponse represents extracted structured fields
type StructuredUANResponse struct {
	UANNumber       string  `json:"uan_number"`
	Name            string  `json:"name"`
	FatherName      string  `json:"father_name"`
	PrintedOn       string  `json:"printed_on"`
	ConfidenceScore float64 `json:"confidence_score"`
}

// GenericDocumentResponse supports multiple document types
type GenericDocumentResponse struct {
	DocumentType    string            `json:"document_type"`
	ExtractedFields map[string]string `json:"extracted_fields"`
	ConfidenceScore float64           `json:"confidence_score"`
}
