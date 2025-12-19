package parser

import (
	"debug/elf"
	"encoding/binary"
	"fmt"
	"io"
)

// ELFParser parses ELF (Executable and Linkable Format) files
type ELFParser struct{}

// NewELFParser creates a new ELF parser
func NewELFParser() *ELFParser {
	return &ELFParser{}
}

// GetName returns the parser name
func (p *ELFParser) GetName() string {
	return "ELF"
}

// Detect checks if the data is an ELF file
func (p *ELFParser) Detect(data []byte) bool {
	if len(data) < 4 {
		return false
	}
	// ELF magic number: 0x7F, 'E', 'L', 'F'
	return data[0] == 0x7F && data[1] == 'E' && data[2] == 'L' && data[3] == 'F'
}

// Parse parses an ELF file
func (p *ELFParser) Parse(reader interface{}) (*FileInfo, error) {
	readerAt, ok := reader.(io.ReaderAt)
	if !ok {
		return nil, fmt.Errorf("reader must implement io.ReaderAt")
	}
	
	seeker, ok := reader.(io.ReadSeeker)
	if !ok {
		return nil, fmt.Errorf("reader must implement io.ReadSeeker")
	}
	
	elfFile, err := elf.NewFile(readerAt)
	if err != nil {
		return nil, fmt.Errorf("failed to parse ELF file: %w", err)
	}
	defer elfFile.Close()
	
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
		Format:      "ELF",
		Description: fmt.Sprintf("ELF %s %s", elfFile.Class, elfFile.Machine),
		FileSize:    size,
		Headers:     make([]Header, 0),
		Sections:    make([]Section, 0),
	}
	
	// Parse ELF header
	header := Header{
		Name:   "ELF Header",
		Offset: 0,
		Size:   64, // Approximate size
		Fields: make([]Field, 0),
	}
	
	header.Fields = append(header.Fields, Field{
		Name:     "Magic",
		Offset:   0,
		Size:     4,
		DataType: "bytes",
		Value:    "7F 45 4C 46",
	})
	
	header.Fields = append(header.Fields, Field{
		Name:     "Class",
		Offset:   4,
		Size:     1,
		DataType: "uint8",
		Value:    elfFile.Class.String(),
	})
	
	header.Fields = append(header.Fields, Field{
		Name:     "Data",
		Offset:   5,
		Size:     1,
		DataType: "uint8",
		Value:    elfFile.Data.String(),
	})
	
	header.Fields = append(header.Fields, Field{
		Name:     "Machine",
		Offset:   18,
		Size:     2,
		DataType: "uint16",
		Value:    elfFile.Machine.String(),
	})
	
	header.Fields = append(header.Fields, Field{
		Name:     "Type",
		Offset:   16,
		Size:     2,
		DataType: "uint16",
		Value:    elfFile.Type.String(),
	})
	
	info.Headers = append(info.Headers, header)
	
	// Parse sections
	for _, section := range elfFile.Sections {
		s := Section{
			Name:   section.Name,
			Offset: int64(section.Offset),
			Size:   int64(section.Size),
			Type:   section.Type.String(),
		}
		
		// Read section data (limit to first 256 bytes for preview)
		if section.Size > 0 && section.Type != elf.SHT_NOBITS {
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

// ReadELFHeader reads the raw ELF header bytes
func ReadELFHeader(reader io.ReadSeeker) ([]byte, error) {
	_, err := reader.Seek(0, io.SeekStart)
	if err != nil {
		return nil, err
	}
	
	// Read identification bytes to determine class
	ident := make([]byte, 16)
	_, err = reader.Read(ident)
	if err != nil {
		return nil, err
	}
	
	var headerSize int
	if ident[4] == 1 { // 32-bit
		headerSize = 52
	} else { // 64-bit
		headerSize = 64
	}
	
	// Read full header
	_, err = reader.Seek(0, io.SeekStart)
	if err != nil {
		return nil, err
	}
	
	header := make([]byte, headerSize)
	_, err = io.ReadFull(reader, header)
	if err != nil {
		return nil, err
	}
	
	return header, nil
}

// ParseELFHeaderField extracts a specific field from the ELF header
func ParseELFHeaderField(header []byte, offset int, size int, littleEndian bool) uint64 {
	data := header[offset : offset+size]
	
	var value uint64
	if littleEndian {
		switch size {
		case 1:
			value = uint64(data[0])
		case 2:
			value = uint64(binary.LittleEndian.Uint16(data))
		case 4:
			value = uint64(binary.LittleEndian.Uint32(data))
		case 8:
			value = binary.LittleEndian.Uint64(data)
		}
	} else {
		switch size {
		case 1:
			value = uint64(data[0])
		case 2:
			value = uint64(binary.BigEndian.Uint16(data))
		case 4:
			value = uint64(binary.BigEndian.Uint32(data))
		case 8:
			value = binary.BigEndian.Uint64(data)
		}
	}
	
	return value
}
