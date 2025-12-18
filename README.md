# Charm Library Explorer

A beautiful TUI application built with Go and the Charm libraries to explore and learn about Bubble Tea, Bubbles, and Lip Gloss components.

## Features

- **Landing Page**: Select which Charm library to explore
- **Component List**: Browse available components in each library
- **Component Demos**: View interactive demos and descriptions of each component
- **Keyboard Navigation**: Easy-to-use keyboard controls

## Installation

Make sure you have Go installed (version 1.16 or later).

```bash
# Clone or navigate to the project directory
cd charm-explorer

# Install dependencies
go mod tidy

# Build the application
go build -o charm-explorer main.go
```

## Usage

Run the application:

```bash
./charm-explorer
```

### Keyboard Controls

- **Arrow Up/Down** (or **k/j**): Navigate through lists
- **Enter**: Select an item or move to the next screen
- **b**: Go back to the previous screen
- **q** or **Ctrl+C**: Quit the application

## Libraries Explored

### Bubble Tea
The Elm Architecture for Go - a framework for building terminal applications.

Components:
- Basic Example
- List Navigation
- Text Input

### Bubbles
Pre-built components for Bubble Tea applications.

Components:
- Spinner
- Text Input
- Text Area
- List
- Table
- Progress
- Paginator
- Viewport

### Lip Gloss
Style definitions for terminal layouts and text styling.

Components:
- Basic Styling
- Layouts
- Borders
- Colors

## Project Structure

```
charm-explorer/
├── main.go           # Main application code
├── go.mod           # Go module dependencies
├── go.sum           # Dependency checksums
└── README.md        # This file
```

## Learn More

- [Bubble Tea](https://github.com/charmbracelet/bubbletea) - TUI framework
- [Bubbles](https://github.com/charmbracelet/bubbles) - TUI components
- [Lip Gloss](https://github.com/charmbracelet/lipgloss) - Style definitions
- [Charm](https://charm.sh) - The Charm homepage

## License

MIT
