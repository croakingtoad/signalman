// Package config provides configuration management for Nametag TUI
package config

import (
	"os"
	"path/filepath"
)

// Config holds the application configuration
type Config struct {
	DBPath string
}

// Load loads the configuration from environment and defaults
func Load() *Config {
	return &Config{
		DBPath: getDBPath(),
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
