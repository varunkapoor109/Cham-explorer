package main

import (
	"fmt"
	"os"
	"strings"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/harmonica"
	"github.com/charmbracelet/huh"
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

// Matrix rain tick message
type matrixTickMsg time.Time

// Matrix rain column state
type matrixColumn struct {
	pos    float64          // Current position (can be fractional for smooth movement)
	vel    float64          // Current velocity
	speed  float64          // Target speed
	length int              // Length of the rain drop trail
	chars  []rune           // Characters in this column
	spring harmonica.Spring // Spring for smooth speed changes
}

// Matrix rain animation
type matrixRain struct {
	columns []matrixColumn
	width   int
	height  int
	frame   int
	chars   []rune // Pool of characters to use
}

func newMatrixRain(width, height int) *matrixRain {
	if width < 1 {
		width = 80
	}
	if height < 1 {
		height = 24
	}

	// Matrix-style characters (ASCII only for consistent width)
	chars := []rune("@#$%&*0123456789abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ!?<>{}[]|/\\~^")

	columns := make([]matrixColumn, width)
	for i := range columns {
		// Create spring for smooth speed changes
		spring := harmonica.NewSpring(harmonica.FPS(30), 3.0, 0.7)

		// Random initial state with staggered positions
		speed := 0.3 + float64(i%5)*0.15
		columns[i] = matrixColumn{
			pos:    float64(-(i*3 + i%7) % (height + 15)), // Stagger start positions
			vel:    speed,
			speed:  speed,
			length: 5 + (i % 10),
			chars:  make([]rune, height+20),
			spring: spring,
		}
		// Fill with random chars
		for j := range columns[i].chars {
			columns[i].chars[j] = chars[(i*7+j*13)%len(chars)]
		}
	}

	return &matrixRain{
		columns: columns,
		width:   width,
		height:  height,
		frame:   0,
		chars:   chars,
	}
}

func (m *matrixRain) Update() {
	m.frame++

	for i := range m.columns {
		col := &m.columns[i]

		// Update velocity with spring physics for smooth speed changes
		col.vel, _ = col.spring.Update(col.vel, 0, col.speed)

		// Move the column down
		col.pos += col.vel

		// Reset when off screen
		if col.pos > float64(m.height+col.length) {
			col.pos = float64(-col.length)
			// Vary speed for next drop
			col.speed = 0.2 + float64((m.frame+i)%7)*0.12
			col.length = 4 + (m.frame+i)%12
		}

		// Change characters periodically for that "digital rain" effect
		if m.frame%3 == 0 {
			randIdx := (m.frame/3 + i) % len(col.chars)
			col.chars[randIdx] = m.chars[(m.frame+i+randIdx)%len(m.chars)]
		}
	}
}

func (m *matrixRain) Resize(width, height int) {
	if width == m.width && height == m.height {
		return
	}
	// Recreate with new dimensions
	*m = *newMatrixRain(width, height)
}

func (m *matrixRain) View() string {
	// Build the matrix rain grid
	grid := make([][]string, m.height)
	for y := range grid {
		grid[y] = make([]string, m.width)
		for x := range grid[y] {
			grid[y][x] = " "
		}
	}

	// Color definitions for the rain effect - Charm pink/magenta gradient
	colors := []lipgloss.Style{
		lipgloss.NewStyle().Foreground(lipgloss.Color("#FFFFFF")).Bold(true), // Head (white)
		lipgloss.NewStyle().Foreground(lipgloss.Color("#FF06B7")),            // Charm pink
		lipgloss.NewStyle().Foreground(lipgloss.Color("#DD05A0")),
		lipgloss.NewStyle().Foreground(lipgloss.Color("#BB048A")),
		lipgloss.NewStyle().Foreground(lipgloss.Color("#990373")),
		lipgloss.NewStyle().Foreground(lipgloss.Color("#77025D")),
		lipgloss.NewStyle().Foreground(lipgloss.Color("#550146")),
		lipgloss.NewStyle().Foreground(lipgloss.Color("#330130")),
		lipgloss.NewStyle().Foreground(lipgloss.Color("#220020")), // Dim pink
	}

	// Render each column
	for x, col := range m.columns {
		if x >= m.width {
			break
		}

		headPos := int(col.pos)

		for i := 0; i < col.length; i++ {
			y := headPos - i
			if y >= 0 && y < m.height {
				charIdx := (y + m.frame/5) % len(col.chars)
				char := string(col.chars[charIdx])

				// Color based on position in trail (head is brightest)
				colorIdx := i
				if colorIdx >= len(colors) {
					colorIdx = len(colors) - 1
				}
				grid[y][x] = colors[colorIdx].Render(char)
			}
		}
	}

	// Build output string
	var sb strings.Builder
	for y := 0; y < m.height; y++ {
		for x := 0; x < m.width; x++ {
			sb.WriteString(grid[y][x])
		}
		if y < m.height-1 {
			sb.WriteString("\n")
		}
	}

	return sb.String()
}

func matrixTick() tea.Cmd {
	return tea.Tick(time.Second/30, func(t time.Time) tea.Msg {
		return matrixTickMsg(t)
	})
}

// Model represents the application state
type model struct {
	currentScreen screen
	cursor        int
	selectedLib   string
	selectedComp  string
	libraries     []library
	width         int
	height        int
	activeDemo    tea.Model    // Active component demo
	matrix        *matrixRain  // Matrix rain background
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

// ========== HUH LIBRARY DEMOS ==========

// Huh Input Demo
type huhInputDemo struct {
	input *huh.Input
	value string
}

func newHuhInputDemo() tea.Model {
	d := &huhInputDemo{value: ""}
	d.input = huh.NewInput().
		Title("Enter your name").
		Placeholder("Type here...").
		Value(&d.value)
	return d
}

func (d *huhInputDemo) Init() tea.Cmd {
	return d.input.Init()
}

func (d *huhInputDemo) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	form, cmd := d.input.Update(msg)
	if f, ok := form.(*huh.Input); ok {
		d.input = f
	}
	return d, cmd
}

func (d *huhInputDemo) View() string {
	container := lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(lipgloss.Color("#FF06B7")).
		Padding(2, 4).
		Width(60)

	content := "Huh Input Component:\n\n"
	content += d.input.View() + "\n\n"
	content += fmt.Sprintf("Current value: %q\n\n", d.value)
	content += "Type to enter text, Enter to submit"

	return container.Render(content)
}

// Huh Text Demo (multi-line)
type huhTextDemo struct {
	text  *huh.Text
	value string
}

func newHuhTextDemo() tea.Model {
	d := &huhTextDemo{value: ""}
	d.text = huh.NewText().
		Title("Enter a description").
		Placeholder("Write something...").
		Value(&d.value)
	return d
}

func (d *huhTextDemo) Init() tea.Cmd {
	return d.text.Init()
}

func (d *huhTextDemo) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	form, cmd := d.text.Update(msg)
	if f, ok := form.(*huh.Text); ok {
		d.text = f
	}
	return d, cmd
}

func (d *huhTextDemo) View() string {
	container := lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(lipgloss.Color("#FF06B7")).
		Padding(2, 4).
		Width(60)

	content := "Huh Text Component (Multi-line):\n\n"
	content += d.text.View() + "\n\n"
	lines := strings.Count(d.value, "\n") + 1
	if d.value == "" {
		lines = 0
	}
	content += fmt.Sprintf("Lines: %d\n\n", lines)
	content += "Multi-line text editing with Ctrl+J for newline"

	return container.Render(content)
}

// Huh Select Demo
type huhSelectDemo struct {
	sel      *huh.Select[string]
	selected string
}

func newHuhSelectDemo() tea.Model {
	d := &huhSelectDemo{selected: ""}
	d.sel = huh.NewSelect[string]().
		Title("Choose your favorite fruit").
		Options(
			huh.NewOption("Apple", "apple"),
			huh.NewOption("Banana", "banana"),
			huh.NewOption("Cherry", "cherry"),
			huh.NewOption("Dragon Fruit", "dragonfruit"),
			huh.NewOption("Elderberry", "elderberry"),
		).
		Value(&d.selected)
	return d
}

func (d *huhSelectDemo) Init() tea.Cmd {
	return d.sel.Init()
}

func (d *huhSelectDemo) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	form, cmd := d.sel.Update(msg)
	if f, ok := form.(*huh.Select[string]); ok {
		d.sel = f
	}
	return d, cmd
}

func (d *huhSelectDemo) View() string {
	container := lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(lipgloss.Color("#FF06B7")).
		Padding(2, 4).
		Width(60)

	content := "Huh Select Component:\n\n"
	content += d.sel.View() + "\n\n"
	if d.selected != "" {
		content += fmt.Sprintf("Selected: %s\n\n", d.selected)
	}
	content += "↑/↓: navigate • Enter: select"

	return container.Render(content)
}

// Huh MultiSelect Demo
type huhMultiSelectDemo struct {
	multiSel *huh.MultiSelect[string]
	selected []string
}

func newHuhMultiSelectDemo() tea.Model {
	d := &huhMultiSelectDemo{selected: []string{}}
	d.multiSel = huh.NewMultiSelect[string]().
		Title("Select your toppings").
		Options(
			huh.NewOption("Cheese", "cheese"),
			huh.NewOption("Pepperoni", "pepperoni"),
			huh.NewOption("Mushrooms", "mushrooms"),
			huh.NewOption("Olives", "olives"),
			huh.NewOption("Onions", "onions"),
			huh.NewOption("Peppers", "peppers"),
		).
		Value(&d.selected)
	return d
}

func (d *huhMultiSelectDemo) Init() tea.Cmd {
	return d.multiSel.Init()
}

func (d *huhMultiSelectDemo) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	form, cmd := d.multiSel.Update(msg)
	if f, ok := form.(*huh.MultiSelect[string]); ok {
		d.multiSel = f
	}
	return d, cmd
}

func (d *huhMultiSelectDemo) View() string {
	container := lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(lipgloss.Color("#FF06B7")).
		Padding(2, 4).
		Width(60)

	content := "Huh MultiSelect Component:\n\n"
	content += d.multiSel.View() + "\n\n"
	if len(d.selected) > 0 {
		content += fmt.Sprintf("Selected: %v\n\n", d.selected)
	}
	content += "↑/↓: navigate • Space: toggle • Enter: confirm"

	return container.Render(content)
}

// Huh Confirm Demo
type huhConfirmDemo struct {
	confirm   *huh.Confirm
	confirmed bool
}

func newHuhConfirmDemo() tea.Model {
	d := &huhConfirmDemo{confirmed: false}
	d.confirm = huh.NewConfirm().
		Title("Do you want to continue?").
		Affirmative("Yes!").
		Negative("No").
		Value(&d.confirmed)
	return d
}

func (d *huhConfirmDemo) Init() tea.Cmd {
	return d.confirm.Init()
}

func (d *huhConfirmDemo) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	form, cmd := d.confirm.Update(msg)
	if f, ok := form.(*huh.Confirm); ok {
		d.confirm = f
	}
	return d, cmd
}

func (d *huhConfirmDemo) View() string {
	container := lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(lipgloss.Color("#FF06B7")).
		Padding(2, 4).
		Width(60)

	content := "Huh Confirm Component:\n\n"
	content += d.confirm.View() + "\n\n"
	content += fmt.Sprintf("Current answer: %v\n\n", d.confirmed)
	content += "←/→ or y/n: toggle • Enter: confirm"

	return container.Render(content)
}

// ========== BUBBLE TEA INTERACTIVE DEMOS ==========

// Counter Demo (replaces Basic Example)
type counterDemo struct {
	count int
}

func newCounterDemo() tea.Model {
	return counterDemo{count: 0}
}

func (d counterDemo) Init() tea.Cmd {
	return nil
}

func (d counterDemo) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "+", "=":
			d.count++
		case "-", "_":
			d.count--
		case "r":
			d.count = 0
		}
	}
	return d, nil
}

func (d counterDemo) View() string {
	container := lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(lipgloss.Color("#FF06B7")).
		Padding(2, 4).
		Width(60)

	countStyle := lipgloss.NewStyle().
		Bold(true).
		Foreground(lipgloss.Color("#00FF00"))

	content := "Bubble Tea Counter Demo:\n\n"
	content += "The Elm Architecture in action!\n\n"
	content += "Count: " + countStyle.Render(fmt.Sprintf("%d", d.count)) + "\n\n"
	content += "+/-: increment/decrement • r: reset"

	return container.Render(content)
}

// BT List Demo (replaces List Navigation)
type btListItem struct {
	title, desc string
	selected    bool
}

func (i btListItem) Title() string       { return i.title }
func (i btListItem) Description() string { return i.desc }
func (i btListItem) FilterValue() string { return i.title }

type btListDemo struct {
	list     list.Model
	selected string
}

func newBTListDemo() tea.Model {
	items := []list.Item{
		btListItem{title: "Option 1", desc: "First option"},
		btListItem{title: "Option 2", desc: "Second option"},
		btListItem{title: "Option 3", desc: "Third option"},
		btListItem{title: "Option 4", desc: "Fourth option"},
		btListItem{title: "Option 5", desc: "Fifth option"},
	}

	delegate := list.NewDefaultDelegate()
	delegate.Styles.SelectedTitle = delegate.Styles.SelectedTitle.Foreground(lipgloss.Color("#FF06B7"))
	delegate.Styles.SelectedDesc = delegate.Styles.SelectedDesc.Foreground(lipgloss.Color("#FF06B7"))

	l := list.New(items, delegate, 50, 12)
	l.Title = "Navigate & Select"
	l.SetShowStatusBar(false)
	l.Styles.Title = l.Styles.Title.Foreground(lipgloss.Color("#FF06B7")).Bold(true)

	return btListDemo{list: l, selected: ""}
}

func (d btListDemo) Init() tea.Cmd {
	return nil
}

func (d btListDemo) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		if msg.String() == "enter" {
			if item, ok := d.list.SelectedItem().(btListItem); ok {
				d.selected = item.title
			}
		}
	}

	var cmd tea.Cmd
	d.list, cmd = d.list.Update(msg)
	return d, cmd
}

func (d btListDemo) View() string {
	container := lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(lipgloss.Color("#FF06B7")).
		Padding(1, 2)

	content := d.list.View()
	if d.selected != "" {
		content += "\n\n" + lipgloss.NewStyle().
			Foreground(lipgloss.Color("#00FF00")).
			Bold(true).
			Render(fmt.Sprintf("Selected: %s", d.selected))
	}

	return container.Render(content)
}

// BT TextInput Demo (replaces Text Input)
type btTextInputDemo struct {
	textInput textinput.Model
	submitted string
}

func newBTTextInputDemo() tea.Model {
	ti := textinput.New()
	ti.Placeholder = "Enter your message..."
	ti.Focus()
	ti.CharLimit = 100
	ti.Width = 40

	return btTextInputDemo{textInput: ti, submitted: ""}
}

func (d btTextInputDemo) Init() tea.Cmd {
	return textinput.Blink
}

func (d btTextInputDemo) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		if msg.String() == "enter" && d.textInput.Value() != "" {
			d.submitted = d.textInput.Value()
			d.textInput.SetValue("")
		}
	}

	var cmd tea.Cmd
	d.textInput, cmd = d.textInput.Update(msg)
	return d, cmd
}

func (d btTextInputDemo) View() string {
	container := lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(lipgloss.Color("#FF06B7")).
		Padding(2, 4).
		Width(60)

	content := "Bubble Tea Text Input Demo:\n\n"
	content += d.textInput.View() + "\n\n"

	if d.submitted != "" {
		content += lipgloss.NewStyle().
			Foreground(lipgloss.Color("#00FF00")).
			Render(fmt.Sprintf("Last submitted: %q", d.submitted)) + "\n\n"
	}

	content += "Type and press Enter to submit"

	return container.Render(content)
}

// ========== LIP GLOSS INTERACTIVE DEMOS ==========

// LG Basic Style Demo
type lgBasicStyleDemo struct {
	styleIndex int
	styles     []string
}

func newLGBasicStyleDemo() tea.Model {
	return lgBasicStyleDemo{
		styleIndex: 0,
		styles:     []string{"bold", "italic", "underline", "strikethrough", "combined"},
	}
}

func (d lgBasicStyleDemo) Init() tea.Cmd {
	return nil
}

func (d lgBasicStyleDemo) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "1":
			d.styleIndex = 0
		case "2":
			d.styleIndex = 1
		case "3":
			d.styleIndex = 2
		case "4":
			d.styleIndex = 3
		case "5":
			d.styleIndex = 4
		case "left", "h":
			d.styleIndex = (d.styleIndex - 1 + len(d.styles)) % len(d.styles)
		case "right", "l":
			d.styleIndex = (d.styleIndex + 1) % len(d.styles)
		}
	}
	return d, nil
}

func (d lgBasicStyleDemo) View() string {
	container := lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(lipgloss.Color("#FF06B7")).
		Padding(2, 4).
		Width(60)

	var styledText string
	sampleText := "Hello, Lip Gloss!"

	switch d.styles[d.styleIndex] {
	case "bold":
		styledText = lipgloss.NewStyle().Bold(true).Render(sampleText)
	case "italic":
		styledText = lipgloss.NewStyle().Italic(true).Render(sampleText)
	case "underline":
		styledText = lipgloss.NewStyle().Underline(true).Render(sampleText)
	case "strikethrough":
		styledText = lipgloss.NewStyle().Strikethrough(true).Render(sampleText)
	case "combined":
		styledText = lipgloss.NewStyle().
			Bold(true).
			Italic(true).
			Foreground(lipgloss.Color("#FF06B7")).
			Background(lipgloss.Color("#1a1a1a")).
			Padding(0, 2).
			Render(sampleText)
	}

	content := "Lip Gloss Basic Styling:\n\n"
	content += fmt.Sprintf("Current style: %s\n\n", d.styles[d.styleIndex])
	content += styledText + "\n\n"
	content += "1-5 or ←/→: switch styles"

	return container.Render(content)
}

// LG Layout Demo
type lgLayoutDemo struct {
	layoutIndex int
	layouts     []string
}

func newLGLayoutDemo() tea.Model {
	return lgLayoutDemo{
		layoutIndex: 0,
		layouts:     []string{"horizontal", "vertical", "grid"},
	}
}

func (d lgLayoutDemo) Init() tea.Cmd {
	return nil
}

func (d lgLayoutDemo) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "1":
			d.layoutIndex = 0
		case "2":
			d.layoutIndex = 1
		case "3":
			d.layoutIndex = 2
		case "left", "h":
			d.layoutIndex = (d.layoutIndex - 1 + len(d.layouts)) % len(d.layouts)
		case "right", "l":
			d.layoutIndex = (d.layoutIndex + 1) % len(d.layouts)
		}
	}
	return d, nil
}

func (d lgLayoutDemo) View() string {
	container := lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(lipgloss.Color("#FF06B7")).
		Padding(2, 4).
		Width(60)

	boxStyle := func(color string) lipgloss.Style {
		return lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(lipgloss.Color(color)).
			Padding(1, 2).
			Width(12).
			AlignHorizontal(lipgloss.Center)
	}

	box1 := boxStyle("#FF06B7").Render("Box 1")
	box2 := boxStyle("#00FF00").Render("Box 2")
	box3 := boxStyle("#0088FF").Render("Box 3")

	var layoutView string

	switch d.layouts[d.layoutIndex] {
	case "horizontal":
		layoutView = lipgloss.JoinHorizontal(lipgloss.Center, box1, " ", box2, " ", box3)
	case "vertical":
		layoutView = lipgloss.JoinVertical(lipgloss.Center, box1, box2, box3)
	case "grid":
		row1 := lipgloss.JoinHorizontal(lipgloss.Center, box1, " ", box2)
		layoutView = lipgloss.JoinVertical(lipgloss.Center, row1, box3)
	}

	content := "Lip Gloss Layouts:\n\n"
	content += fmt.Sprintf("Current layout: %s\n\n", d.layouts[d.layoutIndex])
	content += layoutView + "\n\n"
	content += "1-3 or ←/→: switch layouts"

	return container.Render(content)
}

// LG Border Demo
type lgBorderDemo struct {
	borderIndex int
	borders     []struct {
		name   string
		border lipgloss.Border
	}
}

func newLGBorderDemo() tea.Model {
	return lgBorderDemo{
		borderIndex: 0,
		borders: []struct {
			name   string
			border lipgloss.Border
		}{
			{"Normal", lipgloss.NormalBorder()},
			{"Rounded", lipgloss.RoundedBorder()},
			{"Thick", lipgloss.ThickBorder()},
			{"Double", lipgloss.DoubleBorder()},
			{"Hidden", lipgloss.HiddenBorder()},
		},
	}
}

func (d lgBorderDemo) Init() tea.Cmd {
	return nil
}

func (d lgBorderDemo) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "up", "k":
			d.borderIndex = (d.borderIndex - 1 + len(d.borders)) % len(d.borders)
		case "down", "j":
			d.borderIndex = (d.borderIndex + 1) % len(d.borders)
		case "1":
			d.borderIndex = 0
		case "2":
			d.borderIndex = 1
		case "3":
			d.borderIndex = 2
		case "4":
			d.borderIndex = 3
		case "5":
			d.borderIndex = 4
		}
	}
	return d, nil
}

func (d lgBorderDemo) View() string {
	container := lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(lipgloss.Color("#FF06B7")).
		Padding(2, 4).
		Width(60)

	currentBorder := d.borders[d.borderIndex]
	borderedBox := lipgloss.NewStyle().
		Border(currentBorder.border).
		BorderForeground(lipgloss.Color("#00FF00")).
		Padding(1, 3).
		Render("Sample bordered content")

	content := "Lip Gloss Border Styles:\n\n"
	content += fmt.Sprintf("Current: %s\n\n", currentBorder.name)
	content += borderedBox + "\n\n"

	// Show all borders as reference
	content += "All borders:\n"
	for i, b := range d.borders {
		indicator := "  "
		if i == d.borderIndex {
			indicator = "→ "
		}
		content += fmt.Sprintf("%s%d. %s\n", indicator, i+1, b.name)
	}
	content += "\n↑/↓ or 1-5: cycle borders"

	return container.Render(content)
}

// LG Color Demo
type lgColorDemo struct {
	colorIndex int
	colors     []struct {
		name string
		fg   string
		bg   string
	}
}

func newLGColorDemo() tea.Model {
	return lgColorDemo{
		colorIndex: 0,
		colors: []struct {
			name string
			fg   string
			bg   string
		}{
			{"Pink on Dark", "#FF06B7", "#1a1a1a"},
			{"Green on Black", "#00FF00", "#000000"},
			{"Blue on White", "#0066FF", "#FFFFFF"},
			{"Yellow on Purple", "#FFFF00", "#660066"},
			{"Cyan on Navy", "#00FFFF", "#000066"},
			{"Orange on Brown", "#FF8800", "#332211"},
		},
	}
}

func (d lgColorDemo) Init() tea.Cmd {
	return nil
}

func (d lgColorDemo) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "up", "k":
			d.colorIndex = (d.colorIndex - 1 + len(d.colors)) % len(d.colors)
		case "down", "j":
			d.colorIndex = (d.colorIndex + 1) % len(d.colors)
		case "left", "h":
			d.colorIndex = (d.colorIndex - 1 + len(d.colors)) % len(d.colors)
		case "right", "l":
			d.colorIndex = (d.colorIndex + 1) % len(d.colors)
		}
	}
	return d, nil
}

func (d lgColorDemo) View() string {
	container := lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(lipgloss.Color("#FF06B7")).
		Padding(2, 4).
		Width(60)

	currentColor := d.colors[d.colorIndex]
	coloredBox := lipgloss.NewStyle().
		Foreground(lipgloss.Color(currentColor.fg)).
		Background(lipgloss.Color(currentColor.bg)).
		Padding(1, 3).
		Bold(true).
		Render("Colored Text Sample")

	content := "Lip Gloss Colors:\n\n"
	content += fmt.Sprintf("Theme: %s\n", currentColor.name)
	content += fmt.Sprintf("FG: %s  BG: %s\n\n", currentColor.fg, currentColor.bg)
	content += coloredBox + "\n\n"

	// Color palette preview
	content += "All themes:\n"
	for i, c := range d.colors {
		indicator := "  "
		if i == d.colorIndex {
			indicator = "→ "
		}
		preview := lipgloss.NewStyle().
			Foreground(lipgloss.Color(c.fg)).
			Background(lipgloss.Color(c.bg)).
			Render("  ")
		content += fmt.Sprintf("%s%s %s\n", indicator, preview, c.name)
	}
	content += "\n↑/↓ or ←/→: cycle colors"

	return container.Render(content)
}

// Initialize the libraries and components
func initLibraries() []library {
	return []library{
		{
			name: "Bubble Tea",
			components: []component{
				{name: "Counter", description: "Simple counter (+/- to change)", demoFunc: newCounterDemo},
				{name: "List Navigation", description: "Navigate and select items", demoFunc: newBTListDemo},
				{name: "Text Input", description: "Interactive text input", demoFunc: newBTTextInputDemo},
			},
		},
		{
			name: "Bubbles",
			components: []component{
				{name: "Spinner", description: "Animated loading spinner", demoFunc: newSpinnerDemo},
				{name: "Text Input", description: "Single-line text input field", demoFunc: newTextInputDemo},
				{name: "Text Area", description: "Multi-line text input", demoFunc: newTextAreaDemo},
				{name: "List", description: "Interactive list component", demoFunc: newListDemo},
				{name: "Table", description: "Display tabular data (↑/↓ to navigate)", demoFunc: newTableDemo},
				{name: "Progress", description: "Progress bar indicator (+/- to adjust)", demoFunc: newProgressDemo},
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
				{name: "Basic Styling", description: "Toggle style variants (1-5 or ←/→)", demoFunc: newLGBasicStyleDemo},
				{name: "Layouts", description: "Switch layout arrangements (1-3 or ←/→)", demoFunc: newLGLayoutDemo},
				{name: "Borders", description: "Cycle border styles (↑/↓ or 1-5)", demoFunc: newLGBorderDemo},
				{name: "Colors", description: "Interactive color cycler (↑/↓/←/→)", demoFunc: newLGColorDemo},
			},
		},
		{
			name: "Huh",
			components: []component{
				{name: "Input", description: "Single-line text input with validation", demoFunc: newHuhInputDemo},
				{name: "Text", description: "Multi-line text input", demoFunc: newHuhTextDemo},
				{name: "Select", description: "Single selection from list (↑/↓ + Enter)", demoFunc: newHuhSelectDemo},
				{name: "MultiSelect", description: "Multiple selections (Space to toggle)", demoFunc: newHuhMultiSelectDemo},
				{name: "Confirm", description: "Yes/No prompt (←/→ or y/n)", demoFunc: newHuhConfirmDemo},
			},
		},
	}
}

func initialModel() model {
	return model{
		currentScreen: landingScreen,
		cursor:        0,
		libraries:     initLibraries(),
		matrix:        newMatrixRain(80, 24), // Will be resized on first WindowSizeMsg
	}
}

func (m model) Init() tea.Cmd {
	cmds := []tea.Cmd{matrixTick()}
	if m.activeDemo != nil {
		cmds = append(cmds, m.activeDemo.Init())
	}
	return tea.Batch(cmds...)
}

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case matrixTickMsg:
		// Update matrix rain animation on all screens
		m.matrix.Update()
		return m, matrixTick()

	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height

		// Resize matrix rain to fill the screen
		m.matrix.Resize(msg.Width, msg.Height)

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
	// Styles for the content box - Charm pink theme
	boxStyle := lipgloss.NewStyle().
		Border(lipgloss.DoubleBorder()).
		BorderForeground(lipgloss.Color("#FF06B7")).
		Background(lipgloss.Color("#0a0a0a")).
		Padding(1, 2)

	titleStyle := lipgloss.NewStyle().
		Bold(true).
		Foreground(lipgloss.Color("#FF06B7"))

	subtitleStyle := lipgloss.NewStyle().
		Foreground(lipgloss.Color("#DD05A0"))

	itemStyle := lipgloss.NewStyle().
		Foreground(lipgloss.Color("#CC0499"))

	selectedStyle := lipgloss.NewStyle().
		Foreground(lipgloss.Color("#FFFFFF")).
		Background(lipgloss.Color("#660055")).
		Bold(true)

	helpStyle := lipgloss.NewStyle().
		Foreground(lipgloss.Color("#77025D"))

	// Build the content
	var content strings.Builder

	content.WriteString(titleStyle.Render("  ╔═══════════════════════════════════╗"))
	content.WriteString("\n")
	content.WriteString(titleStyle.Render("  ║    CHARM LIBRARY EXPLORER         ║"))
	content.WriteString("\n")
	content.WriteString(titleStyle.Render("  ╚═══════════════════════════════════╝"))
	content.WriteString("\n\n")
	content.WriteString(subtitleStyle.Render("      Select a library to explore:"))
	content.WriteString("\n\n")

	for i, lib := range m.libraries {
		if m.cursor == i {
			content.WriteString(selectedStyle.Render(fmt.Sprintf("  ▶ %-34s", lib.name)))
		} else {
			content.WriteString(itemStyle.Render(fmt.Sprintf("    %-34s", lib.name)))
		}
		content.WriteString("\n")
	}

	content.WriteString("\n")
	content.WriteString(helpStyle.Render("  ↑/↓: navigate • enter: select • q: quit"))

	contentBox := boxStyle.Render(content.String())
	return m.renderWithMatrixBackground(contentBox)
}

// Helper function to render content box with matrix rain background
func (m model) renderWithMatrixBackground(contentBox string) string {
	contentLines := strings.Split(contentBox, "\n")
	boxHeight := len(contentLines)
	boxWidth := lipgloss.Width(contentBox)

	// Get the matrix rain background
	matrixBg := m.matrix.View()
	matrixLines := strings.Split(matrixBg, "\n")

	// Calculate position to center the content box
	startY := (m.height - boxHeight) / 2
	startX := (m.width - boxWidth) / 2

	if startY < 0 {
		startY = 0
	}
	if startX < 0 {
		startX = 0
	}

	// Build result by replacing matrix lines with content box lines where needed
	var result strings.Builder
	for y := 0; y < m.height && y < len(matrixLines); y++ {
		if y >= startY && y < startY+boxHeight {
			// This line should show the content box
			contentIdx := y - startY
			if contentIdx < len(contentLines) {
				leftPad := strings.Repeat(" ", startX)
				result.WriteString(leftPad)
				result.WriteString(contentLines[contentIdx])
			}
		} else {
			// Show matrix rain
			result.WriteString(matrixLines[y])
		}
		if y < m.height-1 {
			result.WriteString("\n")
		}
	}

	return result.String()
}

func (m model) renderComponentListScreen() string {
	// Box style for the component list - Charm pink theme
	boxStyle := lipgloss.NewStyle().
		Border(lipgloss.DoubleBorder()).
		BorderForeground(lipgloss.Color("#FF06B7")).
		Background(lipgloss.Color("#0a0a0a")).
		Padding(1, 2)

	titleStyle := lipgloss.NewStyle().
		Bold(true).
		Foreground(lipgloss.Color("#FF06B7"))

	itemStyle := lipgloss.NewStyle().
		Foreground(lipgloss.Color("#CC0499"))

	selectedStyle := lipgloss.NewStyle().
		Foreground(lipgloss.Color("#FFFFFF")).
		Background(lipgloss.Color("#660055")).
		Bold(true)

	descStyle := lipgloss.NewStyle().
		Foreground(lipgloss.Color("#AA0388")).
		Italic(true)

	helpStyle := lipgloss.NewStyle().
		Foreground(lipgloss.Color("#77025D"))

	lib := m.getSelectedLibrary()
	if lib == nil {
		return "Library not found"
	}

	var content strings.Builder
	content.WriteString(titleStyle.Render(fmt.Sprintf("  ╔═══════════════════════════════════╗")))
	content.WriteString("\n")
	content.WriteString(titleStyle.Render(fmt.Sprintf("  ║  %s Components                    ", lib.name)[:41] + "║"))
	content.WriteString("\n")
	content.WriteString(titleStyle.Render(fmt.Sprintf("  ╚═══════════════════════════════════╝")))
	content.WriteString("\n\n")

	for i, comp := range lib.components {
		if m.cursor == i {
			content.WriteString(selectedStyle.Render(fmt.Sprintf("  ▶ %-34s", comp.name)))
			content.WriteString("\n")
			content.WriteString(descStyle.Render(fmt.Sprintf("      %-32s", comp.description)))
		} else {
			content.WriteString(itemStyle.Render(fmt.Sprintf("    %-34s", comp.name)))
		}
		content.WriteString("\n")
	}

	content.WriteString("\n")
	content.WriteString(helpStyle.Render("  ↑/↓: navigate • enter: demo • b: back • q: quit"))

	contentBox := boxStyle.Render(content.String())
	return m.renderWithMatrixBackground(contentBox)
}

func (m model) renderComponentDemoScreen() string {
	// Box style for demo screen - Charm pink theme
	boxStyle := lipgloss.NewStyle().
		Border(lipgloss.DoubleBorder()).
		BorderForeground(lipgloss.Color("#FF06B7")).
		Background(lipgloss.Color("#0a0a0a")).
		Padding(1, 2)

	titleStyle := lipgloss.NewStyle().
		Bold(true).
		Foreground(lipgloss.Color("#FF06B7"))

	helpStyle := lipgloss.NewStyle().
		Foreground(lipgloss.Color("#77025D"))

	var content strings.Builder

	// Title
	title := fmt.Sprintf("  ══════ %s Demo ══════  ", m.selectedComp)
	content.WriteString(titleStyle.Render(title))
	content.WriteString("\n\n")

	// Use active demo's View() if available
	if m.activeDemo != nil {
		content.WriteString(m.activeDemo.View())
	} else {
		// Fallback to static demos
		content.WriteString(m.renderDemo())
	}

	content.WriteString("\n\n")
	content.WriteString(helpStyle.Render("  b: back • q: quit"))

	contentBox := boxStyle.Render(content.String())
	return m.renderWithMatrixBackground(contentBox)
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
