package parser

import (
	"debug/pe"
	"encoding/binary"
	"fmt"
	"io"
)

// PEParser parses PE (Portable Executable) files
type PEParser struct{}

// NewPEParser creates a new PE parser
func NewPEParser() *PEParser {
	return &PEParser{}
}

// GetName returns the parser name
func (p *PEParser) GetName() string {
	return "PE"
}

// Detect checks if the data is a PE file
func (p *PEParser) Detect(data []byte) bool {
	if len(data) < 64 {
		return false
	}
	// Check for DOS header magic: 'MZ'
	if data[0] != 'M' || data[1] != 'Z' {
		return false
	}
	
	// Check for PE signature offset
	peOffset := binary.LittleEndian.Uint32(data[60:64])
	if peOffset >= uint32(len(data)) {
		return false
	}
	
	return true
}

// Parse parses a PE file
func (p *PEParser) Parse(reader interface{}) (*FileInfo, error) {
	readerAt, ok := reader.(io.ReaderAt)
	if !ok {
		return nil, fmt.Errorf("reader must implement io.ReaderAt")
	}
	
	seeker, ok := reader.(io.ReadSeeker)
	if !ok {
		return nil, fmt.Errorf("reader must implement io.ReadSeeker")
	}
	
	peFile, err := pe.NewFile(readerAt)
	if err != nil {
		return nil, fmt.Errorf("failed to parse PE file: %w", err)
	}
	defer peFile.Close()
	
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
		Format:      "PE",
		Description: "PE (Portable Executable)",
		FileSize:    size,
		Headers:     make([]Header, 0),
		Sections:    make([]Section, 0),
	}
	
	// Parse DOS header
	dosHeader := Header{
		Name:   "DOS Header",
		Offset: 0,
		Size:   64,
		Fields: make([]Field, 0),
	}
	
	dosHeader.Fields = append(dosHeader.Fields, Field{
		Name:     "Magic",
		Offset:   0,
		Size:     2,
		DataType: "string",
		Value:    "MZ",
	})
	
	info.Headers = append(info.Headers, dosHeader)
	
	// Parse PE header
	var machine string
	switch peFile.Machine {
	case pe.IMAGE_FILE_MACHINE_I386:
		machine = "x86"
	case pe.IMAGE_FILE_MACHINE_AMD64:
		machine = "x64"
	case pe.IMAGE_FILE_MACHINE_ARM:
		machine = "ARM"
	case pe.IMAGE_FILE_MACHINE_ARM64:
		machine = "ARM64"
	default:
		machine = fmt.Sprintf("0x%X", peFile.Machine)
	}
	
	peHeader := Header{
		Name:   "PE Header",
		Offset: 64, // After DOS header
		Size:   24,
		Fields: make([]Field, 0),
	}
	
	peHeader.Fields = append(peHeader.Fields, Field{
		Name:     "Machine",
		Offset:   64,
		Size:     2,
		DataType: "uint16",
		Value:    machine,
	})
	
	peHeader.Fields = append(peHeader.Fields, Field{
		Name:     "NumberOfSections",
		Offset:   66,
		Size:     2,
		DataType: "uint16",
		Value:    len(peFile.Sections),
	})
	
	info.Headers = append(info.Headers, peHeader)
	
	// Parse sections
	for _, section := range peFile.Sections {
		s := Section{
			Name:   section.Name,
			Offset: int64(section.Offset),
			Size:   int64(section.Size),
			Type:   fmt.Sprintf("VirtualSize: %d", section.VirtualSize),
		}
		
		// Read section data (limit to first 256 bytes for preview)
		if section.Size > 0 {
			previewSize := section.Size
			if previewSize > 256 {
				previewSize = 256
			}
			s.Data = make([]byte, previewSize)
			_, err := seeker.Seek(int64(section.Offset), io.SeekStart)
			if err == nil {
				seeker.(io.Reader).Read(s.Data)
			}
		}
		
		info.Sections = append(info.Sections, s)
	}
	
	return info, nil
}
