package reader

import (
	"strings"
	"testing"
)

func TestHexView_FormatLine(t *testing.T) {
	hexView := NewHexView()
	
	// Test with simple data
	data := []byte{0x48, 0x65, 0x6C, 0x6C, 0x6F} // "Hello"
	line := hexView.FormatLine(0, data)
	
	if !strings.Contains(line, "00000000") {
		t.Error("Expected line to contain offset")
	}
	
	if !strings.Contains(line, "48 65 6C 6C 6F") {
		t.Error("Expected line to contain hex bytes")
	}
	
	if !strings.Contains(line, "Hello") {
		t.Error("Expected line to contain ASCII representation")
	}
}

func TestHexView_FormatLine_NonPrintable(t *testing.T) {
	hexView := NewHexView()
	
	// Test with non-printable characters
	data := []byte{0x00, 0x01, 0x02, 0x03}
	line := hexView.FormatLine(0, data)
	
	if !strings.Contains(line, "00 01 02 03") {
		t.Error("Expected line to contain hex bytes")
	}
	
	// Non-printable chars should be represented as dots
	if !strings.Contains(line, "....") {
		t.Error("Expected line to contain dots for non-printable chars")
	}
}

func TestHexView_FormatMultipleLines(t *testing.T) {
	hexView := NewHexView()
	
	// Test with data spanning multiple lines
	data := make([]byte, 32)
	for i := range data {
		data[i] = byte(i)
	}
	
	result := hexView.FormatMultipleLines(0, data)
	lines := strings.Split(result, "\n")
	
	if len(lines) != 2 {
		t.Errorf("Expected 2 lines, got %d", len(lines))
	}
	
	if !strings.Contains(lines[0], "00000000") {
		t.Error("Expected first line to start at offset 0")
	}
	
	if !strings.Contains(lines[1], "00000010") {
		t.Error("Expected second line to start at offset 16")
	}
}

func TestHexView_BytesPerLine(t *testing.T) {
	hexView := NewHexView()
	
	if hexView.BytesPerLine != 16 {
		t.Errorf("Expected BytesPerLine to be 16, got %d", hexView.BytesPerLine)
	}
}
