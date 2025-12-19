package main

import (
	"fmt"
	"os"

	"github.com/BaseMax/go-binspect/internal/parser"
	"github.com/BaseMax/go-binspect/internal/ui"
	tea "github.com/charmbracelet/bubbletea"
)

func main() {
	if len(os.Args) < 2 {
		fmt.Println("go-binspect - Binary File Inspector")
		fmt.Println()
		fmt.Println("Usage: binspect <file>")
		fmt.Println()
		fmt.Println("Supported formats: ELF, PE, PNG, PDF")
		fmt.Println()
		fmt.Println("Example:")
		fmt.Println("  binspect /bin/ls")
		fmt.Println("  binspect image.png")
		fmt.Println("  binspect document.pdf")
		os.Exit(1)
	}

	filePath := os.Args[1]

	// Open the file
	file, err := os.Open(filePath)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error opening file: %v\n", err)
		os.Exit(1)
	}
	defer file.Close()

	// Create parser registry and register all parsers
	registry := parser.NewRegistry()
	registry.Register(parser.NewELFParser())
	registry.Register(parser.NewPEParser())
	registry.Register(parser.NewPNGParser())
	registry.Register(parser.NewPDFParser())

	// Detect file format
	detectedParser, err := registry.DetectFormat(file)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error detecting file format: %v\n", err)
		os.Exit(1)
	}

	if detectedParser == nil {
		fmt.Fprintf(os.Stderr, "Unknown or unsupported file format\n")
		os.Exit(1)
	}

	// Parse the file
	fileInfo, err := detectedParser.Parse(file)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error parsing file: %v\n", err)
		os.Exit(1)
	}

	// Create and run TUI
	model := ui.NewModel(fileInfo, filePath)
	p := tea.NewProgram(model, tea.WithAltScreen())

	if _, err := p.Run(); err != nil {
		fmt.Fprintf(os.Stderr, "Error running TUI: %v\n", err)
		os.Exit(1)
	}
}
