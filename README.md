# 🧠 OCR Document Verification Engine (Go)

A pluggable, production-ready Document Intelligence Microservice built in Go.

This service performs:

**Image → OCR → Document Type Detection → Structured Field Extraction → Confidence Scoring**

It currently supports:

- UAN Card
- PAN Card
- Aadhaar Card

Designed using clean architecture principles with an extensible Extractor Registry pattern.

---

## 🚀 Features

- OCR using Tesseract
- Multi-document support
- Extractor Registry (Strategy Pattern)
- Structured JSON output
- Confidence scoring engine
- Rule-based intelligent extraction
- Easily extensible for new document types

---

## 🏗 Architecture Overview

Client  
↓  
HTTP API (Go)  
↓  
Tesseract OCR  
↓  
Document Type Detection  
↓  
Extractor Registry  
↓  
Structured JSON Response  

---

## 📂 Project Structure

ocr-service/  
├── main.go  
├── go.mod  
├── .gitignore  
├── models/  
│   └── ocr.go  
├── repository/  
│   └── ocr_repo.go  
└── service/  
    ├── extractor_interface.go  
    ├── extractor_registry.go  
    ├── detector.go  
    ├── ocr_service.go  
    ├── uan_extractor.go  
    ├── pan_extractor.go  
    └── aadhaar_extractor.go  

---

## 🧩 Supported Documents

### UAN Card
- UAN Number
- Name
- Father Name
- Printed Date

### PAN Card
- PAN Number

### Aadhaar Card
- Aadhaar Number
- Name
- Date of Birth (if available)
- Gender (if available)

---

## 🛠 Installation

### Install Tesseract

Mac:
brew install tesseract

Ubuntu:
sudo apt install tesseract-ocr

Verify:
tesseract --version

---

### Run Service

go mod tidy  
go run main.go  

Server runs at:  
http://localhost:8080  

---

## 📡 API Usage

POST /ocr

Example:

curl -X POST -F "file=@your_image.png" http://localhost:8080/ocr

---

## 📤 Example Response

{
  "document_type": "UAN_CARD",
  "extracted_fields": {
    "uan_number": "101744360141",
    "name": "PRATHMESH PRASHANT PATIL",
    "father_name": "PRASHANT PATIL",
    "printed_on": "12.04.2024"
  },
  "confidence_score": 1
}

---

## 🧠 Design Patterns Used

- Strategy Pattern
- Registry Pattern
- Interface-driven architecture
- Clean separation of concerns

---

## 📈 Future Enhancements

- Async worker pool
- Object storage integration
- Kafka job queue
- Fraud detection layer
- LLM fallback
- Docker & Kubernetes deployment

---

## 👨‍💻 Author

Prathmesh Patil  
Backend Engineer | Golang | Distributed Systems | AI Infrastructure
