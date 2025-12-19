package ui

import (
	"fmt"
	"strings"

	"github.com/BaseMax/go-binspect/internal/parser"
	"github.com/BaseMax/go-binspect/internal/reader"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

// View represents different views in the TUI
type View int

const (
	ViewOverview View = iota
	ViewHeaders
	ViewSections
	ViewHexDump
)

// Model represents the TUI state
type Model struct {
	fileInfo    *parser.FileInfo
	currentView View
	hexView     *reader.HexView
	hexLines    []string
	filePath    string
	
	// Navigation
	selectedHeader  int
	selectedSection int
	scrollOffset    int
	
	// Dimensions
	width  int
	height int
	
	// Error
	err error
}

// NewModel creates a new TUI model
func NewModel(fileInfo *parser.FileInfo, filePath string) Model {
	return Model{
		fileInfo:        fileInfo,
		currentView:     ViewOverview,
		hexView:         reader.NewHexView(),
		hexLines:        make([]string, 0),
		filePath:        filePath,
		selectedHeader:  0,
		selectedSection: 0,
		scrollOffset:    0,
		width:           80,
		height:          24,
	}
}

// Init initializes the model
func (m Model) Init() tea.Cmd {
	return nil
}

// Update handles messages
func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "ctrl+c", "q":
			return m, tea.Quit
			
		case "1":
			m.currentView = ViewOverview
			m.scrollOffset = 0
			
		case "2":
			m.currentView = ViewHeaders
			m.scrollOffset = 0
			
		case "3":
			m.currentView = ViewSections
			m.scrollOffset = 0
			
		case "4":
			m.currentView = ViewHexDump
			m.scrollOffset = 0
			
		case "up", "k":
			if m.scrollOffset > 0 {
				m.scrollOffset--
			}
			
		case "down", "j":
			m.scrollOffset++
			
		case "pageup":
			m.scrollOffset -= 10
			if m.scrollOffset < 0 {
				m.scrollOffset = 0
			}
			
		case "pagedown":
			m.scrollOffset += 10
			
		case "home":
			m.scrollOffset = 0
			
		}
		
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
	}
	
	return m, nil
}

// View renders the TUI
func (m Model) View() string {
	if m.err != nil {
		return fmt.Sprintf("Error: %v\n\nPress q to quit.", m.err)
	}
	
	var content string
	
	// Header
	headerStyle := lipgloss.NewStyle().
		Bold(true).
		Foreground(lipgloss.Color("205")).
		Background(lipgloss.Color("235")).
		Padding(0, 1)
	
	header := headerStyle.Render(fmt.Sprintf("go-binspect - %s", m.filePath))
	
	// Navigation menu
	menuStyle := lipgloss.NewStyle().
		Foreground(lipgloss.Color("240"))
	
	menu := menuStyle.Render("[1] Overview  [2] Headers  [3] Sections  [4] Hex Dump  [q] Quit")
	
	// Content based on current view
	switch m.currentView {
	case ViewOverview:
		content = m.renderOverview()
	case ViewHeaders:
		content = m.renderHeaders()
	case ViewSections:
		content = m.renderSections()
	case ViewHexDump:
		content = m.renderHexDump()
	}
	
	// Combine all parts
	return fmt.Sprintf("%s\n%s\n\n%s", header, menu, content)
}

func (m Model) renderOverview() string {
	var sb strings.Builder
	
	titleStyle := lipgloss.NewStyle().
		Bold(true).
		Foreground(lipgloss.Color("86"))
	
	labelStyle := lipgloss.NewStyle().
		Foreground(lipgloss.Color("241"))
	
	valueStyle := lipgloss.NewStyle().
		Foreground(lipgloss.Color("255"))
	
	sb.WriteString(titleStyle.Render("File Information"))
	sb.WriteString("\n\n")
	
	sb.WriteString(labelStyle.Render("Format: "))
	sb.WriteString(valueStyle.Render(m.fileInfo.Format))
	sb.WriteString("\n")
	
	sb.WriteString(labelStyle.Render("Description: "))
	sb.WriteString(valueStyle.Render(m.fileInfo.Description))
	sb.WriteString("\n")
	
	sb.WriteString(labelStyle.Render("File Size: "))
	sb.WriteString(valueStyle.Render(fmt.Sprintf("%d bytes", m.fileInfo.FileSize)))
	sb.WriteString("\n")
	
	sb.WriteString(labelStyle.Render("Headers: "))
	sb.WriteString(valueStyle.Render(fmt.Sprintf("%d", len(m.fileInfo.Headers))))
	sb.WriteString("\n")
	
	sb.WriteString(labelStyle.Render("Sections: "))
	sb.WriteString(valueStyle.Render(fmt.Sprintf("%d", len(m.fileInfo.Sections))))
	sb.WriteString("\n")
	
	return sb.String()
}

func (m Model) renderHeaders() string {
	var sb strings.Builder
	
	titleStyle := lipgloss.NewStyle().
		Bold(true).
		Foreground(lipgloss.Color("86"))
	
	headerStyle := lipgloss.NewStyle().
		Bold(true).
		Foreground(lipgloss.Color("220"))
	
	labelStyle := lipgloss.NewStyle().
		Foreground(lipgloss.Color("241"))
	
	valueStyle := lipgloss.NewStyle().
		Foreground(lipgloss.Color("255"))
	
	sb.WriteString(titleStyle.Render("Headers"))
	sb.WriteString("\n\n")
	
	for i, header := range m.fileInfo.Headers {
		if i < m.scrollOffset {
			continue
		}
		if i >= m.scrollOffset+(m.height-8) {
			break
		}
		
		sb.WriteString(headerStyle.Render(header.Name))
		sb.WriteString("\n")
		
		sb.WriteString(labelStyle.Render(fmt.Sprintf("  Offset: 0x%08X  Size: %d bytes\n", header.Offset, header.Size)))
		
		for _, field := range header.Fields {
			sb.WriteString(labelStyle.Render(fmt.Sprintf("    %s: ", field.Name)))
			sb.WriteString(valueStyle.Render(fmt.Sprintf("%v", field.Value)))
			sb.WriteString(labelStyle.Render(fmt.Sprintf(" (offset: 0x%X, size: %d, type: %s)", field.Offset, field.Size, field.DataType)))
			sb.WriteString("\n")
		}
		sb.WriteString("\n")
	}
	
	return sb.String()
}

func (m Model) renderSections() string {
	var sb strings.Builder
	
	titleStyle := lipgloss.NewStyle().
		Bold(true).
		Foreground(lipgloss.Color("86"))
	
	sectionStyle := lipgloss.NewStyle().
		Bold(true).
		Foreground(lipgloss.Color("214"))
	
	labelStyle := lipgloss.NewStyle().
		Foreground(lipgloss.Color("241"))
	
	sb.WriteString(titleStyle.Render("Sections"))
	sb.WriteString("\n\n")
	
	for i, section := range m.fileInfo.Sections {
		if i < m.scrollOffset {
			continue
		}
		if i >= m.scrollOffset+(m.height-8) {
			break
		}
		
		sb.WriteString(sectionStyle.Render(section.Name))
		sb.WriteString("\n")
		
		sb.WriteString(labelStyle.Render(fmt.Sprintf("  Offset: 0x%08X  Size: %d bytes  Type: %s\n", section.Offset, section.Size, section.Type)))
		
		if len(section.Data) > 0 {
			sb.WriteString(labelStyle.Render("  Data preview: "))
			// Show first 32 bytes as hex
			previewLen := len(section.Data)
			if previewLen > 32 {
				previewLen = 32
			}
			for j := 0; j < previewLen; j++ {
				sb.WriteString(fmt.Sprintf("%02X ", section.Data[j]))
			}
			if len(section.Data) > 32 {
				sb.WriteString("...")
			}
			sb.WriteString("\n")
		}
		sb.WriteString("\n")
	}
	
	return sb.String()
}

func (m Model) renderHexDump() string {
	var sb strings.Builder
	
	titleStyle := lipgloss.NewStyle().
		Bold(true).
		Foreground(lipgloss.Color("86"))
	
	hexStyle := lipgloss.NewStyle().
		Foreground(lipgloss.Color("252"))
	
	sb.WriteString(titleStyle.Render("Hex Dump (First 512 bytes)"))
	sb.WriteString("\n\n")
	
	// Generate hex dump for first section or file start
	if len(m.fileInfo.Sections) > 0 && len(m.fileInfo.Sections[0].Data) > 0 {
		lines := strings.Split(m.hexView.FormatMultipleLines(0, m.fileInfo.Sections[0].Data), "\n")
		
		for i, line := range lines {
			if i < m.scrollOffset {
				continue
			}
			if i >= m.scrollOffset+(m.height-8) {
				break
			}
			sb.WriteString(hexStyle.Render(line))
			sb.WriteString("\n")
		}
	} else {
		sb.WriteString("No data available for hex dump\n")
	}
	
	return sb.String()
}
