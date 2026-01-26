// Package views implements the different TUI views
package views

import (
	tea "github.com/charmbracelet/bubbletea"
)

// View is the interface that all views must implement
type View interface {
	tea.Model
	SetSize(width, height int)
	IsEditing() bool
}

// StatusMsg is sent to show a status message
type StatusMsg struct {
	Message string
	IsError bool
}

// RefreshMsg is sent to refresh the current view
type RefreshMsg struct{}

// ThemeChangedMsg is sent when the theme changes
type ThemeChangedMsg struct {
	Dark bool
}

// NavigateToPersonMsg is sent to navigate to a person's details
type NavigateToPersonMsg struct {
	PersonID string
}

// NavigateToGroupMsg is sent to navigate to a group's details
type NavigateToGroupMsg struct {
	GroupID string
}

// SendStatus sends a status message
func SendStatus(msg string, isError bool) tea.Cmd {
	return func() tea.Msg {
		return StatusMsg{Message: msg, IsError: isError}
	}
}

// SendRefresh sends a refresh message
func SendRefresh() tea.Cmd {
	return func() tea.Msg {
		return RefreshMsg{}
	}
}

// SendThemeChanged sends a theme changed message
func SendThemeChanged(dark bool) tea.Cmd {
	return func() tea.Msg {
		return ThemeChangedMsg{Dark: dark}
	}
}
