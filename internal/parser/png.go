package parser

import (
	"encoding/binary"
	"fmt"
	"io"
)

// PNGParser parses PNG (Portable Network Graphics) files
type PNGParser struct{}

// NewPNGParser creates a new PNG parser
func NewPNGParser() *PNGParser {
	return &PNGParser{}
}

// GetName returns the parser name
func (p *PNGParser) GetName() string {
	return "PNG"
}

// Detect checks if the data is a PNG file
func (p *PNGParser) Detect(data []byte) bool {
	if len(data) < 8 {
		return false
	}
	// PNG signature: 137 80 78 71 13 10 26 10
	return data[0] == 137 && data[1] == 80 && data[2] == 78 && data[3] == 71 &&
		data[4] == 13 && data[5] == 10 && data[6] == 26 && data[7] == 10
}

// Parse parses a PNG file
func (p *PNGParser) Parse(reader interface{}) (*FileInfo, error) {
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
		Format:      "PNG",
		Description: "PNG (Portable Network Graphics)",
		FileSize:    size,
		Headers:     make([]Header, 0),
		Sections:    make([]Section, 0),
	}
	
	// Read PNG signature
	signature := make([]byte, 8)
	_, err = io.ReadFull(seeker, signature)
	if err != nil {
		return nil, err
	}
	
	// Parse PNG signature header
	header := Header{
		Name:   "PNG Signature",
		Offset: 0,
		Size:   8,
		Fields: make([]Field, 0),
	}
	
	header.Fields = append(header.Fields, Field{
		Name:     "Magic",
		Offset:   0,
		Size:     8,
		DataType: "bytes",
		Value:    "89 50 4E 47 0D 0A 1A 0A",
	})
	
	info.Headers = append(info.Headers, header)
	
	// Parse chunks
	offset := int64(8)
	for {
		// Read chunk length (4 bytes)
		lengthBuf := make([]byte, 4)
		n, err := seeker.Read(lengthBuf)
		if err == io.EOF {
			break
		}
		if err != nil || n != 4 {
			break
		}
		chunkLength := binary.BigEndian.Uint32(lengthBuf)
		
		// Read chunk type (4 bytes)
		typeBuf := make([]byte, 4)
		n, err = seeker.Read(typeBuf)
		if err != nil || n != 4 {
			break
		}
		chunkType := string(typeBuf)
		
		// Read chunk data
		var chunkData []byte
		if chunkLength > 0 {
			maxRead := chunkLength
			if maxRead > 256 {
				maxRead = 256
			}
			chunkData = make([]byte, maxRead)
			seeker.Read(chunkData)
			
			// Skip remaining data if chunk is larger
			if chunkLength > 256 {
				seeker.Seek(int64(chunkLength-256), io.SeekCurrent)
			}
		}
		
		// Read CRC (4 bytes)
		crcBuf := make([]byte, 4)
		seeker.Read(crcBuf)
		
		section := Section{
			Name:   fmt.Sprintf("%s Chunk", chunkType),
			Offset: offset,
			Size:   int64(chunkLength + 12), // length + type + data + crc
			Type:   chunkType,
			Data:   chunkData,
		}
		info.Sections = append(info.Sections, section)
		
		// Parse IHDR chunk specifically
		if chunkType == "IHDR" && len(chunkData) >= 13 {
			ihdrHeader := Header{
				Name:   "IHDR (Image Header)",
				Offset: offset + 8, // After length and type
				Size:   13,
				Fields: make([]Field, 0),
			}
			
			width := binary.BigEndian.Uint32(chunkData[0:4])
			height := binary.BigEndian.Uint32(chunkData[4:8])
			bitDepth := chunkData[8]
			colorType := chunkData[9]
			
			ihdrHeader.Fields = append(ihdrHeader.Fields, Field{
				Name:     "Width",
				Offset:   offset + 8,
				Size:     4,
				DataType: "uint32",
				Value:    width,
			})
			
			ihdrHeader.Fields = append(ihdrHeader.Fields, Field{
				Name:     "Height",
				Offset:   offset + 12,
				Size:     4,
				DataType: "uint32",
				Value:    height,
			})
			
			ihdrHeader.Fields = append(ihdrHeader.Fields, Field{
				Name:     "Bit Depth",
				Offset:   offset + 16,
				Size:     1,
				DataType: "uint8",
				Value:    bitDepth,
			})
			
			ihdrHeader.Fields = append(ihdrHeader.Fields, Field{
				Name:     "Color Type",
				Offset:   offset + 17,
				Size:     1,
				DataType: "uint8",
				Value:    colorType,
			})
			
			info.Headers = append(info.Headers, ihdrHeader)
		}
		
		offset += int64(chunkLength + 12)
		
		// Stop at IEND chunk
		if chunkType == "IEND" {
			break
		}
	}
	
	return info, nil
}
