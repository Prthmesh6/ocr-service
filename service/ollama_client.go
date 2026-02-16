package service

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
)

// OllamaClient implements LLMClient
type OllamaClient struct {
	BaseURL string
	Model   string
}

// NewOllamaClient creates new Ollama client
func NewOllamaClient() *OllamaClient {
	return &OllamaClient{
		BaseURL: "http://localhost:11434",
		Model:   "llama3",
	}
}

// Extract calls Ollama and returns structured JSON
func (o *OllamaClient) Extract(documentType string, text string) (map[string]string, error) {

	// Stronger JSON-only prompt
	prompt := fmt.Sprintf(`
You are a JSON extraction engine.

Extract structured information from the following document text.

Return ONLY valid JSON.
Do NOT include explanations.
Do NOT include markdown.
Do NOT include text before or after JSON.

Document Type: %s

Text:
%s
`, documentType, text)

	body := map[string]interface{}{
		"model":  o.Model,
		"prompt": prompt,
		"stream": false,
	}

	jsonBody, _ := json.Marshal(body)

	resp, err := http.Post(o.BaseURL+"/api/generate", "application/json", bytes.NewBuffer(jsonBody))
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	raw, _ := io.ReadAll(resp.Body)

	var result map[string]interface{}
	err = json.Unmarshal(raw, &result)
	if err != nil {
		return nil, err
	}

	responseText, ok := result["response"].(string)
	if !ok {
		return nil, fmt.Errorf("invalid LLM response")
	}

	fmt.Println("LLM Responded with -> ", responseText)

	// --- Clean LLM output ---
	start := strings.Index(responseText, "{")
	end := strings.LastIndex(responseText, "}")

	if start == -1 || end == -1 {
		return nil, fmt.Errorf("no valid JSON found in LLM response")
	}

	cleanJSON := responseText[start : end+1]

	// Fix common invalid escape issues
	cleanJSON = strings.ReplaceAll(cleanJSON, `\`, `\\`)

	// Try parsing into generic map
	var extractedRaw map[string]interface{}

	decoder := json.NewDecoder(strings.NewReader(cleanJSON))
	decoder.UseNumber()

	err = decoder.Decode(&extractedRaw)
	if err != nil {
		return nil, fmt.Errorf("LLM JSON parsing failed: %v | Raw: %s", err, cleanJSON)
	}

	// Convert everything to string safely
	extracted := make(map[string]string)
	for k, v := range extractedRaw {
		extracted[k] = fmt.Sprintf("%v", v)
	}

	return extracted, nil

}
