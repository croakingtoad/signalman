// Package styles defines the visual styles for the Nametag TUI
package styles

import (
	"github.com/charmbracelet/lipgloss"
)

// Theme represents a color theme
type Theme struct {
	Name string

	// Base colors
	Background lipgloss.Color
	Foreground lipgloss.Color
	Muted      lipgloss.Color

	// Accent colors
	Primary   lipgloss.Color
	Secondary lipgloss.Color
	Accent    lipgloss.Color

	// Status colors
	Success lipgloss.Color
	Warning lipgloss.Color
	Error   lipgloss.Color
	Info    lipgloss.Color

	// UI element colors
	Border      lipgloss.Color
	BorderFocus lipgloss.Color
	Selection   lipgloss.Color
	SelectionBg lipgloss.Color
}

// Dark theme colors
var DarkTheme = Theme{
	Name:        "dark",
	Background:  lipgloss.Color("#1a1b26"),
	Foreground:  lipgloss.Color("#c0caf5"),
	Muted:       lipgloss.Color("#565f89"),
	Primary:     lipgloss.Color("#7aa2f7"),
	Secondary:   lipgloss.Color("#bb9af7"),
	Accent:      lipgloss.Color("#7dcfff"),
	Success:     lipgloss.Color("#9ece6a"),
	Warning:     lipgloss.Color("#e0af68"),
	Error:       lipgloss.Color("#f7768e"),
	Info:        lipgloss.Color("#2ac3de"),
	Border:      lipgloss.Color("#3b4261"),
	BorderFocus: lipgloss.Color("#7aa2f7"),
	Selection:   lipgloss.Color("#7aa2f7"),
	SelectionBg: lipgloss.Color("#283457"),
}

// Light theme colors
var LightTheme = Theme{
	Name:        "light",
	Background:  lipgloss.Color("#f8f8f2"),
	Foreground:  lipgloss.Color("#343b58"),
	Muted:       lipgloss.Color("#9699a3"),
	Primary:     lipgloss.Color("#34548a"),
	Secondary:   lipgloss.Color("#5a4a78"),
	Accent:      lipgloss.Color("#166775"),
	Success:     lipgloss.Color("#485e30"),
	Warning:     lipgloss.Color("#8c6c3e"),
	Error:       lipgloss.Color("#8c4351"),
	Info:        lipgloss.Color("#0f4b6e"),
	Border:      lipgloss.Color("#c0cedb"),
	BorderFocus: lipgloss.Color("#34548a"),
	Selection:   lipgloss.Color("#34548a"),
	SelectionBg: lipgloss.Color("#d5dbe5"),
}

// CurrentTheme is the active theme
var CurrentTheme = DarkTheme

// SetTheme sets the current theme
func SetTheme(dark bool) {
	if dark {
		CurrentTheme = DarkTheme
	} else {
		CurrentTheme = LightTheme
	}
}

// Styles contains all UI styles
type Styles struct {
	// App-level styles
	App            lipgloss.Style
	Header         lipgloss.Style
	HeaderTitle    lipgloss.Style
	HeaderSubtitle lipgloss.Style
	Footer         lipgloss.Style
	FooterKey      lipgloss.Style
	FooterValue    lipgloss.Style

	// Navigation
	TabBar    lipgloss.Style
	Tab       lipgloss.Style
	TabActive lipgloss.Style

	// Content
	Content   lipgloss.Style
	Title     lipgloss.Style
	Subtitle  lipgloss.Style
	Text      lipgloss.Style
	TextMuted lipgloss.Style

	// List/Table
	ListItem       lipgloss.Style
	ListItemActive lipgloss.Style
	TableHeader    lipgloss.Style
	TableCell      lipgloss.Style

	// Forms
	FormLabel      lipgloss.Style
	FormInput      lipgloss.Style
	FormInputFocus lipgloss.Style
	FormHelp       lipgloss.Style

	// Buttons
	Button       lipgloss.Style
	ButtonActive lipgloss.Style
	ButtonDanger lipgloss.Style

	// Cards/Panels
	Card      lipgloss.Style
	CardTitle lipgloss.Style

	// Status
	StatusSuccess lipgloss.Style
	StatusWarning lipgloss.Style
	StatusError   lipgloss.Style
	StatusInfo    lipgloss.Style

	// Badges/Pills
	Badge          lipgloss.Style
	BadgePrimary   lipgloss.Style
	BadgeSecondary lipgloss.Style

	// Modal
	ModalOverlay lipgloss.Style
	Modal        lipgloss.Style
	ModalTitle   lipgloss.Style

	// Misc
	Divider lipgloss.Style
	Empty   lipgloss.Style
	Help    lipgloss.Style
}

// NewStyles creates a new Styles instance based on the current theme
func NewStyles() Styles {
	t := CurrentTheme

	return Styles{
		App: lipgloss.NewStyle().
			Background(t.Background).
			Foreground(t.Foreground),

		Header: lipgloss.NewStyle().
			Bold(true).
			Foreground(t.Primary).
			BorderStyle(lipgloss.NormalBorder()).
			BorderBottom(true).
			BorderForeground(t.Border).
			Padding(0, 1),

		HeaderTitle: lipgloss.NewStyle().
			Bold(true).
			Foreground(t.Primary),

		HeaderSubtitle: lipgloss.NewStyle().
			Foreground(t.Muted),

		Footer: lipgloss.NewStyle().
			Foreground(t.Muted).
			BorderStyle(lipgloss.NormalBorder()).
			BorderTop(true).
			BorderForeground(t.Border).
			Padding(0, 1),

		FooterKey: lipgloss.NewStyle().
			Bold(true).
			Foreground(t.Accent),

		FooterValue: lipgloss.NewStyle().
			Foreground(t.Muted),

		TabBar: lipgloss.NewStyle().
			BorderStyle(lipgloss.NormalBorder()).
			BorderBottom(true).
			BorderForeground(t.Border).
			Padding(0, 1),

		Tab: lipgloss.NewStyle().
			Foreground(t.Muted).
			Padding(0, 2),

		TabActive: lipgloss.NewStyle().
			Bold(true).
			Foreground(t.Primary).
			Background(t.SelectionBg).
			Padding(0, 2),

		Content: lipgloss.NewStyle().
			Padding(1, 2),

		Title: lipgloss.NewStyle().
			Bold(true).
			Foreground(t.Foreground).
			MarginBottom(1),

		Subtitle: lipgloss.NewStyle().
			Foreground(t.Muted).
			MarginBottom(1),

		Text: lipgloss.NewStyle().
			Foreground(t.Foreground),

		TextMuted: lipgloss.NewStyle().
			Foreground(t.Muted),

		ListItem: lipgloss.NewStyle().
			Foreground(t.Foreground).
			Padding(0, 1),

		ListItemActive: lipgloss.NewStyle().
			Bold(true).
			Foreground(t.Selection).
			Background(t.SelectionBg).
			Padding(0, 1),

		TableHeader: lipgloss.NewStyle().
			Bold(true).
			Foreground(t.Primary).
			BorderStyle(lipgloss.NormalBorder()).
			BorderBottom(true).
			BorderForeground(t.Border),

		TableCell: lipgloss.NewStyle().
			Foreground(t.Foreground).
			Padding(0, 1),

		FormLabel: lipgloss.NewStyle().
			Bold(true).
			Foreground(t.Foreground),

		FormInput: lipgloss.NewStyle().
			BorderStyle(lipgloss.RoundedBorder()).
			BorderForeground(t.Border).
			Padding(0, 1),

		FormInputFocus: lipgloss.NewStyle().
			BorderStyle(lipgloss.RoundedBorder()).
			BorderForeground(t.BorderFocus).
			Padding(0, 1),

		FormHelp: lipgloss.NewStyle().
			Foreground(t.Muted).
			Italic(true),

		Button: lipgloss.NewStyle().
			Bold(true).
			Foreground(t.Foreground).
			Background(t.Border).
			Padding(0, 2),

		ButtonActive: lipgloss.NewStyle().
			Bold(true).
			Foreground(t.Background).
			Background(t.Primary).
			Padding(0, 2),

		ButtonDanger: lipgloss.NewStyle().
			Bold(true).
			Foreground(t.Background).
			Background(t.Error).
			Padding(0, 2),

		Card: lipgloss.NewStyle().
			BorderStyle(lipgloss.RoundedBorder()).
			BorderForeground(t.Border).
			Padding(1, 2),

		CardTitle: lipgloss.NewStyle().
			Bold(true).
			Foreground(t.Primary).
			MarginBottom(1),

		StatusSuccess: lipgloss.NewStyle().
			Foreground(t.Success),

		StatusWarning: lipgloss.NewStyle().
			Foreground(t.Warning),

		StatusError: lipgloss.NewStyle().
			Foreground(t.Error),

		StatusInfo: lipgloss.NewStyle().
			Foreground(t.Info),

		Badge: lipgloss.NewStyle().
			Foreground(t.Foreground).
			Background(t.Border).
			Padding(0, 1),

		BadgePrimary: lipgloss.NewStyle().
			Bold(true).
			Foreground(t.Background).
			Background(t.Primary).
			Padding(0, 1),

		BadgeSecondary: lipgloss.NewStyle().
			Foreground(t.Background).
			Background(t.Secondary).
			Padding(0, 1),

		ModalOverlay: lipgloss.NewStyle().
			Background(lipgloss.Color("#00000088")),

		Modal: lipgloss.NewStyle().
			BorderStyle(lipgloss.RoundedBorder()).
			BorderForeground(t.Primary).
			Background(t.Background).
			Padding(1, 2),

		ModalTitle: lipgloss.NewStyle().
			Bold(true).
			Foreground(t.Primary).
			MarginBottom(1),

		Divider: lipgloss.NewStyle().
			Foreground(t.Border),

		Empty: lipgloss.NewStyle().
			Foreground(t.Muted).
			Italic(true).
			Align(lipgloss.Center),

		Help: lipgloss.NewStyle().
			Foreground(t.Muted),
	}
}

// DefaultStyles returns styles with default theme
var DefaultStyles = NewStyles()

// Refresh refreshes the default styles with current theme
func Refresh() {
	DefaultStyles = NewStyles()
}
