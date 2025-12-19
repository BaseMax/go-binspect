package reader

import (
	"fmt"
	"io"
	"strings"
)

// HexView generates a hex dump view of binary data
type HexView struct {
	BytesPerLine int
}

// NewHexView creates a new HexView with default settings
func NewHexView() *HexView {
	return &HexView{
		BytesPerLine: 16,
	}
}

// FormatLine formats a single line of hex view
func (h *HexView) FormatLine(offset int64, data []byte) string {
	var sb strings.Builder
	
	// Offset
	sb.WriteString(fmt.Sprintf("%08X  ", offset))
	
	// Hex bytes
	for i := 0; i < h.BytesPerLine; i++ {
		if i < len(data) {
			sb.WriteString(fmt.Sprintf("%02X ", data[i]))
		} else {
			sb.WriteString("   ")
		}
		if i == 7 {
			sb.WriteString(" ")
		}
	}
	
	sb.WriteString(" |")
	
	// ASCII representation
	for i := 0; i < h.BytesPerLine && i < len(data); i++ {
		b := data[i]
		if b >= 32 && b <= 126 {
			sb.WriteByte(b)
		} else {
			sb.WriteByte('.')
		}
	}
	
	sb.WriteString("|")
	
	return sb.String()
}

// Generate generates a hex view from a reader
func (h *HexView) Generate(reader io.Reader, offset int64, length int64) ([]string, error) {
	lines := make([]string, 0)
	buf := make([]byte, h.BytesPerLine)
	currentOffset := offset
	totalRead := int64(0)
	
	for totalRead < length {
		n, err := reader.Read(buf)
		if err != nil && err != io.EOF {
			return lines, err
		}
		if n == 0 {
			break
		}
		
		line := h.FormatLine(currentOffset, buf[:n])
		lines = append(lines, line)
		
		currentOffset += int64(n)
		totalRead += int64(n)
		
		if err == io.EOF {
			break
		}
	}
	
	return lines, nil
}

// FormatMultipleLines formats multiple lines of hex view from data
func (h *HexView) FormatMultipleLines(offset int64, data []byte) string {
	var sb strings.Builder
	
	for i := 0; i < len(data); i += h.BytesPerLine {
		end := i + h.BytesPerLine
		if end > len(data) {
			end = len(data)
		}
		
		line := h.FormatLine(offset+int64(i), data[i:end])
		sb.WriteString(line)
		if i+h.BytesPerLine < len(data) {
			sb.WriteString("\n")
		}
	}
	
	return sb.String()
}
