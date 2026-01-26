package views

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"github.com/mattogodoy/nametag-tui/internal/database"
	"github.com/mattogodoy/nametag-tui/internal/models"
	"github.com/mattogodoy/nametag-tui/internal/ui/styles"
)

// SettingsView displays and manages settings
type SettingsView struct {
	db     *database.DB
	user   *models.User
	styles styles.Styles
	width  int
	height int

	// Settings
	theme      models.Theme
	dateFormat models.DateFormat
	language   string

	// UI state
	focusedItem  int
	itemCount    int
	showExport   bool
	showImport   bool
	exportInput  textinput.Model
	importInput  textinput.Model
	exportStatus string
	importStatus string

	loaded bool
}

// NewSettingsView creates a new settings view
func NewSettingsView(db *database.DB, user *models.User, s styles.Styles) *SettingsView {
	exportInput := textinput.New()
	exportInput.Placeholder = "nametag-export.json"
	exportInput.Width = 40

	importInput := textinput.New()
	importInput.Placeholder = "path/to/import.json"
	importInput.Width = 40

	return &SettingsView{
		db:          db,
		user:        user,
		styles:      s,
		theme:       user.Theme,
		dateFormat:  user.DateFormat,
		language:    user.Language,
		itemCount:   5, // theme, dateFormat, language, export, import
		exportInput: exportInput,
		importInput: importInput,
	}
}

// Init implements View
func (v *SettingsView) Init() tea.Cmd {
	v.loaded = true
	return nil
}

// Update implements tea.Model
func (v *SettingsView) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	// Handle export mode
	if v.showExport {
		switch msg := msg.(type) {
		case tea.KeyMsg:
			switch msg.String() {
			case "esc":
				v.showExport = false
				v.exportInput.Blur()
				return v, nil
			case "enter":
				return v, v.doExport()
			}
		}

		var cmd tea.Cmd
		v.exportInput, cmd = v.exportInput.Update(msg)
		return v, cmd
	}

	// Handle import mode
	if v.showImport {
		switch msg := msg.(type) {
		case tea.KeyMsg:
			switch msg.String() {
			case "esc":
				v.showImport = false
				v.importInput.Blur()
				return v, nil
			case "enter":
				return v, v.doImport()
			}
		}

		var cmd tea.Cmd
		v.importInput, cmd = v.importInput.Update(msg)
		return v, cmd
	}

	switch msg := msg.(type) {
	case exportResultMsg:
		v.showExport = false
		v.exportInput.Blur()
		if msg.err != nil {
			v.exportStatus = "Error: " + msg.err.Error()
			return v, SendStatus("Export failed: "+msg.err.Error(), true)
		}
		v.exportStatus = "Exported to " + msg.path
		return v, SendStatus("Exported successfully to "+msg.path, false)

	case importResultMsg:
		v.showImport = false
		v.importInput.Blur()
		if msg.err != nil {
			v.importStatus = "Error: " + msg.err.Error()
			return v, SendStatus("Import failed: "+msg.err.Error(), true)
		}
		v.importStatus = "Imported successfully"
		return v, tea.Batch(SendStatus("Imported successfully", false), SendRefresh())

	case tea.KeyMsg:
		switch msg.String() {
		case "up", "k":
			v.focusedItem = (v.focusedItem - 1 + v.itemCount) % v.itemCount
			return v, nil
		case "down", "j":
			v.focusedItem = (v.focusedItem + 1) % v.itemCount
			return v, nil
		case "enter", " ":
			return v, v.handleSelect()
		case "left", "h":
			return v, v.handlePrev()
		case "right", "l":
			return v, v.handleNext()
		}
	}

	return v, nil
}

// View implements View
func (v *SettingsView) View() string {
	if !v.loaded {
		return v.styles.Content.Render("Loading settings...")
	}

	var sections []string

	// Title
	title := v.styles.Title.Render("Settings")
	sections = append(sections, title)

	// Theme setting
	themeLabel := "Theme"
	themeValue := string(v.theme)
	themeLine := v.renderSettingLine(0, themeLabel, themeValue, []string{"DARK", "LIGHT"})
	sections = append(sections, themeLine)

	// Date format setting
	dateLabel := "Date Format"
	dateValue := v.getDateFormatDisplay()
	dateLine := v.renderSettingLine(1, dateLabel, dateValue, []string{"MM/DD/YYYY", "DD/MM/YYYY", "YYYY-MM-DD"})
	sections = append(sections, dateLine)

	// Language setting
	langLabel := "Language"
	langValue := v.getLanguageDisplay()
	langLine := v.renderSettingLine(2, langLabel, langValue, []string{"English", "Spanish", "German", "Japanese", "Norwegian"})
	sections = append(sections, langLine)

	// Divider
	sections = append(sections, v.styles.Divider.Render(strings.Repeat("─", v.width-8)))

	// Export
	exportLine := v.renderActionLine(3, "Export Data", "Export all data to JSON file")
	sections = append(sections, exportLine)

	if v.showExport {
		sections = append(sections, v.styles.FormLabel.Render("Export to:"))
		sections = append(sections, v.styles.FormInputFocus.Render(v.exportInput.View()))
	}

	if v.exportStatus != "" {
		if strings.HasPrefix(v.exportStatus, "Error") {
			sections = append(sections, v.styles.StatusError.Render(v.exportStatus))
		} else {
			sections = append(sections, v.styles.StatusSuccess.Render(v.exportStatus))
		}
	}

	// Import
	importLine := v.renderActionLine(4, "Import Data", "Import data from JSON file")
	sections = append(sections, importLine)

	if v.showImport {
		sections = append(sections, v.styles.FormLabel.Render("Import from:"))
		sections = append(sections, v.styles.FormInputFocus.Render(v.importInput.View()))
	}

	if v.importStatus != "" {
		if strings.HasPrefix(v.importStatus, "Error") {
			sections = append(sections, v.styles.StatusError.Render(v.importStatus))
		} else {
			sections = append(sections, v.styles.StatusSuccess.Render(v.importStatus))
		}
	}

	// Help
	help := v.styles.Help.Render("↑/↓: navigate | ←/→: change | enter: select")
	sections = append(sections, "\n"+help)

	return v.styles.Content.Render(
		lipgloss.JoinVertical(lipgloss.Left, sections...),
	)
}

// renderSettingLine renders a setting with value selection
func (v *SettingsView) renderSettingLine(index int, label, value string, options []string) string {
	labelStyle := v.styles.FormLabel
	valueStyle := v.styles.BadgePrimary

	if v.focusedItem == index {
		labelStyle = v.styles.ListItemActive
	}

	// Find current option index
	currentIdx := 0
	for i, opt := range options {
		if strings.EqualFold(opt, value) || strings.HasPrefix(opt, value) {
			currentIdx = i
			break
		}
	}

	arrows := ""
	if v.focusedItem == index {
		leftArrow := "◀"
		rightArrow := "▶"
		if currentIdx > 0 {
			leftArrow = v.styles.StatusInfo.Render("◀")
		}
		if currentIdx < len(options)-1 {
			rightArrow = v.styles.StatusInfo.Render("▶")
		}
		arrows = " " + leftArrow + " " + rightArrow
	}

	return labelStyle.Render(label+":") + " " + valueStyle.Render(value) + arrows
}

// renderActionLine renders an action item
func (v *SettingsView) renderActionLine(index int, label, description string) string {
	labelStyle := v.styles.FormLabel
	descStyle := v.styles.TextMuted

	if v.focusedItem == index {
		labelStyle = v.styles.ListItemActive
	}

	return labelStyle.Render(label) + " - " + descStyle.Render(description)
}

// getDateFormatDisplay returns the display string for the current date format
func (v *SettingsView) getDateFormatDisplay() string {
	switch v.dateFormat {
	case models.DateFormatMDY:
		return "MM/DD/YYYY"
	case models.DateFormatDMY:
		return "DD/MM/YYYY"
	case models.DateFormatYMD:
		return "YYYY-MM-DD"
	default:
		return "MM/DD/YYYY"
	}
}

// getLanguageDisplay returns the display string for the current language
func (v *SettingsView) getLanguageDisplay() string {
	switch v.language {
	case "en":
		return "English"
	case "es-ES":
		return "Spanish"
	case "de-DE":
		return "German"
	case "ja-JP":
		return "Japanese"
	case "nb-NO":
		return "Norwegian"
	default:
		return "English"
	}
}

// handleSelect handles selection of the focused item
func (v *SettingsView) handleSelect() tea.Cmd {
	switch v.focusedItem {
	case 3: // Export
		v.showExport = true
		v.showImport = false
		v.exportInput.SetValue(fmt.Sprintf("nametag-export-%s.json", time.Now().Format("2006-01-02")))
		v.exportInput.Focus()
		return textinput.Blink
	case 4: // Import
		v.showImport = true
		v.showExport = false
		v.importInput.Focus()
		return textinput.Blink
	}
	return nil
}

// handlePrev handles left arrow / previous value
func (v *SettingsView) handlePrev() tea.Cmd {
	switch v.focusedItem {
	case 0: // Theme
		if v.theme == models.ThemeLight {
			v.theme = models.ThemeDark
		}
		return v.saveSettings()
	case 1: // Date format
		switch v.dateFormat {
		case models.DateFormatDMY:
			v.dateFormat = models.DateFormatMDY
		case models.DateFormatYMD:
			v.dateFormat = models.DateFormatDMY
		}
		return v.saveSettings()
	case 2: // Language
		langs := []string{"en", "es-ES", "de-DE", "ja-JP", "nb-NO"}
		for i, l := range langs {
			if l == v.language && i > 0 {
				v.language = langs[i-1]
				break
			}
		}
		return v.saveSettings()
	}
	return nil
}

// handleNext handles right arrow / next value
func (v *SettingsView) handleNext() tea.Cmd {
	switch v.focusedItem {
	case 0: // Theme
		if v.theme == models.ThemeDark {
			v.theme = models.ThemeLight
		}
		return v.saveSettings()
	case 1: // Date format
		switch v.dateFormat {
		case models.DateFormatMDY:
			v.dateFormat = models.DateFormatDMY
		case models.DateFormatDMY:
			v.dateFormat = models.DateFormatYMD
		}
		return v.saveSettings()
	case 2: // Language
		langs := []string{"en", "es-ES", "de-DE", "ja-JP", "nb-NO"}
		for i, l := range langs {
			if l == v.language && i < len(langs)-1 {
				v.language = langs[i+1]
				break
			}
		}
		return v.saveSettings()
	}
	return nil
}

// saveSettings saves the current settings
func (v *SettingsView) saveSettings() tea.Cmd {
	return func() tea.Msg {
		if err := v.db.UpdateUserSettings(v.user.ID, v.theme, v.dateFormat, v.language); err != nil {
			return StatusMsg{Message: "Failed to save settings: " + err.Error(), IsError: true}
		}

		// Update user object
		v.user.Theme = v.theme
		v.user.DateFormat = v.dateFormat
		v.user.Language = v.language

		// If theme changed, notify the app
		return ThemeChangedMsg{Dark: v.theme == models.ThemeDark}
	}
}

// exportResultMsg contains export result
type exportResultMsg struct {
	path string
	err  error
}

// importResultMsg contains import result
type importResultMsg struct {
	err error
}

// doExport performs the export
func (v *SettingsView) doExport() tea.Cmd {
	return func() tea.Msg {
		path := strings.TrimSpace(v.exportInput.Value())
		if path == "" {
			path = fmt.Sprintf("nametag-export-%s.json", time.Now().Format("2006-01-02"))
		}

		// Make path absolute if relative
		if !filepath.IsAbs(path) {
			cwd, _ := os.Getwd()
			path = filepath.Join(cwd, path)
		}

		err := v.db.ExportToFile(v.user.ID, path)
		return exportResultMsg{path: path, err: err}
	}
}

// doImport performs the import
func (v *SettingsView) doImport() tea.Cmd {
	return func() tea.Msg {
		path := strings.TrimSpace(v.importInput.Value())
		if path == "" {
			return importResultMsg{err: fmt.Errorf("path is required")}
		}

		// Make path absolute if relative
		if !filepath.IsAbs(path) {
			cwd, _ := os.Getwd()
			path = filepath.Join(cwd, path)
		}

		err := v.db.ImportFromFile(v.user.ID, path)
		return importResultMsg{err: err}
	}
}

// SetSize implements View
func (v *SettingsView) SetSize(width, height int) {
	v.width = width
	v.height = height
}

// IsEditing implements View
func (v *SettingsView) IsEditing() bool {
	return v.showExport || v.showImport
}
