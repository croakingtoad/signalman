// Package main is the entry point for the Nametag TUI application
package main

import (
	"fmt"
	"os"
	"path/filepath"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/mattogodoy/nametag-tui/internal/database"
	"github.com/mattogodoy/nametag-tui/internal/ui"
)

func main() {
	// Determine database path
	dbPath := getDBPath()

	// Initialize database
	db, err := database.New(dbPath)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Failed to initialize database: %v\n", err)
		os.Exit(1)
	}
	defer db.Close()

	// Ensure default user exists
	user, err := db.EnsureDefaultUser()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Failed to initialize user: %v\n", err)
		os.Exit(1)
	}

	// Create the TUI application
	app := ui.NewApp(db, user)

	// Run the program
	p := tea.NewProgram(app, tea.WithAltScreen(), tea.WithMouseCellMotion())

	if _, err := p.Run(); err != nil {
		fmt.Fprintf(os.Stderr, "Error running program: %v\n", err)
		os.Exit(1)
	}
}

// getDBPath returns the path to the database file
func getDBPath() string {
	// Check for explicit path via environment variable
	if path := os.Getenv("NAMETAG_DB"); path != "" {
		return path
	}

	// Use XDG data directory or fallback to home directory
	var dataDir string
	if xdgData := os.Getenv("XDG_DATA_HOME"); xdgData != "" {
		dataDir = filepath.Join(xdgData, "nametag")
	} else if home, err := os.UserHomeDir(); err == nil {
		dataDir = filepath.Join(home, ".local", "share", "nametag")
	} else {
		// Fallback to current directory
		dataDir = "."
	}

	return filepath.Join(dataDir, "nametag.db")
}
