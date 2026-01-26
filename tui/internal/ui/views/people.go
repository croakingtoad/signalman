package views

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/bubbles/list"
	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"github.com/mattogodoy/nametag-tui/internal/database"
	"github.com/mattogodoy/nametag-tui/internal/models"
	"github.com/mattogodoy/nametag-tui/internal/ui/styles"
)

// PeopleView displays and manages the list of people
type PeopleView struct {
	db     *database.DB
	user   *models.User
	styles styles.Styles
	width  int
	height int

	// List
	list   list.Model
	people []models.Person

	// Search
	searchInput textinput.Model
	searching   bool

	// Form mode
	formMode      bool
	editingPerson *models.Person
	form          *PersonForm

	// Detail view
	detailMode     bool
	selectedPerson *models.Person

	loaded bool
	err    error
}

// personItem implements list.Item
type personItem struct {
	person models.Person
}

func (i personItem) Title() string {
	return i.person.DisplayName()
}

func (i personItem) Description() string {
	var parts []string
	if i.person.RelationshipToUser != nil {
		parts = append(parts, i.person.RelationshipToUser.Label)
	}
	if len(i.person.Groups) > 0 {
		groupNames := make([]string, 0, len(i.person.Groups))
		for _, g := range i.person.Groups {
			groupNames = append(groupNames, g.Name)
		}
		if len(groupNames) > 2 {
			parts = append(parts, strings.Join(groupNames[:2], ", ")+"...")
		} else {
			parts = append(parts, strings.Join(groupNames, ", "))
		}
	}
	if len(parts) == 0 {
		return "No relationship set"
	}
	return strings.Join(parts, " | ")
}

func (i personItem) FilterValue() string {
	return i.person.FullName()
}

// NewPeopleView creates a new people view
func NewPeopleView(db *database.DB, user *models.User, s styles.Styles) *PeopleView {
	// Setup list
	delegate := list.NewDefaultDelegate()
	delegate.Styles.SelectedTitle = s.ListItemActive
	delegate.Styles.SelectedDesc = s.TextMuted
	delegate.Styles.NormalTitle = s.ListItem
	delegate.Styles.NormalDesc = s.TextMuted

	l := list.New([]list.Item{}, delegate, 0, 0)
	l.Title = "People"
	l.SetShowStatusBar(true)
	l.SetFilteringEnabled(true)
	l.Styles.Title = s.Title

	// Setup search input
	search := textinput.New()
	search.Placeholder = "Search people..."
	search.CharLimit = 50

	return &PeopleView{
		db:          db,
		user:        user,
		styles:      s,
		list:        l,
		searchInput: search,
	}
}

// Init implements View
func (v *PeopleView) Init() tea.Cmd {
	return v.loadPeople
}

// Update implements tea.Model
func (v *PeopleView) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	var cmds []tea.Cmd

	// Handle form mode
	if v.formMode && v.form != nil {
		switch msg := msg.(type) {
		case tea.KeyMsg:
			if msg.String() == "esc" {
				v.formMode = false
				v.form = nil
				v.editingPerson = nil
				return v, nil
			}
		case personFormSavedMsg:
			v.formMode = false
			v.form = nil
			v.editingPerson = nil
			return v, tea.Batch(v.loadPeople, SendStatus("Person saved successfully", false))
		case personFormCancelledMsg:
			v.formMode = false
			v.form = nil
			v.editingPerson = nil
			return v, nil
		}

		var cmd tea.Cmd
		v.form, cmd = v.form.Update(msg)
		return v, cmd
	}

	// Handle detail mode
	if v.detailMode {
		switch msg := msg.(type) {
		case tea.KeyMsg:
			switch msg.String() {
			case "esc", "q":
				v.detailMode = false
				v.selectedPerson = nil
				return v, nil
			case "e":
				// Edit selected person
				if v.selectedPerson != nil {
					v.editingPerson = v.selectedPerson
					v.form = NewPersonForm(v.db, v.user, v.styles, v.editingPerson)
					v.formMode = true
					v.detailMode = false
					return v, v.form.Init()
				}
			case "d":
				// Delete selected person
				if v.selectedPerson != nil {
					if err := v.db.DeletePerson(v.selectedPerson.ID); err != nil {
						return v, SendStatus("Failed to delete person: "+err.Error(), true)
					}
					v.detailMode = false
					v.selectedPerson = nil
					return v, tea.Batch(v.loadPeople, SendStatus("Person deleted", false))
				}
			}
		}
		return v, nil
	}

	// Handle search mode
	if v.searching {
		switch msg := msg.(type) {
		case tea.KeyMsg:
			switch msg.String() {
			case "esc":
				v.searching = false
				v.searchInput.SetValue("")
				return v, v.loadPeople
			case "enter":
				v.searching = false
				return v, v.searchPeople(v.searchInput.Value())
			}
		}

		var cmd tea.Cmd
		v.searchInput, cmd = v.searchInput.Update(msg)
		return v, cmd
	}

	// Handle normal mode
	switch msg := msg.(type) {
	case peopleDataMsg:
		v.people = msg.people
		v.loaded = true
		v.err = msg.err

		// Update list items
		items := make([]list.Item, len(v.people))
		for i, p := range v.people {
			items[i] = personItem{person: p}
		}
		v.list.SetItems(items)
		return v, nil

	case tea.KeyMsg:
		switch msg.String() {
		case "n", "a":
			// New person
			v.editingPerson = nil
			v.form = NewPersonForm(v.db, v.user, v.styles, nil)
			v.formMode = true
			return v, v.form.Init()
		case "/":
			// Search
			v.searching = true
			v.searchInput.Focus()
			return v, textinput.Blink
		case "enter":
			// View details
			if item, ok := v.list.SelectedItem().(personItem); ok {
				person, err := v.db.GetPersonWithRelations(item.person.ID)
				if err != nil {
					return v, SendStatus("Failed to load person: "+err.Error(), true)
				}
				v.selectedPerson = person
				v.detailMode = true
			}
			return v, nil
		case "e":
			// Edit selected
			if item, ok := v.list.SelectedItem().(personItem); ok {
				person, err := v.db.GetPerson(item.person.ID)
				if err != nil {
					return v, SendStatus("Failed to load person: "+err.Error(), true)
				}
				v.editingPerson = person
				v.form = NewPersonForm(v.db, v.user, v.styles, person)
				v.formMode = true
				return v, v.form.Init()
			}
		case "d":
			// Delete selected
			if item, ok := v.list.SelectedItem().(personItem); ok {
				if err := v.db.DeletePerson(item.person.ID); err != nil {
					return v, SendStatus("Failed to delete person: "+err.Error(), true)
				}
				return v, tea.Batch(v.loadPeople, SendStatus("Person deleted", false))
			}
		case "r":
			return v, v.loadPeople
		}
	}

	// Update list
	var cmd tea.Cmd
	v.list, cmd = v.list.Update(msg)
	cmds = append(cmds, cmd)

	return v, tea.Batch(cmds...)
}

// View implements View
func (v *PeopleView) View() string {
	if v.formMode && v.form != nil {
		return v.form.View()
	}

	if v.detailMode && v.selectedPerson != nil {
		return v.renderPersonDetail()
	}

	if !v.loaded {
		return v.styles.Content.Render("Loading people...")
	}

	if v.err != nil {
		return v.styles.StatusError.Render(fmt.Sprintf("Error: %v", v.err))
	}

	var content strings.Builder

	if v.searching {
		content.WriteString(v.styles.FormLabel.Render("Search: "))
		content.WriteString(v.searchInput.View())
		content.WriteString("\n\n")
	}

	content.WriteString(v.list.View())
	content.WriteString("\n\n")

	// Help
	help := v.styles.Help.Render("n: new | e: edit | d: delete | /: search | enter: details | r: refresh")
	content.WriteString(help)

	return v.styles.Content.Render(content.String())
}

// renderPersonDetail renders the person detail view
func (v *PeopleView) renderPersonDetail() string {
	p := v.selectedPerson

	var sections []string

	// Header
	title := v.styles.Title.Render(p.FullName())
	if p.Nickname != "" {
		title += v.styles.TextMuted.Render(fmt.Sprintf(" (%s)", p.Nickname))
	}
	sections = append(sections, title)

	// Relationship to user
	if p.RelationshipToUser != nil {
		rel := v.styles.BadgePrimary.Render(p.RelationshipToUser.Label)
		sections = append(sections, "Your "+rel)
	}

	// Notes
	if p.Notes != "" {
		notesTitle := v.styles.Subtitle.Render("Notes")
		notes := v.styles.Text.Render(p.Notes)
		sections = append(sections, notesTitle+"\n"+notes)
	}

	// Groups
	if len(p.Groups) > 0 {
		groupsTitle := v.styles.Subtitle.Render("Groups")
		var groups []string
		for _, g := range p.Groups {
			groups = append(groups, v.styles.Badge.Render(g.Name))
		}
		sections = append(sections, groupsTitle+"\n"+strings.Join(groups, " "))
	}

	// Important dates
	if len(p.ImportantDates) > 0 {
		datesTitle := v.styles.Subtitle.Render("Important Dates")
		var dates []string
		for _, d := range p.ImportantDates {
			dateStr := d.Date.Format("Jan 2, 2006")
			dates = append(dates, fmt.Sprintf("• %s: %s", d.Title, dateStr))
		}
		sections = append(sections, datesTitle+"\n"+strings.Join(dates, "\n"))
	}

	// Relationships
	if len(p.RelationshipsFrom) > 0 {
		relsTitle := v.styles.Subtitle.Render("Relationships")
		var rels []string
		for _, r := range p.RelationshipsFrom {
			if r.RelatedPerson != nil {
				relType := "connected to"
				if r.RelationshipType != nil {
					relType = r.RelationshipType.Label + " of"
				}
				rels = append(rels, fmt.Sprintf("• %s %s", relType, r.RelatedPerson.DisplayName()))
			}
		}
		sections = append(sections, relsTitle+"\n"+strings.Join(rels, "\n"))
	}

	// Help
	help := v.styles.Help.Render("e: edit | d: delete | esc: back")
	sections = append(sections, "\n"+help)

	return v.styles.Content.Render(
		lipgloss.JoinVertical(lipgloss.Left, sections...),
	)
}

// SetSize implements View
func (v *PeopleView) SetSize(width, height int) {
	v.width = width
	v.height = height
	v.list.SetSize(width-4, height-8)
	v.searchInput.Width = width - 20
	if v.form != nil {
		v.form.SetSize(width, height)
	}
}

// IsEditing implements View
func (v *PeopleView) IsEditing() bool {
	return v.formMode || v.searching
}

// peopleDataMsg contains people data
type peopleDataMsg struct {
	people []models.Person
	err    error
}

// loadPeople loads people from the database
func (v *PeopleView) loadPeople() tea.Msg {
	people, err := v.db.ListPeople(v.user.ID, false)
	return peopleDataMsg{people: people, err: err}
}

// searchPeople searches for people
func (v *PeopleView) searchPeople(query string) tea.Cmd {
	return func() tea.Msg {
		people, err := v.db.SearchPeople(v.user.ID, query)
		return peopleDataMsg{people: people, err: err}
	}
}
