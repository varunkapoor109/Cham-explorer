package main

import (
	"fmt"
	"os"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

// Screen types
type screen int

const (
	landingScreen screen = iota
	componentListScreen
	componentDemoScreen
)

// Model represents the application state
type model struct {
	currentScreen screen
	cursor        int
	selectedLib   string
	selectedComp  string
	libraries     []library
	width         int
	height        int
}

type library struct {
	name       string
	components []component
}

type component struct {
	name        string
	description string
	demoFunc    func() tea.Model
}

// Initialize the libraries and components
func initLibraries() []library {
	return []library{
		{
			name: "Bubble Tea",
			components: []component{
				{name: "Basic Example", description: "Simple counter application", demoFunc: nil},
				{name: "List Navigation", description: "Navigate through items", demoFunc: nil},
				{name: "Text Input", description: "Handle user input", demoFunc: nil},
			},
		},
		{
			name: "Bubbles",
			components: []component{
				{name: "Spinner", description: "Animated loading spinner", demoFunc: nil},
				{name: "Text Input", description: "Single-line text input field", demoFunc: nil},
				{name: "Text Area", description: "Multi-line text input", demoFunc: nil},
				{name: "List", description: "Interactive list component", demoFunc: nil},
				{name: "Table", description: "Display tabular data", demoFunc: nil},
				{name: "Progress", description: "Progress bar indicator", demoFunc: nil},
				{name: "Paginator", description: "Pagination controls", demoFunc: nil},
				{name: "Viewport", description: "Scrollable content area", demoFunc: nil},
				{name: "File Picker", description: "Navigate and select files", demoFunc: nil},
				{name: "Timer", description: "Countdown timer component", demoFunc: nil},
				{name: "Stopwatch", description: "Count up timer component", demoFunc: nil},
				{name: "Help", description: "Auto-generated help view", demoFunc: nil},
				{name: "Key", description: "Keybinding management", demoFunc: nil},
			},
		},
		{
			name: "Lip Gloss",
			components: []component{
				{name: "Basic Styling", description: "Apply colors and borders", demoFunc: nil},
				{name: "Layouts", description: "Horizontal and vertical layouts", demoFunc: nil},
				{name: "Borders", description: "Different border styles", demoFunc: nil},
				{name: "Colors", description: "Color palette examples", demoFunc: nil},
			},
		},
	}
}

func initialModel() model {
	return model{
		currentScreen: landingScreen,
		cursor:        0,
		libraries:     initLibraries(),
	}
}

func (m model) Init() tea.Cmd {
	return nil
}

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
		return m, nil

	case tea.KeyMsg:
		switch msg.String() {
		case "ctrl+c", "q":
			return m, tea.Quit

		case "b":
			// Go back
			switch m.currentScreen {
			case componentListScreen:
				m.currentScreen = landingScreen
				m.cursor = 0
			case componentDemoScreen:
				m.currentScreen = componentListScreen
				m.cursor = 0
			}
			return m, nil

		case "up", "k":
			if m.cursor > 0 {
				m.cursor--
			}

		case "down", "j":
			switch m.currentScreen {
			case landingScreen:
				if m.cursor < len(m.libraries)-1 {
					m.cursor++
				}
			case componentListScreen:
				lib := m.getSelectedLibrary()
				if lib != nil && m.cursor < len(lib.components)-1 {
					m.cursor++
				}
			}

		case "enter":
			switch m.currentScreen {
			case landingScreen:
				m.selectedLib = m.libraries[m.cursor].name
				m.currentScreen = componentListScreen
				m.cursor = 0

			case componentListScreen:
				lib := m.getSelectedLibrary()
				if lib != nil && m.cursor < len(lib.components) {
					m.selectedComp = lib.components[m.cursor].name
					m.currentScreen = componentDemoScreen
				}
			}
		}
	}

	return m, nil
}

func (m model) getSelectedLibrary() *library {
	for i := range m.libraries {
		if m.libraries[i].name == m.selectedLib {
			return &m.libraries[i]
		}
	}
	return nil
}

func (m model) View() string {
	switch m.currentScreen {
	case landingScreen:
		return m.renderLandingScreen()
	case componentListScreen:
		return m.renderComponentListScreen()
	case componentDemoScreen:
		return m.renderComponentDemoScreen()
	default:
		return "Unknown screen"
	}
}

func (m model) renderLandingScreen() string {
	// Styles
	titleStyle := lipgloss.NewStyle().
		Bold(true).
		Foreground(lipgloss.Color("#FF06B7")).
		Background(lipgloss.Color("#1a1a1a")).
		Padding(1, 2).
		MarginBottom(2)

	itemStyle := lipgloss.NewStyle().
		PaddingLeft(2)

	selectedStyle := lipgloss.NewStyle().
		Foreground(lipgloss.Color("#FF06B7")).
		Bold(true).
		PaddingLeft(2)

	helpStyle := lipgloss.NewStyle().
		Foreground(lipgloss.Color("#626262")).
		MarginTop(2)

	// Build the view
	var s string
	s += titleStyle.Render("🎨 Charm Library Explorer")
	s += "\n\n"
	s += lipgloss.NewStyle().Bold(true).Render("Select a library to explore:")
	s += "\n\n"

	for i, lib := range m.libraries {
		cursor := " "
		style := itemStyle
		if m.cursor == i {
			cursor = "→"
			style = selectedStyle
		}
		s += fmt.Sprintf("%s %s\n", cursor, style.Render(lib.name))
	}

	s += "\n"
	s += helpStyle.Render("↑/↓: navigate • enter: select • q: quit")

	return lipgloss.NewStyle().
		Width(m.width).
		Height(m.height).
		AlignHorizontal(lipgloss.Center).
		AlignVertical(lipgloss.Center).
		Render(s)
}

func (m model) renderComponentListScreen() string {
	titleStyle := lipgloss.NewStyle().
		Bold(true).
		Foreground(lipgloss.Color("#FF06B7")).
		Background(lipgloss.Color("#1a1a1a")).
		Padding(1, 2).
		MarginBottom(2)

	itemStyle := lipgloss.NewStyle().
		PaddingLeft(2)

	selectedStyle := lipgloss.NewStyle().
		Foreground(lipgloss.Color("#FF06B7")).
		Bold(true).
		PaddingLeft(2)

	descStyle := lipgloss.NewStyle().
		Foreground(lipgloss.Color("#626262")).
		PaddingLeft(4)

	helpStyle := lipgloss.NewStyle().
		Foreground(lipgloss.Color("#626262")).
		MarginTop(2)

	lib := m.getSelectedLibrary()
	if lib == nil {
		return "Library not found"
	}

	var s string
	s += titleStyle.Render(fmt.Sprintf("📦 %s Components", lib.name))
	s += "\n\n"

	for i, comp := range lib.components {
		cursor := " "
		style := itemStyle
		if m.cursor == i {
			cursor = "→"
			style = selectedStyle
		}
		s += fmt.Sprintf("%s %s\n", cursor, style.Render(comp.name))
		if m.cursor == i {
			s += descStyle.Render(comp.description) + "\n"
		}
		s += "\n"
	}

	s += helpStyle.Render("↑/↓: navigate • enter: view demo • b: back • q: quit")

	return lipgloss.NewStyle().
		Width(m.width).
		Height(m.height).
		AlignHorizontal(lipgloss.Center).
		AlignVertical(lipgloss.Center).
		Render(s)
}

func (m model) renderComponentDemoScreen() string {
	titleStyle := lipgloss.NewStyle().
		Bold(true).
		Foreground(lipgloss.Color("#FF06B7")).
		Background(lipgloss.Color("#1a1a1a")).
		Padding(1, 2).
		MarginBottom(2)

	contentStyle := lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(lipgloss.Color("#FF06B7")).
		Padding(2).
		Width(60)

	helpStyle := lipgloss.NewStyle().
		Foreground(lipgloss.Color("#626262")).
		MarginTop(2)

	var s string
	s += titleStyle.Render(fmt.Sprintf("✨ %s Demo", m.selectedComp))
	s += "\n\n"

	// Demo content based on selected component
	demoContent := m.renderDemo()
	s += contentStyle.Render(demoContent)
	s += "\n"
	s += helpStyle.Render("b: back • q: quit")

	return lipgloss.NewStyle().
		Width(m.width).
		Height(m.height).
		AlignHorizontal(lipgloss.Center).
		AlignVertical(lipgloss.Center).
		Render(s)
}

func (m model) renderDemo() string {
	lib := m.getSelectedLibrary()
	if lib == nil {
		return "Library not found"
	}

	// Find the component
	for _, comp := range lib.components {
		if comp.name == m.selectedComp {
			return m.generateDemoContent(lib.name, comp)
		}
	}

	return "Component not found"
}

func (m model) generateDemoContent(libName string, comp component) string {
	switch libName {
	case "Bubble Tea":
		return m.bubbleTeaDemo(comp)
	case "Bubbles":
		return m.bubblesDemo(comp)
	case "Lip Gloss":
		return m.lipGlossDemo(comp)
	default:
		return "Demo not available"
	}
}

func (m model) bubbleTeaDemo(comp component) string {
	style := lipgloss.NewStyle().Foreground(lipgloss.Color("#00FF00"))

	switch comp.name {
	case "Basic Example":
		return style.Render("Bubble Tea is The Elm Architecture for Go.\n\n") +
			"It provides a simple and elegant way to build\n" +
			"terminal applications with:\n\n" +
			"• Model: Your application's state\n" +
			"• Update: How state changes over time\n" +
			"• View: How to render your state\n"
	case "List Navigation":
		return "Navigate through items using arrow keys\n" +
			"and make selections with Enter.\n\n" +
			"Perfect for menus, file browsers, and\n" +
			"interactive lists."
	case "Text Input":
		return "Capture user input with full Unicode support,\n" +
			"clipboard integration, and customizable\n" +
			"validation and styling."
	}
	return "Demo content for " + comp.name
}

func (m model) bubblesDemo(comp component) string {
	switch comp.name {
	case "Spinner":
		spinners := []string{"⠋", "⠙", "⠹", "⠸", "⠼", "⠴", "⠦", "⠧", "⠇", "⠏"}
		result := "Animated spinner component:\n\n"
		for _, s := range spinners {
			result += fmt.Sprintf("  %s Loading...\n", s)
		}
		return result
	case "Text Input":
		border := lipgloss.NewStyle().
			Border(lipgloss.NormalBorder()).
			Padding(0, 1)
		return "Single-line text input:\n\n" +
			border.Render("▌ Type here...") + "\n\n" +
			"Features:\n" +
			"• Placeholder text\n" +
			"• Character masking (for passwords)\n" +
			"• Validation\n" +
			"• Custom styling"
	case "Text Area":
		return "Multi-line text input area:\n\n" +
			"Perfect for:\n" +
			"• Comments and descriptions\n" +
			"• Code editing\n" +
			"• Long-form content\n\n" +
			"With features like:\n" +
			"• Line numbers\n" +
			"• Syntax highlighting support\n" +
			"• Vertical scrolling"
	case "List":
		items := []string{"🍎 Apple", "🍌 Banana", "🍇 Grapes", "🍊 Orange"}
		result := "Interactive list component:\n\n"
		for i, item := range items {
			if i == 0 {
				result += lipgloss.NewStyle().
					Foreground(lipgloss.Color("#FF06B7")).
					Render("→ "+item) + "\n"
			} else {
				result += "  " + item + "\n"
			}
		}
		return result + "\nWith filtering, pagination, and more!"
	case "Table":
		header := lipgloss.NewStyle().Bold(true)
		return header.Render("Name      Age    City") + "\n" +
			"─────────────────────────\n" +
			"Alice     25     NYC\n" +
			"Bob       30     LA\n" +
			"Charlie   35     Chicago\n\n" +
			"Display tabular data with sorting,\n" +
			"selection, and custom styling."
	case "Progress":
		return "Progress indicators:\n\n" +
			"████████░░░░░░░░░░ 40%\n\n" +
			"Perfect for:\n" +
			"• File downloads\n" +
			"• Installation progress\n" +
			"• Any long-running task"
	case "Paginator":
		return "Page navigation:\n\n" +
			"  ← 1 [2] 3 4 5 →\n\n" +
			"Or dot-style:\n\n" +
			"  ○ ● ○ ○ ○\n\n" +
			"Handle pagination logic easily!"
	case "Viewport":
		return "Scrollable content viewport:\n\n" +
			"┌──────────────┐\n" +
			"│ Line 1       │\n" +
			"│ Line 2       │\n" +
			"│ Line 3       │ ▲\n" +
			"│ ...          │ █\n" +
			"└──────────────┘ ▼\n\n" +
			"Perfect for displaying long content!"
	case "File Picker":
		return "Navigate and select files:\n\n" +
			"📁 documents/\n" +
			"📁 downloads/\n" +
			"→ 📄 report.pdf\n" +
			"  📄 notes.txt\n" +
			"  📷 photo.jpg\n\n" +
			"Features:\n" +
			"• Directory navigation\n" +
			"• File filtering by extension\n" +
			"• Keyboard shortcuts\n" +
			"• Custom file display"
	case "Timer":
		timeStyle := lipgloss.NewStyle().
			Bold(true).
			Foreground(lipgloss.Color("#FFD700"))
		return "Countdown timer component:\n\n" +
			timeStyle.Render("    5:00    ") + "\n" +
			timeStyle.Render("    4:59    ") + "\n" +
			timeStyle.Render("    4:58    ") + "\n\n" +
			"Perfect for:\n" +
			"• Pomodoro timers\n" +
			"• Cooking timers\n" +
			"• Timed tasks\n" +
			"• Countdown displays"
	case "Stopwatch":
		timeStyle := lipgloss.NewStyle().
			Bold(true).
			Foreground(lipgloss.Color("#00FF00"))
		return "Count-up stopwatch component:\n\n" +
			timeStyle.Render("   00:00:00   ") + "\n" +
			timeStyle.Render("   00:00:01   ") + "\n" +
			timeStyle.Render("   00:00:02   ") + "\n\n" +
			"Features:\n" +
			"• High precision timing\n" +
			"• Start/stop/reset controls\n" +
			"• Custom update intervals\n" +
			"• Flexible formatting"
	case "Help":
		keyStyle := lipgloss.NewStyle().
			Foreground(lipgloss.Color("#FF06B7")).
			Bold(true)
		return "Auto-generated help component:\n\n" +
			keyStyle.Render("↑/k") + " move up   " +
			keyStyle.Render("↓/j") + " move down\n" +
			keyStyle.Render("enter") + " select    " +
			keyStyle.Render("q") + " quit\n\n" +
			"Automatically generates help text from\n" +
			"your key bindings!\n\n" +
			"Features:\n" +
			"• Single and multi-line modes\n" +
			"• Toggleable display\n" +
			"• Smart truncation\n" +
			"• Customizable styling"
	case "Key":
		return "Keybinding management component:\n\n" +
			"Define custom key bindings:\n\n" +
			"type KeyMap struct {\n" +
			"  Up   key.Binding\n" +
			"  Down key.Binding\n" +
			"  Quit key.Binding\n" +
			"}\n\n" +
			"Features:\n" +
			"• Easy key matching\n" +
			"• Help text generation\n" +
			"• User remapping support\n" +
			"• Multiple key aliases"
	}
	return "Demo content for " + comp.name
}

func (m model) lipGlossDemo(comp component) string {
	switch comp.name {
	case "Basic Styling":
		bold := lipgloss.NewStyle().Bold(true)
		italic := lipgloss.NewStyle().Italic(true)
		colored := lipgloss.NewStyle().
			Foreground(lipgloss.Color("#FF06B7")).
			Background(lipgloss.Color("#1a1a1a")).
			Padding(0, 1)

		return bold.Render("Bold text") + "\n" +
			italic.Render("Italic text") + "\n" +
			colored.Render("Colored and padded") + "\n\n" +
			"Style your terminal output with ease!"

	case "Layouts":
		box1 := lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(lipgloss.Color("#FF06B7")).
			Padding(1).
			Render("Box 1")

		box2 := lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(lipgloss.Color("#00FF00")).
			Padding(1).
			Render("Box 2")

		return "Horizontal layout:\n\n" +
			lipgloss.JoinHorizontal(lipgloss.Top, box1, "  ", box2) +
			"\n\nArrange components easily!"

	case "Borders":
		styles := []struct {
			name   string
			border lipgloss.Border
		}{
			{"Normal", lipgloss.NormalBorder()},
			{"Rounded", lipgloss.RoundedBorder()},
			{"Thick", lipgloss.ThickBorder()},
			{"Double", lipgloss.DoubleBorder()},
		}

		result := "Border styles:\n\n"
		for _, s := range styles {
			style := lipgloss.NewStyle().
				Border(s.border).
				Padding(0, 1)
			result += style.Render(s.name) + " "
		}
		return result

	case "Colors":
		colors := []string{"#FF0000", "#00FF00", "#0000FF", "#FFFF00", "#FF00FF", "#00FFFF"}
		result := "Color palette:\n\n"
		for _, c := range colors {
			style := lipgloss.NewStyle().
				Background(lipgloss.Color(c)).
				Foreground(lipgloss.Color("#000000")).
				Padding(0, 2)
			result += style.Render(c) + "\n"
		}
		return result
	}
	return "Demo content for " + comp.name
}

func main() {
	p := tea.NewProgram(initialModel(), tea.WithAltScreen())
	if _, err := p.Run(); err != nil {
		fmt.Printf("Error: %v", err)
		os.Exit(1)
	}
}
