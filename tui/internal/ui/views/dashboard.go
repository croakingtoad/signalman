package views

import (
	"fmt"
	"strings"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"github.com/mattogodoy/nametag-tui/internal/database"
	"github.com/mattogodoy/nametag-tui/internal/models"
	"github.com/mattogodoy/nametag-tui/internal/ui/styles"
)

// DashboardView displays the main dashboard with statistics and recent activity
type DashboardView struct {
	db     *database.DB
	user   *models.User
	styles styles.Styles
	width  int
	height int

	// Statistics
	peopleCount        int
	groupsCount        int
	relationshipsCount int
	datesCount         int

	// Recent/upcoming
	recentPeople      []models.Person
	upcomingBirthdays []models.ImportantDate

	loaded bool
	err    error
}

// NewDashboardView creates a new dashboard view
func NewDashboardView(db *database.DB, user *models.User, s styles.Styles) *DashboardView {
	return &DashboardView{
		db:     db,
		user:   user,
		styles: s,
	}
}

// Init implements View
func (v *DashboardView) Init() tea.Cmd {
	return v.loadData
}

// Update implements tea.Model
func (v *DashboardView) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case dashboardDataMsg:
		v.peopleCount = msg.peopleCount
		v.groupsCount = msg.groupsCount
		v.relationshipsCount = msg.relationshipsCount
		v.datesCount = msg.datesCount
		v.recentPeople = msg.recentPeople
		v.upcomingBirthdays = msg.upcomingBirthdays
		v.loaded = true
		v.err = msg.err
		return v, nil

	case tea.KeyMsg:
		switch msg.String() {
		case "r":
			return v, v.loadData
		}
	}

	return v, nil
}

// View implements View
func (v *DashboardView) View() string {
	if !v.loaded {
		return v.styles.Content.Render("Loading dashboard...")
	}

	if v.err != nil {
		return v.styles.StatusError.Render(fmt.Sprintf("Error: %v", v.err))
	}

	// Build dashboard layout
	var sections []string

	// Welcome section
	welcome := v.styles.Title.Render(fmt.Sprintf("Welcome, %s!", v.user.Name))
	sections = append(sections, welcome)

	// Statistics cards
	statsRow := v.renderStats()
	sections = append(sections, statsRow)

	// Two-column layout for recent and upcoming
	leftCol := v.renderRecentPeople()
	rightCol := v.renderUpcomingBirthdays()

	columnsWidth := (v.width - 6) / 2
	leftStyle := lipgloss.NewStyle().Width(columnsWidth)
	rightStyle := lipgloss.NewStyle().Width(columnsWidth)

	columns := lipgloss.JoinHorizontal(
		lipgloss.Top,
		leftStyle.Render(leftCol),
		"  ",
		rightStyle.Render(rightCol),
	)
	sections = append(sections, columns)

	// Help
	help := v.styles.Help.Render("Press 'r' to refresh")
	sections = append(sections, help)

	return v.styles.Content.Render(
		lipgloss.JoinVertical(lipgloss.Left, sections...),
	)
}

// SetSize implements View
func (v *DashboardView) SetSize(width, height int) {
	v.width = width
	v.height = height
}

// IsEditing implements View
func (v *DashboardView) IsEditing() bool {
	return false
}

// renderStats renders the statistics cards
func (v *DashboardView) renderStats() string {
	cardWidth := (v.width - 20) / 4

	stats := []struct {
		label string
		value int
		color lipgloss.Color
	}{
		{"People", v.peopleCount, styles.CurrentTheme.Primary},
		{"Groups", v.groupsCount, styles.CurrentTheme.Secondary},
		{"Relationships", v.relationshipsCount, styles.CurrentTheme.Accent},
		{"Important Dates", v.datesCount, styles.CurrentTheme.Success},
	}

	var cards []string
	for _, stat := range stats {
		valueStyle := lipgloss.NewStyle().
			Bold(true).
			Foreground(stat.color).
			Align(lipgloss.Center)

		labelStyle := lipgloss.NewStyle().
			Foreground(styles.CurrentTheme.Muted).
			Align(lipgloss.Center)

		cardStyle := lipgloss.NewStyle().
			Width(cardWidth).
			BorderStyle(lipgloss.RoundedBorder()).
			BorderForeground(stat.color).
			Padding(1, 2).
			Align(lipgloss.Center)

		content := lipgloss.JoinVertical(
			lipgloss.Center,
			valueStyle.Render(fmt.Sprintf("%d", stat.value)),
			labelStyle.Render(stat.label),
		)

		cards = append(cards, cardStyle.Render(content))
	}

	return lipgloss.JoinHorizontal(lipgloss.Top, cards...)
}

// renderRecentPeople renders the recent people section
func (v *DashboardView) renderRecentPeople() string {
	title := v.styles.CardTitle.Render("Recent People")

	if len(v.recentPeople) == 0 {
		return v.styles.Card.Render(
			lipgloss.JoinVertical(lipgloss.Left,
				title,
				v.styles.Empty.Render("No people added yet"),
			),
		)
	}

	var items []string
	for _, p := range v.recentPeople {
		name := p.DisplayName()
		if len(name) > 25 {
			name = name[:22] + "..."
		}
		items = append(items, "• "+name)
	}

	return v.styles.Card.Render(
		lipgloss.JoinVertical(lipgloss.Left,
			title,
			strings.Join(items, "\n"),
		),
	)
}

// renderUpcomingBirthdays renders the upcoming birthdays section
func (v *DashboardView) renderUpcomingBirthdays() string {
	title := v.styles.CardTitle.Render("Upcoming Birthdays")

	if len(v.upcomingBirthdays) == 0 {
		return v.styles.Card.Render(
			lipgloss.JoinVertical(lipgloss.Left,
				title,
				v.styles.Empty.Render("No upcoming birthdays"),
			),
		)
	}

	now := time.Now()
	var items []string
	for _, d := range v.upcomingBirthdays {
		if d.Person == nil {
			continue
		}

		name := d.Person.DisplayName()
		if len(name) > 20 {
			name = name[:17] + "..."
		}

		// Calculate days until birthday
		thisYear := time.Date(now.Year(), d.Date.Month(), d.Date.Day(), 0, 0, 0, 0, time.Local)
		if thisYear.Before(now) {
			thisYear = thisYear.AddDate(1, 0, 0)
		}
		daysUntil := int(thisYear.Sub(now).Hours() / 24)

		var daysStr string
		if daysUntil == 0 {
			daysStr = v.styles.StatusSuccess.Render("TODAY!")
		} else if daysUntil == 1 {
			daysStr = v.styles.StatusWarning.Render("Tomorrow")
		} else {
			daysStr = v.styles.TextMuted.Render(fmt.Sprintf("in %d days", daysUntil))
		}

		items = append(items, fmt.Sprintf("• %s - %s", name, daysStr))
	}

	return v.styles.Card.Render(
		lipgloss.JoinVertical(lipgloss.Left,
			title,
			strings.Join(items, "\n"),
		),
	)
}

// dashboardDataMsg contains dashboard data
type dashboardDataMsg struct {
	peopleCount        int
	groupsCount        int
	relationshipsCount int
	datesCount         int
	recentPeople       []models.Person
	upcomingBirthdays  []models.ImportantDate
	err                error
}

// loadData loads dashboard data
func (v *DashboardView) loadData() tea.Msg {
	msg := dashboardDataMsg{}

	var err error
	msg.peopleCount, err = v.db.CountPeople(v.user.ID)
	if err != nil {
		msg.err = err
		return msg
	}

	msg.groupsCount, err = v.db.CountGroups(v.user.ID)
	if err != nil {
		msg.err = err
		return msg
	}

	msg.relationshipsCount, err = v.db.CountRelationships(v.user.ID)
	if err != nil {
		msg.err = err
		return msg
	}

	msg.datesCount, err = v.db.CountImportantDates(v.user.ID)
	if err != nil {
		msg.err = err
		return msg
	}

	// Get recent people (last 5 added)
	people, err := v.db.ListPeople(v.user.ID, false)
	if err != nil {
		msg.err = err
		return msg
	}
	if len(people) > 5 {
		msg.recentPeople = people[:5]
	} else {
		msg.recentPeople = people
	}

	// Get upcoming birthdays
	msg.upcomingBirthdays, err = v.db.GetUpcomingBirthdays(v.user.ID, 30)
	if err != nil {
		msg.err = err
		return msg
	}

	return msg
}
