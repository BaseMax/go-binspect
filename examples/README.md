# Examples

This directory contains example outputs from go-binspect for various file formats.

## ELF Binary Example

Running `binspect /bin/ls` shows:

**Overview:**
- Format: ELF
- Description: ELF ELFCLASS64 EM_X86_64
- File Size: ~142KB
- Headers: 1
- Sections: 31

**Headers View:**
The ELF Header section shows:
- Magic: 7F 45 4C 46
- Class: ELFCLASS64
- Data: ELFDATA2LSB
- Machine: EM_X86_64
- Type: ET_DYN

**Sections View:**
Shows all 31 sections including:
- .interp - Program interpreter path
- .text - Executable code
- .rodata - Read-only data
- .data - Initialized data
- .bss - Uninitialized data
- And many more...

## PNG Image Example

Running `binspect image.png` shows:

**Overview:**
- Format: PNG
- Description: PNG (Portable Network Graphics)
- File Size: Varies
- Headers: 2 (Signature + IHDR)
- Sections: Multiple chunks

**Headers View:**
- PNG Signature: 89 50 4E 47 0D 0A 1A 0A
- IHDR Header with:
  - Width (uint32)
  - Height (uint32)
  - Bit Depth (uint8)
  - Color Type (uint8)

**Sections View:**
Shows all PNG chunks:
- IHDR Chunk - Image header
- IDAT Chunk - Image data
- IEND Chunk - Image trailer
- Additional chunks like tEXt, tIME, etc. if present

## PDF Document Example

Running `binspect document.pdf` shows:

**Overview:**
- Format: PDF
- Description: PDF (Portable Document Format)
- File Size: Varies
- Headers: 2 (PDF Header + XRef)
- Sections: Multiple objects

**Headers View:**
- PDF Header: Shows version (e.g., 1.4, 1.7)
- XRef Table: Cross-reference information

**Sections View:**
Shows PDF objects:
- Object 1 0 - Catalog
- Object 2 0 - Pages
- Object 3 0 - Page content
- Additional objects for fonts, images, etc.
- Trailer section

## PE Executable Example

Running `binspect program.exe` shows:

**Overview:**
- Format: PE
- Description: PE (Portable Executable)
- File Size: Varies
- Headers: 2 (DOS + PE)
- Sections: Multiple

**Headers View:**
- DOS Header: Magic "MZ"
- PE Header:
  - Machine: x86, x64, ARM, ARM64
  - NumberOfSections

**Sections View:**
Shows PE sections:
- .text - Code section
- .data - Data section
- .rdata - Read-only data
- .rsrc - Resources
- And more...

## Hex Dump View

All formats support hex dump view showing:
- Offset (8-digit hex)
- Hex bytes (16 per line)
- ASCII representation (printable chars, dots for others)

Example:
```
00000000  7F 45 4C 46 02 01 01 00  00 00 00 00 00 00 00 00 |.ELF............|
00000010  03 00 3E 00 01 00 00 00  50 63 00 00 00 00 00 00 |..>.....Pc......|
00000020  40 00 00 00 00 00 00 00  20 2B 02 00 00 00 00 00 |@....... +......|
```
