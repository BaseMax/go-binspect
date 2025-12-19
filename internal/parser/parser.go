package parser

import (
	"fmt"
	"io"
)

// FileInfo represents metadata about the binary file
type FileInfo struct {
	Format      string
	Description string
	FileSize    int64
	Headers     []Header
	Sections    []Section
}

// Header represents a header in the binary file
type Header struct {
	Name   string
	Offset int64
	Size   int64
	Fields []Field
}

// Section represents a section in the binary file
type Section struct {
	Name   string
	Offset int64
	Size   int64
	Type   string
	Data   []byte
}

// Field represents a field in a header
type Field struct {
	Name     string
	Offset   int64
	Size     int64
	DataType string
	Value    interface{}
}

// Parser is the interface that all file format parsers must implement
type Parser interface {
	// Detect checks if this parser can handle the given data
	Detect(data []byte) bool
	// Parse parses the binary file and returns FileInfo
	Parse(reader interface{}) (*FileInfo, error)
	// GetName returns the name of the parser
	GetName() string
}

// Registry holds all registered parsers
type Registry struct {
	parsers []Parser
}

// NewRegistry creates a new parser registry
func NewRegistry() *Registry {
	return &Registry{
		parsers: make([]Parser, 0),
	}
}

// Register adds a parser to the registry
func (r *Registry) Register(p Parser) {
	r.parsers = append(r.parsers, p)
}

// DetectFormat detects the format of the binary file
func (r *Registry) DetectFormat(reader interface{}) (Parser, error) {
	seeker, ok := reader.(io.ReadSeeker)
	if !ok {
		return nil, fmt.Errorf("reader must implement io.ReadSeeker")
	}
	
	// Read the first 512 bytes for detection
	buf := make([]byte, 512)
	n, err := seeker.Read(buf)
	if err != nil && err != io.EOF {
		return nil, err
	}
	buf = buf[:n]
	
	// Reset reader position
	_, err = seeker.Seek(0, io.SeekStart)
	if err != nil {
		return nil, err
	}
	
	// Try each parser
	for _, p := range r.parsers {
		if p.Detect(buf) {
			return p, nil
		}
	}
	
	return nil, nil
}
