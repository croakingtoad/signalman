// Package ui implements the main TUI application
package ui

import (
	"fmt"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"github.com/mattogodoy/nametag-tui/internal/database"
	"github.com/mattogodoy/nametag-tui/internal/models"
	"github.com/mattogodoy/nametag-tui/internal/ui/styles"
	"github.com/mattogodoy/nametag-tui/internal/ui/views"
)

// Tab represents a navigation tab
type Tab int

const (
	TabDashboard Tab = iota
	TabPeople
	TabGroups
	TabRelationshipTypes
	TabSettings
)

// String returns the tab name
func (t Tab) String() string {
	switch t {
	case TabDashboard:
		return "Dashboard"
	case TabPeople:
		return "People"
	case TabGroups:
		return "Groups"
	case TabRelationshipTypes:
		return "Relationships"
	case TabSettings:
		return "Settings"
	default:
		return ""
	}
}

// App is the main application model
type App struct {
	db          *database.DB
	user        *models.User
	styles      styles.Styles
	width       int
	height      int
	activeTab   Tab
	tabs        []Tab
	showHelp    bool
	statusMsg   string
	statusIsErr bool

	// Views
	dashboardView *views.DashboardView
	peopleView    *views.PeopleView
	groupsView    *views.GroupsView
	relTypesView  *views.RelationshipTypesView
	settingsView  *views.SettingsView

	// Active view interface
	activeView views.View
}

// NewApp creates a new application
func NewApp(db *database.DB, user *models.User) *App {
	s := styles.NewStyles()

	app := &App{
		db:        db,
		user:      user,
		styles:    s,
		activeTab: TabDashboard,
		tabs:      []Tab{TabDashboard, TabPeople, TabGroups, TabRelationshipTypes, TabSettings},
	}

	// Initialize views
	app.dashboardView = views.NewDashboardView(db, user, s)
	app.peopleView = views.NewPeopleView(db, user, s)
	app.groupsView = views.NewGroupsView(db, user, s)
	app.relTypesView = views.NewRelationshipTypesView(db, user, s)
	app.settingsView = views.NewSettingsView(db, user, s)

	app.activeView = app.dashboardView

	return app
}

// Init implements tea.Model
func (a *App) Init() tea.Cmd {
	return tea.Batch(
		a.activeView.Init(),
		tea.SetWindowTitle("Nametag - Personal Relationships Manager"),
	)
}

// Update implements tea.Model
func (a *App) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	var cmds []tea.Cmd

	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		a.width = msg.Width
		a.height = msg.Height
		// Update all views with new size
		contentHeight := a.height - 6 // Account for header and footer
		a.dashboardView.SetSize(a.width, contentHeight)
		a.peopleView.SetSize(a.width, contentHeight)
		a.groupsView.SetSize(a.width, contentHeight)
		a.relTypesView.SetSize(a.width, contentHeight)
		a.settingsView.SetSize(a.width, contentHeight)

	case tea.KeyMsg:
		// Global key bindings
		switch msg.String() {
		case "ctrl+c", "q":
			if !a.activeView.IsEditing() {
				return a, tea.Quit
			}
		case "?":
			if !a.activeView.IsEditing() {
				a.showHelp = !a.showHelp
				return a, nil
			}
		case "1":
			if !a.activeView.IsEditing() {
				return a, a.switchTab(TabDashboard)
			}
		case "2":
			if !a.activeView.IsEditing() {
				return a, a.switchTab(TabPeople)
			}
		case "3":
			if !a.activeView.IsEditing() {
				return a, a.switchTab(TabGroups)
			}
		case "4":
			if !a.activeView.IsEditing() {
				return a, a.switchTab(TabRelationshipTypes)
			}
		case "5":
			if !a.activeView.IsEditing() {
				return a, a.switchTab(TabSettings)
			}
		case "tab":
			if !a.activeView.IsEditing() {
				nextTab := (int(a.activeTab) + 1) % len(a.tabs)
				return a, a.switchTab(Tab(nextTab))
			}
		case "shift+tab":
			if !a.activeView.IsEditing() {
				prevTab := (int(a.activeTab) - 1 + len(a.tabs)) % len(a.tabs)
				return a, a.switchTab(Tab(prevTab))
			}
		}

	case views.StatusMsg:
		a.statusMsg = msg.Message
		a.statusIsErr = msg.IsError
		return a, nil

	case views.RefreshMsg:
		return a, a.activeView.Init()

	case views.ThemeChangedMsg:
		styles.SetTheme(msg.Dark)
		styles.Refresh()
		a.styles = styles.NewStyles()
		// Reinitialize views with new styles
		a.dashboardView = views.NewDashboardView(a.db, a.user, a.styles)
		a.peopleView = views.NewPeopleView(a.db, a.user, a.styles)
		a.groupsView = views.NewGroupsView(a.db, a.user, a.styles)
		a.relTypesView = views.NewRelationshipTypesView(a.db, a.user, a.styles)
		a.settingsView = views.NewSettingsView(a.db, a.user, a.styles)
		a.activeView = a.getViewForTab(a.activeTab)
		contentHeight := a.height - 6
		a.activeView.SetSize(a.width, contentHeight)
		return a, a.activeView.Init()
	}

	// Pass message to active view
	var cmd tea.Cmd
	updatedView, cmd := a.activeView.Update(msg)
	a.activeView = updatedView.(views.View)
	cmds = append(cmds, cmd)

	return a, tea.Batch(cmds...)
}

// View implements tea.Model
func (a *App) View() string {
	if a.width == 0 || a.height == 0 {
		return "Loading..."
	}

	// Build the UI
	header := a.renderHeader()
	tabs := a.renderTabs()
	content := a.activeView.View()
	footer := a.renderFooter()

	// Calculate content height
	headerHeight := lipgloss.Height(header)
	tabsHeight := lipgloss.Height(tabs)
	footerHeight := lipgloss.Height(footer)
	contentHeight := a.height - headerHeight - tabsHeight - footerHeight

	// Ensure content fits
	contentStyle := lipgloss.NewStyle().
		Width(a.width).
		Height(contentHeight)

	return lipgloss.JoinVertical(
		lipgloss.Left,
		header,
		tabs,
		contentStyle.Render(content),
		footer,
	)
}

// switchTab switches to the specified tab
func (a *App) switchTab(tab Tab) tea.Cmd {
	a.activeTab = tab
	a.activeView = a.getViewForTab(tab)
	contentHeight := a.height - 6
	a.activeView.SetSize(a.width, contentHeight)
	return a.activeView.Init()
}

// getViewForTab returns the view for the specified tab
func (a *App) getViewForTab(tab Tab) views.View {
	switch tab {
	case TabDashboard:
		return a.dashboardView
	case TabPeople:
		return a.peopleView
	case TabGroups:
		return a.groupsView
	case TabRelationshipTypes:
		return a.relTypesView
	case TabSettings:
		return a.settingsView
	default:
		return a.dashboardView
	}
}

// renderHeader renders the application header
func (a *App) renderHeader() string {
	title := a.styles.HeaderTitle.Render("Nametag")
	subtitle := a.styles.HeaderSubtitle.Render(" - Personal Relationships Manager")

	return a.styles.Header.
		Width(a.width).
		Render(title + subtitle)
}

// renderTabs renders the tab bar
func (a *App) renderTabs() string {
	var tabs []string
	for i, tab := range a.tabs {
		tabStr := fmt.Sprintf(" %d:%s ", i+1, tab.String())
		if tab == a.activeTab {
			tabs = append(tabs, a.styles.TabActive.Render(tabStr))
		} else {
			tabs = append(tabs, a.styles.Tab.Render(tabStr))
		}
	}

	return a.styles.TabBar.
		Width(a.width).
		Render(lipgloss.JoinHorizontal(lipgloss.Top, tabs...))
}

// renderFooter renders the application footer
func (a *App) renderFooter() string {
	var left, right string

	// Status message on the left
	if a.statusMsg != "" {
		if a.statusIsErr {
			left = a.styles.StatusError.Render(a.statusMsg)
		} else {
			left = a.styles.StatusSuccess.Render(a.statusMsg)
		}
	}

	// Help hint on the right
	help := []string{
		a.styles.FooterKey.Render("?") + a.styles.FooterValue.Render(" help"),
		a.styles.FooterKey.Render("tab") + a.styles.FooterValue.Render(" switch"),
		a.styles.FooterKey.Render("q") + a.styles.FooterValue.Render(" quit"),
	}
	right = lipgloss.JoinHorizontal(lipgloss.Top, help...)

	// Calculate spacing
	leftWidth := lipgloss.Width(left)
	rightWidth := lipgloss.Width(right)
	gap := a.width - leftWidth - rightWidth - 4
	if gap < 0 {
		gap = 0
	}

	content := left + lipgloss.NewStyle().Width(gap).Render("") + right

	return a.styles.Footer.
		Width(a.width).
		Render(content)
}
