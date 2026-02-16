package main

import (
	"encoding/json"
	"log"
	"net/http"
	"os"
	"path/filepath"

	"ocr-service/repository"
	"ocr-service/service"
)

// Max upload size (10MB)
const maxUploadSize = 10 << 20

func main() {

	// Initialize repository
	repo := repository.NewTesseractRepository()

	// Create extractor registry
	registry := service.NewExtractorRegistry()

	// Register extractors
	registry.Register("UAN_CARD", &service.UANExtractor{})
	registry.Register("PAN_CARD", &service.PANExtractor{})
	registry.Register("AADHAAR_CARD", &service.AadhaarExtractor{})

	llmClient := service.NewOllamaClient()

	ocrService := service.NewOCRService(repo, registry, llmClient)

	// Register HTTP endpoint
	http.HandleFunc("/ocr", func(w http.ResponseWriter, r *http.Request) {

		// Limit request body size
		r.Body = http.MaxBytesReader(w, r.Body, maxUploadSize)

		// Parse multipart form
		err := r.ParseMultipartForm(maxUploadSize)
		if err != nil {
			http.Error(w, "File too large", http.StatusBadRequest)
			return
		}

		// Get uploaded file
		file, handler, err := r.FormFile("file")
		if err != nil {
			http.Error(w, "Invalid file", http.StatusBadRequest)
			return
		}
		defer file.Close()

		// Create temp directory
		tempDir := os.TempDir()

		// Create temp file path
		tempFilePath := filepath.Join(tempDir, handler.Filename)

		// Create temp file
		tempFile, err := os.Create(tempFilePath)
		if err != nil {
			http.Error(w, "Cannot save file", http.StatusInternalServerError)
			return
		}
		defer tempFile.Close()

		// Copy uploaded file to temp file
		_, err = tempFile.ReadFrom(file)
		if err != nil {
			http.Error(w, "Error saving file", http.StatusInternalServerError)
			return
		}

		// Call service layer
		structuredResponse, err := ocrService.ProcessDocument(tempFilePath)
		if err != nil {
			http.Error(w, "OCR failed", http.StatusInternalServerError)
			return
		}

		// Return JSON response
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(structuredResponse)

	})

	log.Println("Server started at :8080")
	log.Fatal(http.ListenAndServe(":8080", nil))
}
