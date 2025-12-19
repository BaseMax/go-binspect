package parser

import (
	"bufio"
	"bytes"
	"fmt"
	"io"
	"regexp"
	"strconv"
	"strings"
)

// PDFParser parses PDF (Portable Document Format) files
type PDFParser struct{}

// NewPDFParser creates a new PDF parser
func NewPDFParser() *PDFParser {
	return &PDFParser{}
}

// GetName returns the parser name
func (p *PDFParser) GetName() string {
	return "PDF"
}

// Detect checks if the data is a PDF file
func (p *PDFParser) Detect(data []byte) bool {
	if len(data) < 5 {
		return false
	}
	// PDF signature: %PDF-
	return bytes.HasPrefix(data, []byte("%PDF-"))
}

// Parse parses a PDF file
func (p *PDFParser) Parse(reader interface{}) (*FileInfo, error) {
	seeker, ok := reader.(io.ReadSeeker)
	if !ok {
		return nil, fmt.Errorf("reader must implement io.ReadSeeker")
	}
	
	// Get file size
	size, err := seeker.Seek(0, io.SeekEnd)
	if err != nil {
		return nil, err
	}
	_, err = seeker.Seek(0, io.SeekStart)
	if err != nil {
		return nil, err
	}
	
	info := &FileInfo{
		Format:      "PDF",
		Description: "PDF (Portable Document Format)",
		FileSize:    size,
		Headers:     make([]Header, 0),
		Sections:    make([]Section, 0),
	}
	
	// Read first line for version
	scanner := bufio.NewScanner(seeker)
	if scanner.Scan() {
		firstLine := scanner.Text()
		
		header := Header{
			Name:   "PDF Header",
			Offset: 0,
			Size:   int64(len(firstLine) + 1),
			Fields: make([]Field, 0),
		}
		
		// Extract version
		versionRegex := regexp.MustCompile(`%PDF-(\d+\.\d+)`)
		matches := versionRegex.FindStringSubmatch(firstLine)
		version := "Unknown"
		if len(matches) > 1 {
			version = matches[1]
		}
		
		header.Fields = append(header.Fields, Field{
			Name:     "Version",
			Offset:   0,
			Size:     int64(len(firstLine)),
			DataType: "string",
			Value:    version,
		})
		
		info.Headers = append(info.Headers, header)
	}
	
	// Reset and scan for objects
	_, err = seeker.Seek(0, io.SeekStart)
	if err != nil {
		return nil, err
	}
	
	// Read entire file content (limited to reasonable size)
	maxReadSize := size
	if maxReadSize > 1024*1024 { // Limit to 1MB for scanning
		maxReadSize = 1024 * 1024
	}
	
	content := make([]byte, maxReadSize)
	n, _ := seeker.Read(content)
	content = content[:n]
	
	// Find objects
	objectRegex := regexp.MustCompile(`(\d+)\s+(\d+)\s+obj`)
	matches := objectRegex.FindAllSubmatchIndex(content, -1)
	
	objectCount := 0
	for _, match := range matches {
		if objectCount >= 10 { // Limit to first 10 objects for preview
			break
		}
		
		objectStart := match[0]
		objectNum := string(content[match[2]:match[3]])
		generation := string(content[match[4]:match[5]])
		
		// Find end of object
		objectEnd := bytes.Index(content[objectStart:], []byte("endobj"))
		if objectEnd == -1 {
			continue
		}
		objectEnd += objectStart + 6
		
		objectData := content[objectStart:objectEnd]
		if len(objectData) > 256 {
			objectData = objectData[:256]
		}
		
		section := Section{
			Name:   fmt.Sprintf("Object %s %s", objectNum, generation),
			Offset: int64(objectStart),
			Size:   int64(objectEnd - objectStart),
			Type:   "PDF Object",
			Data:   objectData,
		}
		info.Sections = append(info.Sections, section)
		objectCount++
	}
	
	// Look for trailer
	trailerIndex := bytes.LastIndex(content, []byte("trailer"))
	if trailerIndex != -1 {
		trailerEnd := bytes.Index(content[trailerIndex:], []byte("startxref"))
		if trailerEnd == -1 {
			trailerEnd = len(content) - trailerIndex
		}
		
		trailerData := content[trailerIndex : trailerIndex+trailerEnd]
		if len(trailerData) > 256 {
			trailerData = trailerData[:256]
		}
		
		section := Section{
			Name:   "Trailer",
			Offset: int64(trailerIndex),
			Size:   int64(trailerEnd),
			Type:   "PDF Trailer",
			Data:   trailerData,
		}
		info.Sections = append(info.Sections, section)
	}
	
	// Look for cross-reference table
	xrefIndex := bytes.Index(content, []byte("xref"))
	if xrefIndex != -1 {
		xrefEnd := xrefIndex + 100 // Read 100 bytes for preview
		if xrefEnd > len(content) {
			xrefEnd = len(content)
		}
		
		xrefData := content[xrefIndex:xrefEnd]
		
		section := Section{
			Name:   "Cross-Reference Table",
			Offset: int64(xrefIndex),
			Size:   int64(xrefEnd - xrefIndex),
			Type:   "PDF XRef",
			Data:   xrefData,
		}
		info.Sections = append(info.Sections, section)
		
		// Parse xref entries
		xrefHeader := Header{
			Name:   "XRef Table",
			Offset: int64(xrefIndex),
			Size:   int64(xrefEnd - xrefIndex),
			Fields: make([]Field, 0),
		}
		
		// Extract xref subsection info
		lines := strings.Split(string(content[xrefIndex:xrefEnd]), "\n")
		if len(lines) > 1 {
			// Second line should be subsection info: "0 N"
			parts := strings.Fields(lines[1])
			if len(parts) == 2 {
				startObj := parts[0]
				numObjs := parts[1]
				
				xrefHeader.Fields = append(xrefHeader.Fields, Field{
					Name:     "Start Object",
					Offset:   int64(xrefIndex + len(lines[0]) + 1),
					Size:     int64(len(parts[0])),
					DataType: "int",
					Value:    startObj,
				})
				
				count, _ := strconv.Atoi(numObjs)
				xrefHeader.Fields = append(xrefHeader.Fields, Field{
					Name:     "Number of Objects",
					Offset:   int64(xrefIndex + len(lines[0]) + 1 + len(parts[0]) + 1),
					Size:     int64(len(parts[1])),
					DataType: "int",
					Value:    count,
				})
			}
		}
		
		info.Headers = append(info.Headers, xrefHeader)
	}
	
	return info, nil
}
