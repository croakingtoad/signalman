# Nametag TUI

A terminal user interface (TUI) for Nametag - a personal relationships manager. Built with [Bubbletea](https://github.com/charmbracelet/bubbletea) and related Charm libraries.

## Features

- **People Management**: Add, edit, and delete contacts with flexible attributes (name, surname, nickname, notes)
- **Groups**: Organize your contacts into custom groups
- **Relationship Types**: Define custom relationship types (parent, friend, colleague, etc.)
- **Relationships**: Map connections between people in your network
- **Important Dates**: Track birthdays, anniversaries, and other significant dates
- **Dashboard**: Overview with statistics and upcoming birthdays
- **Search**: Quickly find people in your network
- **Settings**: Customize theme (dark/light), date format, and language
- **Import/Export**: Backup and restore your data as JSON
- **Keyboard-Driven**: Full keyboard navigation with vim-style bindings

## Installation

### From Source

```bash
cd tui
go build -o nametag ./cmd/nametag
./nametag
```

### Requirements

- Go 1.21 or later
- SQLite (bundled via go-sqlite3)

## Usage

### Keyboard Shortcuts

#### Global
- `1-5`: Switch to tab (Dashboard, People, Groups, Relationships, Settings)
- `Tab`/`Shift+Tab`: Cycle through tabs
- `?`: Toggle help
- `q` or `Ctrl+C`: Quit

#### List Views
- `j`/`k` or `↑`/`↓`: Navigate items
- `Enter`: View details / Select
- `n` or `a`: New item
- `e`: Edit selected item
- `d`: Delete selected item
- `r`: Refresh
- `/`: Search (in People view)

#### Forms
- `Tab`/`↓`: Next field
- `Shift+Tab`/`↑`: Previous field
- `Ctrl+S`: Save
- `Esc`: Cancel

#### Settings
- `↑`/`↓`: Navigate options
- `←`/`→`: Change value
- `Enter`: Activate action (export/import)

## Data Storage

The database is stored at:
- Linux: `~/.local/share/nametag/nametag.db`
- macOS: `~/.local/share/nametag/nametag.db`

You can override this by setting the `NAMETAG_DB` environment variable:
```bash
NAMETAG_DB=/path/to/custom.db ./nametag
```

## Architecture

```
tui/
├── cmd/nametag/          # Main entry point
├── internal/
│   ├── database/         # SQLite database layer
│   ├── models/           # Data models
│   └── ui/
│       ├── views/        # Individual view components
│       ├── components/   # Reusable UI components
│       └── styles/       # Visual styling (themes, colors)
└── pkg/
    └── graph/            # ASCII network graph visualization
```

## Technologies

- [Bubbletea](https://github.com/charmbracelet/bubbletea) - TUI framework
- [Bubbles](https://github.com/charmbracelet/bubbles) - TUI components
- [Lipgloss](https://github.com/charmbracelet/lipgloss) - Styling
- [Huh](https://github.com/charmbracelet/huh) - Form components
- [go-sqlite3](https://github.com/mattn/go-sqlite3) - SQLite driver

## License

Same as the main Nametag project - AGPL-3.0
