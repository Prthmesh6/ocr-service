package service

// LLMClient defines contract for any LLM provider
type LLMClient interface {
	Extract(documentType string, text string) (map[string]string, error)
}
