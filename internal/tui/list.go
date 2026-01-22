package tui

import (
	"fmt"
	"strings"

	"github.com/Marlowick/devflow/internal/variable"
	tea "github.com/charmbracelet/bubbletea"
)

// ListModel represents the TUI model for variable list browsing
type ListModel struct {
	variables       []variable.Variable
	cursor          int
	selectedContent string
	width           int
	height          int
	manager         variable.VariableManager
	err             error
}

// NewListModel creates a new ListModel with the given variables and manager
func NewListModel(variables []variable.Variable, manager variable.VariableManager) ListModel {
	model := ListModel{
		variables: variables,
		cursor:    0,
		manager:   manager,
		width:     80,
		height:    24,
	}
	
	// Load initial content if there are variables
	if len(variables) > 0 {
		model.loadSelectedContent()
	}
	
	return model
}

// Init initializes the model
func (m ListModel) Init() tea.Cmd {
	return nil
}

// Update handles messages and updates the model
func (m ListModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "q", "ctrl+c", "esc":
			return m, tea.Quit
			
		case "up", "k":
			if m.cursor > 0 {
				m.cursor--
				m.loadSelectedContent()
			}
			
		case "down", "j":
			if m.cursor < len(m.variables)-1 {
				m.cursor++
				m.loadSelectedContent()
			}
		}
		
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
	}
	
	return m, nil
}

// View renders the TUI
func (m ListModel) View() string {
	if len(m.variables) == 0 {
		return "No variables stored. Press 'q' to quit.\n"
	}
	
	var b strings.Builder
	
	// Calculate panel widths
	leftWidth := 40
	rightWidth := m.width - leftWidth - 3 // 3 for borders and spacing
	if rightWidth < 20 {
		rightWidth = 20
	}
	
	// Header
	b.WriteString("DevFlow Variable Browser\n")
	b.WriteString(strings.Repeat("─", m.width) + "\n")
	
	// Calculate how many lines we can show
	availableHeight := m.height - 5 // Reserve space for header, footer, borders
	if availableHeight < 1 {
		availableHeight = 1
	}
	
	// Determine visible range
	startIdx := 0
	endIdx := len(m.variables)
	
	if len(m.variables) > availableHeight {
		// Center the cursor in the view
		startIdx = m.cursor - availableHeight/2
		if startIdx < 0 {
			startIdx = 0
		}
		endIdx = startIdx + availableHeight
		if endIdx > len(m.variables) {
			endIdx = len(m.variables)
			startIdx = endIdx - availableHeight
			if startIdx < 0 {
				startIdx = 0
			}
		}
	}
	
	// Render variables and content side by side
	contentLines := m.formatContent(rightWidth, availableHeight)
	
	for i := 0; i < availableHeight; i++ {
		varIdx := startIdx + i
		
		// Left panel - variable list
		var leftPanel string
		if varIdx < len(m.variables) {
			v := m.variables[varIdx]
			cursor := "  "
			if varIdx == m.cursor {
				cursor = "> "
			}
			
			// Format: "> name (type)"
			varLine := fmt.Sprintf("%s%-25s (%s)", cursor, truncate(v.Name, 25), v.StorageType)
			leftPanel = padRight(varLine, leftWidth)
		} else {
			leftPanel = strings.Repeat(" ", leftWidth)
		}
		
		// Right panel - content preview
		var rightPanel string
		if i < len(contentLines) {
			rightPanel = contentLines[i]
		} else {
			rightPanel = ""
		}
		rightPanel = padRight(rightPanel, rightWidth)
		
		// Combine panels with border
		b.WriteString(leftPanel + " │ " + rightPanel + "\n")
	}
	
	// Footer
	b.WriteString(strings.Repeat("─", m.width) + "\n")
	b.WriteString("↑/↓: Navigate  q: Quit")
	
	if m.err != nil {
		b.WriteString(fmt.Sprintf("  Error: %v", m.err))
	}
	
	return b.String()
}

// loadSelectedContent loads the content of the currently selected variable
func (m *ListModel) loadSelectedContent() {
	if m.cursor < 0 || m.cursor >= len(m.variables) {
		m.selectedContent = ""
		m.err = nil
		return
	}
	
	selectedVar := m.variables[m.cursor]
	content, err := m.manager.Get(selectedVar.Name)
	if err != nil {
		m.selectedContent = ""
		m.err = fmt.Errorf("failed to load content: %w", err)
		return
	}
	
	m.selectedContent = string(content)
	m.err = nil
}

// formatContent formats the selected content for display in the right panel
func (m ListModel) formatContent(width, height int) []string {
	if m.selectedContent == "" {
		if m.err != nil {
			return []string{fmt.Sprintf("Error: %v", m.err)}
		}
		return []string{"[No content]"}
	}
	
	// Split content into lines and wrap long lines
	lines := strings.Split(m.selectedContent, "\n")
	var formatted []string
	
	for _, line := range lines {
		if len(line) <= width {
			formatted = append(formatted, line)
		} else {
			// Wrap long lines
			for len(line) > width {
				formatted = append(formatted, line[:width])
				line = line[width:]
			}
			if len(line) > 0 {
				formatted = append(formatted, line)
			}
		}
		
		// Limit total lines to available height
		if len(formatted) >= height {
			break
		}
	}
	
	// If content is too long, add indicator
	if len(lines) > len(formatted) || len(m.selectedContent) > width*height {
		if len(formatted) > 0 {
			formatted[len(formatted)-1] = truncate(formatted[len(formatted)-1], width-5) + "..."
		}
	}
	
	return formatted
}

// truncate truncates a string to the specified length
func truncate(s string, maxLen int) string {
	if len(s) <= maxLen {
		return s
	}
	if maxLen <= 3 {
		return s[:maxLen]
	}
	return s[:maxLen-3] + "..."
}

// padRight pads a string to the specified width
func padRight(s string, width int) string {
	if len(s) >= width {
		return s[:width]
	}
	return s + strings.Repeat(" ", width-len(s))
}

// Run starts the TUI program
func Run(variables []variable.Variable, manager variable.VariableManager) error {
	model := NewListModel(variables, manager)
	p := tea.NewProgram(model)
	
	if _, err := p.Run(); err != nil {
		return fmt.Errorf("TUI execution failed: %w", err)
	}
	
	return nil
}
