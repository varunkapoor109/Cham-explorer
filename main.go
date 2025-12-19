package main

import (
	"fmt"
	"os"
	"strings"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"github.com/charmbracelet/bubbles/filepicker"
	"github.com/charmbracelet/bubbles/help"
	"github.com/charmbracelet/bubbles/key"
	"github.com/charmbracelet/bubbles/list"
	"github.com/charmbracelet/bubbles/paginator"
	"github.com/charmbracelet/bubbles/progress"
	"github.com/charmbracelet/bubbles/spinner"
	"github.com/charmbracelet/bubbles/stopwatch"
	"github.com/charmbracelet/bubbles/table"
	"github.com/charmbracelet/bubbles/textarea"
	"github.com/charmbracelet/bubbles/textinput"
	"github.com/charmbracelet/bubbles/timer"
	"github.com/charmbracelet/bubbles/viewport"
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
	activeDemo    tea.Model // Active component demo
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

// Demo Models - Each component demo implements tea.Model

// 1. Spinner Demo
type spinnerDemo struct {
	spinner spinner.Model
}

func newSpinnerDemo() tea.Model {
	s := spinner.New()
	s.Spinner = spinner.Dot
	s.Style = lipgloss.NewStyle().Foreground(lipgloss.Color("#FF06B7"))
	return spinnerDemo{spinner: s}
}

func (d spinnerDemo) Init() tea.Cmd {
	return d.spinner.Tick
}

func (d spinnerDemo) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	var cmd tea.Cmd
	d.spinner, cmd = d.spinner.Update(msg)
	return d, cmd
}

func (d spinnerDemo) View() string {
	container := lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(lipgloss.Color("#FF06B7")).
		Padding(2, 4).
		Width(60)

	content := fmt.Sprintf("%s Loading forever...\n\n", d.spinner.View())
	content += "This spinner animates automatically!\n\n"
	content += "Available styles: Line, Dot, MiniDot,\n"
	content += "Jump, Pulse, Points, Globe, Moon,\n"
	content += "Monkey, Meter, and Hamburger."

	return container.Render(content)
}

// 2. TextInput Demo
type textInputDemo struct {
	textInput textinput.Model
}

func newTextInputDemo() tea.Model {
	ti := textinput.New()
	ti.Placeholder = "Type something..."
	ti.Focus()
	ti.CharLimit = 156
	ti.Width = 50

	return textInputDemo{textInput: ti}
}

func (d textInputDemo) Init() tea.Cmd {
	return textinput.Blink
}

func (d textInputDemo) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	var cmd tea.Cmd
	d.textInput, cmd = d.textInput.Update(msg)
	return d, cmd
}

func (d textInputDemo) View() string {
	container := lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(lipgloss.Color("#FF06B7")).
		Padding(2, 4).
		Width(60)

	content := "Single-line text input:\n\n"
	content += d.textInput.View() + "\n\n"
	content += "Features:\n"
	content += "• Full Unicode support\n"
	content += "• Clipboard integration\n"
	content += "• Character limit\n"
	content += "• Custom validation"

	return container.Render(content)
}

// 3. TextArea Demo
type textAreaDemo struct {
	textArea textarea.Model
}

func newTextAreaDemo() tea.Model {
	ta := textarea.New()
	ta.Placeholder = "Enter your text here..."
	ta.Focus()
	ta.SetWidth(50)
	ta.SetHeight(8)

	return textAreaDemo{textArea: ta}
}

func (d textAreaDemo) Init() tea.Cmd {
	return textarea.Blink
}

func (d textAreaDemo) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	var cmd tea.Cmd
	d.textArea, cmd = d.textArea.Update(msg)
	return d, cmd
}

func (d textAreaDemo) View() string {
	container := lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(lipgloss.Color("#FF06B7")).
		Padding(2, 4).
		Width(60)

	content := "Multi-line text area:\n\n"
	content += d.textArea.View() + "\n\n"
	content += "Perfect for long-form content!"

	return container.Render(content)
}

// 4. List Demo
type listItem struct {
	title, desc string
}

func (i listItem) Title() string       { return i.title }
func (i listItem) Description() string { return i.desc }
func (i listItem) FilterValue() string { return i.title }

type listDemo struct {
	list list.Model
}

func newListDemo() tea.Model {
	items := []list.Item{
		listItem{title: "🍎 Apple", desc: "A crisp red fruit"},
		listItem{title: "🍌 Banana", desc: "A yellow tropical fruit"},
		listItem{title: "🍇 Grapes", desc: "Small purple berries"},
		listItem{title: "🍊 Orange", desc: "A citrus fruit"},
		listItem{title: "🍓 Strawberry", desc: "A sweet red berry"},
		listItem{title: "🥝 Kiwi", desc: "A fuzzy brown fruit"},
		listItem{title: "🍑 Peach", desc: "A soft stone fruit"},
		listItem{title: "🍒 Cherry", desc: "Small red stone fruit"},
	}

	delegate := list.NewDefaultDelegate()
	delegate.Styles.SelectedTitle = delegate.Styles.SelectedTitle.Foreground(lipgloss.Color("#FF06B7"))
	delegate.Styles.SelectedDesc = delegate.Styles.SelectedDesc.Foreground(lipgloss.Color("#FF06B7"))

	l := list.New(items, delegate, 0, 0)
	l.Title = "Fruits"
	l.SetSize(50, 15)
	l.Styles.Title = l.Styles.Title.Foreground(lipgloss.Color("#FF06B7")).Bold(true)

	return listDemo{list: l}
}

func (d listDemo) Init() tea.Cmd {
	return nil
}

func (d listDemo) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	var cmd tea.Cmd
	d.list, cmd = d.list.Update(msg)
	return d, cmd
}

func (d listDemo) View() string {
	return d.list.View()
}

// 5. Table Demo
type tableDemo struct {
	table table.Model
}

func newTableDemo() tea.Model {
	columns := []table.Column{
		{Title: "Name", Width: 15},
		{Title: "Age", Width: 8},
		{Title: "City", Width: 15},
	}

	rows := []table.Row{
		{"Alice", "25", "New York"},
		{"Bob", "30", "Los Angeles"},
		{"Charlie", "35", "Chicago"},
		{"Diana", "28", "Boston"},
		{"Eve", "32", "Seattle"},
		{"Frank", "45", "Austin"},
		{"Grace", "29", "Denver"},
	}

	t := table.New(
		table.WithColumns(columns),
		table.WithRows(rows),
		table.WithFocused(true),
		table.WithHeight(10),
	)

	s := table.DefaultStyles()
	s.Header = s.Header.
		BorderStyle(lipgloss.NormalBorder()).
		BorderForeground(lipgloss.Color("#FF06B7")).
		Bold(true)
	s.Selected = s.Selected.
		Foreground(lipgloss.Color("#FF06B7")).
		Bold(true)
	t.SetStyles(s)

	return tableDemo{table: t}
}

func (d tableDemo) Init() tea.Cmd {
	return nil
}

func (d tableDemo) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	var cmd tea.Cmd
	d.table, cmd = d.table.Update(msg)
	return d, cmd
}

func (d tableDemo) View() string {
	container := lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(lipgloss.Color("#FF06B7")).
		Padding(1, 2)

	return container.Render(d.table.View())
}

// 6. Progress Demo
type progressDemo struct {
	progress progress.Model
	percent  float64
}

func newProgressDemo() tea.Model {
	p := progress.New(progress.WithDefaultGradient())
	return progressDemo{
		progress: p,
		percent:  0.4,
	}
}

func (d progressDemo) Init() tea.Cmd {
	return d.progress.SetPercent(d.percent)
}

func (d progressDemo) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "+", "=":
			d.percent = min(1.0, d.percent+0.1)
			return d, d.progress.SetPercent(d.percent)
		case "-", "_":
			d.percent = max(0.0, d.percent-0.1)
			return d, d.progress.SetPercent(d.percent)
		}
	case progress.FrameMsg:
		progressModel, cmd := d.progress.Update(msg)
		d.progress = progressModel.(progress.Model)
		return d, cmd
	}
	return d, nil
}

func (d progressDemo) View() string {
	container := lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(lipgloss.Color("#FF06B7")).
		Padding(2, 4).
		Width(60)

	content := "Progress indicator:\n\n"
	content += d.progress.View() + "\n\n"
	content += fmt.Sprintf("Progress: %.0f%%\n\n", d.percent*100)
	content += "Press + to increase, - to decrease"

	return container.Render(content)
}

// 7. Paginator Demo
type paginatorDemo struct {
	paginator paginator.Model
	content   []string
}

func newPaginatorDemo() tea.Model {
	p := paginator.New()
	p.Type = paginator.Dots
	p.PerPage = 1
	p.ActiveDot = lipgloss.NewStyle().Foreground(lipgloss.Color("#FF06B7")).Render("•")
	p.InactiveDot = lipgloss.NewStyle().Foreground(lipgloss.Color("#626262")).Render("•")

	content := []string{
		"Page 1: First page of content",
		"Page 2: Second page of content",
		"Page 3: Third page of content",
		"Page 4: Fourth page of content",
		"Page 5: Fifth page of content",
	}

	p.SetTotalPages(len(content))

	return paginatorDemo{
		paginator: p,
		content:   content,
	}
}

func (d paginatorDemo) Init() tea.Cmd {
	return nil
}

func (d paginatorDemo) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	var cmd tea.Cmd
	d.paginator, cmd = d.paginator.Update(msg)
	return d, cmd
}

func (d paginatorDemo) View() string {
	container := lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(lipgloss.Color("#FF06B7")).
		Padding(2, 4).
		Width(60)

	content := "Page navigation:\n\n"
	if d.paginator.Page < len(d.content) {
		content += d.content[d.paginator.Page] + "\n\n"
	}
	content += d.paginator.View() + "\n\n"
	content += "Use ← → or h/l to navigate pages"

	return container.Render(content)
}

// 8. Viewport Demo
type viewportDemo struct {
	viewport viewport.Model
	ready    bool
}

func newViewportDemo() tea.Model {
	vp := viewport.New(50, 12)

	var contentBuilder strings.Builder
	contentBuilder.WriteString("Scrollable Viewport Demo\n")
	contentBuilder.WriteString(strings.Repeat("═", 50) + "\n\n")

	for i := 1; i <= 50; i++ {
		contentBuilder.WriteString(fmt.Sprintf("Line %d: This is scrollable content\n", i))
	}

	vp.SetContent(contentBuilder.String())

	return viewportDemo{viewport: vp, ready: true}
}

func (d viewportDemo) Init() tea.Cmd {
	return nil
}

func (d viewportDemo) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	var cmd tea.Cmd
	d.viewport, cmd = d.viewport.Update(msg)
	return d, cmd
}

func (d viewportDemo) View() string {
	container := lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(lipgloss.Color("#FF06B7")).
		Padding(1, 2)

	return container.Render(d.viewport.View() + "\n\nUse ↑↓ or j/k to scroll")
}

// 9. FilePicker Demo
type filePickerDemo struct {
	filepicker filepicker.Model
}

func newFilePickerDemo() tea.Model {
	fp := filepicker.New()
	fp.CurrentDirectory = "."
	fp.Styles.Cursor = lipgloss.NewStyle().Foreground(lipgloss.Color("#FF06B7"))
	fp.Styles.Selected = lipgloss.NewStyle().Foreground(lipgloss.Color("#FF06B7"))

	return filePickerDemo{filepicker: fp}
}

func (d filePickerDemo) Init() tea.Cmd {
	return d.filepicker.Init()
}

func (d filePickerDemo) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	var cmd tea.Cmd
	d.filepicker, cmd = d.filepicker.Update(msg)
	return d, cmd
}

func (d filePickerDemo) View() string {
	return d.filepicker.View()
}

// 10. Timer Demo
type timerDemo struct {
	timer timer.Model
}

func newTimerDemo() tea.Model {
	return timerDemo{
		timer: timer.NewWithInterval(10*time.Second, time.Millisecond*100),
	}
}

func (d timerDemo) Init() tea.Cmd {
	return d.timer.Init()
}

func (d timerDemo) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case " ":
			return d, d.timer.Toggle()
		case "r":
			d.timer = timer.NewWithInterval(10*time.Second, time.Millisecond*100)
			return d, d.timer.Init()
		}
	}

	var cmd tea.Cmd
	d.timer, cmd = d.timer.Update(msg)
	return d, cmd
}

func (d timerDemo) View() string {
	container := lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(lipgloss.Color("#FF06B7")).
		Padding(2, 4).
		Width(60)

	timeStyle := lipgloss.NewStyle().
		Bold(true).
		Foreground(lipgloss.Color("#FFD700"))

	content := "Countdown Timer:\n\n"
	content += timeStyle.Render(fmt.Sprintf("   %s   ", d.timer.View())) + "\n\n"
	content += "Space: start/stop • r: reset"

	return container.Render(content)
}

// 11. Stopwatch Demo
type stopwatchDemo struct {
	stopwatch stopwatch.Model
}

func newStopwatchDemo() tea.Model {
	return stopwatchDemo{
		stopwatch: stopwatch.NewWithInterval(time.Millisecond * 100),
	}
}

func (d stopwatchDemo) Init() tea.Cmd {
	return d.stopwatch.Init()
}

func (d stopwatchDemo) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case " ":
			return d, d.stopwatch.Toggle()
		case "r":
			return d, d.stopwatch.Reset()
		}
	}

	var cmd tea.Cmd
	d.stopwatch, cmd = d.stopwatch.Update(msg)
	return d, cmd
}

func (d stopwatchDemo) View() string {
	container := lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(lipgloss.Color("#FF06B7")).
		Padding(2, 4).
		Width(60)

	timeStyle := lipgloss.NewStyle().
		Bold(true).
		Foreground(lipgloss.Color("#00FF00"))

	content := "Stopwatch:\n\n"
	content += timeStyle.Render(fmt.Sprintf("   %s   ", d.stopwatch.View())) + "\n\n"
	content += "Space: start/stop • r: reset"

	return container.Render(content)
}

// 12. Help Demo
type helpKeyMap struct {
	Up    key.Binding
	Down  key.Binding
	Left  key.Binding
	Right key.Binding
	Help  key.Binding
	Quit  key.Binding
}

func (k helpKeyMap) ShortHelp() []key.Binding {
	return []key.Binding{k.Help, k.Quit}
}

func (k helpKeyMap) FullHelp() [][]key.Binding {
	return [][]key.Binding{
		{k.Up, k.Down, k.Left, k.Right},
		{k.Help, k.Quit},
	}
}

type helpDemo struct {
	help     help.Model
	keys     helpKeyMap
	showFull bool
}

func newHelpDemo() tea.Model {
	return helpDemo{
		help: help.New(),
		keys: helpKeyMap{
			Up:    key.NewBinding(key.WithKeys("up", "k"), key.WithHelp("↑/k", "move up")),
			Down:  key.NewBinding(key.WithKeys("down", "j"), key.WithHelp("↓/j", "move down")),
			Left:  key.NewBinding(key.WithKeys("left", "h"), key.WithHelp("←/h", "move left")),
			Right: key.NewBinding(key.WithKeys("right", "l"), key.WithHelp("→/l", "move right")),
			Help:  key.NewBinding(key.WithKeys("?"), key.WithHelp("?", "toggle help")),
			Quit:  key.NewBinding(key.WithKeys("q"), key.WithHelp("q", "quit")),
		},
		showFull: false,
	}
}

func (d helpDemo) Init() tea.Cmd {
	return nil
}

func (d helpDemo) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "?":
			d.showFull = !d.showFull
		}
	}
	return d, nil
}

func (d helpDemo) View() string {
	container := lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(lipgloss.Color("#FF06B7")).
		Padding(2, 4).
		Width(60)

	content := "Help Component Demo:\n\n"

	if d.showFull {
		content += d.help.View(d.keys) + "\n\n"
		content += "Press ? to toggle short help"
	} else {
		content += d.help.ShortHelpView([]key.Binding{
			d.keys.Help,
			d.keys.Quit,
		}) + "\n\n"
		content += "Press ? to toggle full help"
	}

	return container.Render(content)
}

// 13. Key Demo
type keyDemo struct {
	keys        keyDemoKeyMap
	lastPressed string
}

type keyDemoKeyMap struct {
	Enter key.Binding
	Space key.Binding
	Tab   key.Binding
	Esc   key.Binding
}

func newKeyDemo() tea.Model {
	return keyDemo{
		keys: keyDemoKeyMap{
			Enter: key.NewBinding(
				key.WithKeys("enter"),
				key.WithHelp("enter", "confirm"),
			),
			Space: key.NewBinding(
				key.WithKeys(" "),
				key.WithHelp("space", "select"),
			),
			Tab: key.NewBinding(
				key.WithKeys("tab"),
				key.WithHelp("tab", "next"),
			),
			Esc: key.NewBinding(
				key.WithKeys("esc"),
				key.WithHelp("esc", "cancel"),
			),
		},
		lastPressed: "none",
	}
}

func (d keyDemo) Init() tea.Cmd {
	return nil
}

func (d keyDemo) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch {
		case key.Matches(msg, d.keys.Enter):
			d.lastPressed = "Enter"
		case key.Matches(msg, d.keys.Space):
			d.lastPressed = "Space"
		case key.Matches(msg, d.keys.Tab):
			d.lastPressed = "Tab"
		case key.Matches(msg, d.keys.Esc):
			d.lastPressed = "Esc"
		default:
			d.lastPressed = msg.String()
		}
	}
	return d, nil
}

func (d keyDemo) View() string {
	container := lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(lipgloss.Color("#FF06B7")).
		Padding(2, 4).
		Width(60)

	keyStyle := lipgloss.NewStyle().
		Foreground(lipgloss.Color("#FF06B7")).
		Bold(true)

	content := "Key Binding Demo:\n\n"
	content += "Press any key to see it detected!\n\n"
	content += "Last key pressed: " + keyStyle.Render(d.lastPressed) + "\n\n"
	content += "Configured bindings:\n"
	content += "• Enter: confirm\n"
	content += "• Space: select\n"
	content += "• Tab: next\n"
	content += "• Esc: cancel"

	return container.Render(content)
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
				{name: "Spinner", description: "Animated loading spinner", demoFunc: newSpinnerDemo},
				{name: "Text Input", description: "Single-line text input field", demoFunc: newTextInputDemo},
				{name: "Text Area", description: "Multi-line text input", demoFunc: newTextAreaDemo},
				{name: "List", description: "Interactive list component", demoFunc: newListDemo},
				{name: "Table", description: "Display tabular data", demoFunc: newTableDemo},
				{name: "Progress", description: "Progress bar indicator", demoFunc: newProgressDemo},
				{name: "Paginator", description: "Pagination controls", demoFunc: newPaginatorDemo},
				{name: "Viewport", description: "Scrollable content area", demoFunc: newViewportDemo},
				{name: "File Picker", description: "Navigate and select files", demoFunc: newFilePickerDemo},
				{name: "Timer", description: "Countdown timer component", demoFunc: newTimerDemo},
				{name: "Stopwatch", description: "Count up timer component", demoFunc: newStopwatchDemo},
				{name: "Help", description: "Auto-generated help view", demoFunc: newHelpDemo},
				{name: "Key", description: "Keybinding management", demoFunc: newKeyDemo},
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
	if m.activeDemo != nil {
		return m.activeDemo.Init()
	}
	return nil
}

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height

		// Propagate to active demo
		if m.activeDemo != nil {
			var cmd tea.Cmd
			m.activeDemo, cmd = m.activeDemo.Update(msg)
			return m, cmd
		}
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
				m.activeDemo = nil // Clear active demo
			}
			return m, nil

		case "up", "k":
			// Only handle navigation when NOT in demo screen
			if m.currentScreen != componentDemoScreen {
				if m.cursor > 0 {
					m.cursor--
				}
			}

		case "down", "j":
			// Only handle navigation when NOT in demo screen
			if m.currentScreen == landingScreen {
				if m.cursor < len(m.libraries)-1 {
					m.cursor++
				}
			} else if m.currentScreen == componentListScreen {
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
					comp := lib.components[m.cursor]
					m.selectedComp = comp.name
					m.currentScreen = componentDemoScreen

					// Initialize demo if demoFunc exists
					if comp.demoFunc != nil {
						m.activeDemo = comp.demoFunc()
						return m, m.activeDemo.Init()
					}
				}
			}
		}
	}

	// Delegate to active demo when in demo screen
	if m.currentScreen == componentDemoScreen && m.activeDemo != nil {
		var cmd tea.Cmd
		m.activeDemo, cmd = m.activeDemo.Update(msg)
		return m, cmd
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
		MarginBottom(1)

	helpStyle := lipgloss.NewStyle().
		Foreground(lipgloss.Color("#626262")).
		MarginTop(1)

	var s string
	s += titleStyle.Render(fmt.Sprintf("✨ %s Demo", m.selectedComp))
	s += "\n\n"

	// Use active demo's View() if available
	if m.activeDemo != nil {
		s += m.activeDemo.View()
	} else {
		// Fallback to static demos (Bubble Tea, Lip Gloss)
		contentStyle := lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(lipgloss.Color("#FF06B7")).
			Padding(2).
			Width(60)
		s += contentStyle.Render(m.renderDemo())
	}

	s += "\n\n"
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
