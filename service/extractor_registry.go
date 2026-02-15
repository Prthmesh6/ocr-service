package service

// ExtractorRegistry manages all document extractors
type ExtractorRegistry struct {
	extractors map[string]DocumentExtractor
}

// NewExtractorRegistry initializes registry
func NewExtractorRegistry() *ExtractorRegistry {
	return &ExtractorRegistry{
		extractors: make(map[string]DocumentExtractor),
	}
}

// Register adds a new extractor
func (r *ExtractorRegistry) Register(docType string, extractor DocumentExtractor) {
	r.extractors[docType] = extractor
}

// Get retrieves extractor by document type
func (r *ExtractorRegistry) Get(docType string) (DocumentExtractor, bool) {
	extractor, exists := r.extractors[docType]
	return extractor, exists
}
