package parser

import (
	"bytes"
	"testing"
)

func TestELFParser_Detect(t *testing.T) {
	parser := NewELFParser()
	
	// Valid ELF magic number
	validData := []byte{0x7F, 'E', 'L', 'F', 0x01, 0x01, 0x01, 0x00}
	if !parser.Detect(validData) {
		t.Error("Expected ELF parser to detect valid ELF file")
	}
	
	// Invalid data
	invalidData := []byte{0x00, 0x00, 0x00, 0x00}
	if parser.Detect(invalidData) {
		t.Error("Expected ELF parser to reject invalid file")
	}
	
	// Too short
	shortData := []byte{0x7F, 'E'}
	if parser.Detect(shortData) {
		t.Error("Expected ELF parser to reject too short data")
	}
}

func TestPEParser_Detect(t *testing.T) {
	parser := NewPEParser()
	
	// Create minimal valid PE header (DOS header with MZ signature)
	validData := make([]byte, 512)
	validData[0] = 'M'
	validData[1] = 'Z'
	// PE offset at position 60-63 (little endian) - point to location within buffer
	validData[60] = 0x80 // 128 in little endian (within 512 bytes)
	validData[61] = 0x00
	validData[62] = 0x00
	validData[63] = 0x00
	
	if !parser.Detect(validData) {
		t.Error("Expected PE parser to detect valid PE file")
	}
	
	// Invalid data
	invalidData := []byte{0x00, 0x00, 0x00, 0x00}
	if parser.Detect(invalidData) {
		t.Error("Expected PE parser to reject invalid file")
	}
}

func TestPNGParser_Detect(t *testing.T) {
	parser := NewPNGParser()
	
	// Valid PNG signature
	validData := []byte{137, 80, 78, 71, 13, 10, 26, 10}
	if !parser.Detect(validData) {
		t.Error("Expected PNG parser to detect valid PNG file")
	}
	
	// Invalid data
	invalidData := []byte{0x00, 0x00, 0x00, 0x00}
	if parser.Detect(invalidData) {
		t.Error("Expected PNG parser to reject invalid file")
	}
	
	// Too short
	shortData := []byte{137, 80, 78}
	if parser.Detect(shortData) {
		t.Error("Expected PNG parser to reject too short data")
	}
}

func TestPDFParser_Detect(t *testing.T) {
	parser := NewPDFParser()
	
	// Valid PDF signature
	validData := []byte("%PDF-1.4\n")
	if !parser.Detect(validData) {
		t.Error("Expected PDF parser to detect valid PDF file")
	}
	
	// Invalid data
	invalidData := []byte{0x00, 0x00, 0x00, 0x00}
	if parser.Detect(invalidData) {
		t.Error("Expected PDF parser to reject invalid file")
	}
	
	// Too short
	shortData := []byte("%PD")
	if parser.Detect(shortData) {
		t.Error("Expected PDF parser to reject too short data")
	}
}

func TestRegistry_DetectFormat(t *testing.T) {
	registry := NewRegistry()
	registry.Register(NewELFParser())
	registry.Register(NewPEParser())
	registry.Register(NewPNGParser())
	registry.Register(NewPDFParser())
	
	// Test ELF detection
	elfData := []byte{0x7F, 'E', 'L', 'F', 0x01, 0x01, 0x01, 0x00}
	elfReader := bytes.NewReader(elfData)
	parser, err := registry.DetectFormat(elfReader)
	if err != nil {
		t.Errorf("Unexpected error: %v", err)
	}
	if parser == nil || parser.GetName() != "ELF" {
		t.Error("Expected to detect ELF format")
	}
	
	// Test PNG detection
	pngData := []byte{137, 80, 78, 71, 13, 10, 26, 10}
	pngReader := bytes.NewReader(pngData)
	parser, err = registry.DetectFormat(pngReader)
	if err != nil {
		t.Errorf("Unexpected error: %v", err)
	}
	if parser == nil || parser.GetName() != "PNG" {
		t.Error("Expected to detect PNG format")
	}
	
	// Test PDF detection
	pdfData := []byte("%PDF-1.4\n")
	pdfReader := bytes.NewReader(pdfData)
	parser, err = registry.DetectFormat(pdfReader)
	if err != nil {
		t.Errorf("Unexpected error: %v", err)
	}
	if parser == nil || parser.GetName() != "PDF" {
		t.Error("Expected to detect PDF format")
	}
	
	// Test unknown format
	unknownData := []byte{0x00, 0x00, 0x00, 0x00}
	unknownReader := bytes.NewReader(unknownData)
	parser, err = registry.DetectFormat(unknownReader)
	if err != nil {
		t.Errorf("Unexpected error: %v", err)
	}
	if parser != nil {
		t.Error("Expected no parser for unknown format")
	}
}
