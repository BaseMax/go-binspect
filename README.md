# go-binspect

A low-level tool to inspect and visualize binary file structures with a beautiful Terminal User Interface (TUI).

## Features

- 🔍 **Multi-Format Support**: ELF, PE, PNG, and PDF file formats
- 📊 **Hex Viewer**: Display binary data in hex and ASCII format
- 🎨 **TUI Interface**: Beautiful terminal interface powered by [Bubble Tea](https://github.com/charmbracelet/bubbletea)
- 🔧 **Modular Design**: Extensible parser architecture for adding new formats
- 🖥️ **Cross-Platform**: Works on Linux, macOS, and Windows
- 📝 **Detailed Inspection**: View headers, sections, offsets, and data types

## Installation

### From Source

```bash
git clone https://github.com/BaseMax/go-binspect.git
cd go-binspect
go build -o binspect ./cmd/binspect
```

### Using Go Install

```bash
go install github.com/BaseMax/go-binspect/cmd/binspect@latest
```

## Usage

```bash
binspect <file>
```

### Examples

Inspect an ELF binary:
```bash
binspect /bin/ls
```

Inspect a PNG image:
```bash
binspect image.png
```

Inspect a PDF document:
```bash
binspect document.pdf
```

Inspect a Windows executable:
```bash
binspect program.exe
```

## Interface Controls

Once the TUI is running, use these keys to navigate:

- **1**: Overview - Shows file format, size, and summary
- **2**: Headers - Displays file headers with fields and offsets
- **3**: Sections - Shows all sections with their properties
- **4**: Hex Dump - View raw binary data in hex format
- **↑/↓** or **j/k**: Scroll up/down
- **Page Up/Down**: Scroll by page
- **Home**: Jump to top
- **q** or **Ctrl+C**: Quit

## Supported Formats

### ELF (Executable and Linkable Format)
- Linux executables and shared libraries
- Displays architecture, class, data encoding
- Shows section information

### PE (Portable Executable)
- Windows executables (.exe, .dll)
- Displays machine type and section details
- Shows DOS and PE headers

### PNG (Portable Network Graphics)
- Image files with detailed chunk information
- IHDR header with width, height, bit depth
- Chunk-by-chunk breakdown

### PDF (Portable Document Format)
- Document structure analysis
- Version information
- Object and cross-reference table inspection

## Architecture

The tool is organized into several packages:

- **cmd/binspect**: Main application entry point
- **internal/parser**: File format parsers (ELF, PE, PNG, PDF)
- **internal/reader**: Hex view and binary reading utilities
- **internal/ui**: TUI components using Bubble Tea

### Adding New Parsers

To add support for a new file format:

1. Create a new parser file in `internal/parser/`
2. Implement the `Parser` interface:
   ```go
   type Parser interface {
       Detect(data []byte) bool
       Parse(reader interface{}) (*FileInfo, error)
       GetName() string
   }
   ```
3. Register the parser in `cmd/binspect/main.go`

## Testing

Run the test suite:

```bash
go test ./...
```

Run tests with coverage:

```bash
go test -cover ./...
```

## Development

### Project Structure

```
go-binspect/
├── cmd/
│   └── binspect/          # Main application
│       └── main.go
├── internal/
│   ├── parser/            # File format parsers
│   │   ├── parser.go      # Parser interface
│   │   ├── elf.go         # ELF parser
│   │   ├── pe.go          # PE parser
│   │   ├── png.go         # PNG parser
│   │   └── pdf.go         # PDF parser
│   ├── reader/            # Binary reading utilities
│   │   └── hexview.go     # Hex dump formatter
│   └── ui/                # TUI components
│       └── tui.go         # Bubble Tea UI
├── go.mod
├── go.sum
└── README.md
```

### Building

```bash
go build -o binspect ./cmd/binspect
```

### Running

```bash
./binspect <file>
```

## Dependencies

- [bubbletea](https://github.com/charmbracelet/bubbletea) - TUI framework
- [lipgloss](https://github.com/charmbracelet/lipgloss) - Style definitions for terminal output

## Contributing

Contributions are welcome! Here are some ways you can contribute:

- Add support for new file formats (Mach-O, COFF, WASM, etc.)
- Improve existing parsers with more detailed information
- Add more TUI features (search, filtering, export)
- Improve documentation and examples
- Report bugs and suggest features

## License

This project is licensed under the GPL-3.0 License - see the [LICENSE](LICENSE) file for details.

## Author

**Max Base**

- GitHub: [@BaseMax](https://github.com/BaseMax)

## Acknowledgments

- Built with [Bubble Tea](https://github.com/charmbracelet/bubbletea) TUI framework
- Styled with [Lip Gloss](https://github.com/charmbracelet/lipgloss)
- Inspired by tools like `hexdump`, `objdump`, and `readelf`

