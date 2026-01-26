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

// RelationshipTypesView displays and manages relationship types
type RelationshipTypesView struct {
	db     *database.DB
	user   *models.User
	styles styles.Styles
	width  int
	height int

	list  list.Model
	types []models.RelationshipType

	formMode    bool
	editingType *models.RelationshipType
	form        *RelTypeForm

	loaded bool
	err    error
}

// relTypeItem implements list.Item
type relTypeItem struct {
	relType models.RelationshipType
}

func (i relTypeItem) Title() string {
	return i.relType.Label
}

func (i relTypeItem) Description() string {
	desc := "Name: " + i.relType.Name
	if i.relType.Color != "" {
		desc += " | Color: " + i.relType.Color
	}
	return desc
}

func (i relTypeItem) FilterValue() string {
	return i.relType.Label
}

// NewRelationshipTypesView creates a new relationship types view
func NewRelationshipTypesView(db *database.DB, user *models.User, s styles.Styles) *RelationshipTypesView {
	delegate := list.NewDefaultDelegate()
	delegate.Styles.SelectedTitle = s.ListItemActive
	delegate.Styles.SelectedDesc = s.TextMuted
	delegate.Styles.NormalTitle = s.ListItem
	delegate.Styles.NormalDesc = s.TextMuted

	l := list.New([]list.Item{}, delegate, 0, 0)
	l.Title = "Relationship Types"
	l.SetShowStatusBar(true)
	l.SetFilteringEnabled(true)
	l.Styles.Title = s.Title

	return &RelationshipTypesView{
		db:     db,
		user:   user,
		styles: s,
		list:   l,
	}
}

// Init implements View
func (v *RelationshipTypesView) Init() tea.Cmd {
	return v.loadTypes
}

// Update implements tea.Model
func (v *RelationshipTypesView) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	var cmds []tea.Cmd

	// Handle form mode
	if v.formMode && v.form != nil {
		switch msg := msg.(type) {
		case tea.KeyMsg:
			if msg.String() == "esc" {
				v.formMode = false
				v.form = nil
				v.editingType = nil
				return v, nil
			}
		case relTypeFormSavedMsg:
			v.formMode = false
			v.form = nil
			v.editingType = nil
			return v, tea.Batch(v.loadTypes, SendStatus("Relationship type saved successfully", false))
		case relTypeFormCancelledMsg:
			v.formMode = false
			v.form = nil
			v.editingType = nil
			return v, nil
		}

		var cmd tea.Cmd
		v.form, cmd = v.form.Update(msg)
		return v, cmd
	}

	// Handle normal mode
	switch msg := msg.(type) {
	case relTypesDataMsg:
		v.types = msg.types
		v.loaded = true
		v.err = msg.err

		items := make([]list.Item, len(v.types))
		for i, t := range v.types {
			items[i] = relTypeItem{relType: t}
		}
		v.list.SetItems(items)
		return v, nil

	case tea.KeyMsg:
		switch msg.String() {
		case "n", "a":
			v.editingType = nil
			v.form = NewRelTypeForm(v.db, v.user, v.styles, nil)
			v.formMode = true
			return v, v.form.Init()
		case "e":
			if item, ok := v.list.SelectedItem().(relTypeItem); ok {
				rt, err := v.db.GetRelationshipType(item.relType.ID)
				if err != nil {
					return v, SendStatus("Failed to load relationship type: "+err.Error(), true)
				}
				v.editingType = rt
				v.form = NewRelTypeForm(v.db, v.user, v.styles, rt)
				v.formMode = true
				return v, v.form.Init()
			}
		case "d":
			if item, ok := v.list.SelectedItem().(relTypeItem); ok {
				if err := v.db.DeleteRelationshipType(item.relType.ID); err != nil {
					return v, SendStatus("Failed to delete relationship type: "+err.Error(), true)
				}
				return v, tea.Batch(v.loadTypes, SendStatus("Relationship type deleted", false))
			}
		case "r":
			return v, v.loadTypes
		case "i":
			// Initialize default types
			if err := v.db.CreateDefaultRelationshipTypes(v.user.ID); err != nil {
				return v, SendStatus("Failed to create default types: "+err.Error(), true)
			}
			return v, tea.Batch(v.loadTypes, SendStatus("Default relationship types created", false))
		}
	}

	// Update list
	var cmd tea.Cmd
	v.list, cmd = v.list.Update(msg)
	cmds = append(cmds, cmd)

	return v, tea.Batch(cmds...)
}

// View implements View
func (v *RelationshipTypesView) View() string {
	if v.formMode && v.form != nil {
		return v.form.View()
	}

	if !v.loaded {
		return v.styles.Content.Render("Loading relationship types...")
	}

	if v.err != nil {
		return v.styles.StatusError.Render(fmt.Sprintf("Error: %v", v.err))
	}

	var content strings.Builder
	content.WriteString(v.list.View())
	content.WriteString("\n\n")

	help := v.styles.Help.Render("n: new | e: edit | d: delete | i: init defaults | r: refresh")
	content.WriteString(help)

	return v.styles.Content.Render(content.String())
}

// SetSize implements View
func (v *RelationshipTypesView) SetSize(width, height int) {
	v.width = width
	v.height = height
	v.list.SetSize(width-4, height-8)
	if v.form != nil {
		v.form.SetSize(width, height)
	}
}

// IsEditing implements View
func (v *RelationshipTypesView) IsEditing() bool {
	return v.formMode
}

// relTypesDataMsg contains relationship types data
type relTypesDataMsg struct {
	types []models.RelationshipType
	err   error
}

// loadTypes loads relationship types from the database
func (v *RelationshipTypesView) loadTypes() tea.Msg {
	types, err := v.db.ListRelationshipTypes(v.user.ID, false)
	return relTypesDataMsg{types: types, err: err}
}

// RelTypeForm is a form for creating/editing a relationship type
type RelTypeForm struct {
	db     *database.DB
	user   *models.User
	styles styles.Styles
	width  int
	height int

	relType *models.RelationshipType
	isEdit  bool

	nameInput  textinput.Model
	labelInput textinput.Model
	colorInput textinput.Model

	focusedField int
	fieldCount   int
}

// Messages
type relTypeFormSavedMsg struct{}
type relTypeFormCancelledMsg struct{}

// NewRelTypeForm creates a new relationship type form
func NewRelTypeForm(db *database.DB, user *models.User, s styles.Styles, relType *models.RelationshipType) *RelTypeForm {
	f := &RelTypeForm{
		db:         db,
		user:       user,
		styles:     s,
		relType:    relType,
		isEdit:     relType != nil,
		fieldCount: 3,
	}

	f.nameInput = textinput.New()
	f.nameInput.Placeholder = "PARENT, FRIEND, etc. (required)"
	f.nameInput.CharLimit = 50
	f.nameInput.Width = 40

	f.labelInput = textinput.New()
	f.labelInput.Placeholder = "Display name (required)"
	f.labelInput.CharLimit = 100
	f.labelInput.Width = 40

	f.colorInput = textinput.New()
	f.colorInput.Placeholder = "#4CAF50 (hex color)"
	f.colorInput.CharLimit = 7
	f.colorInput.Width = 20

	if relType != nil {
		f.nameInput.SetValue(relType.Name)
		f.labelInput.SetValue(relType.Label)
		f.colorInput.SetValue(relType.Color)
	}

	return f
}

// Init initializes the form
func (f *RelTypeForm) Init() tea.Cmd {
	f.focusedField = 0
	f.nameInput.Focus()
	return textinput.Blink
}

// Update handles updates
func (f *RelTypeForm) Update(msg tea.Msg) (*RelTypeForm, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "esc":
			return f, func() tea.Msg { return relTypeFormCancelledMsg{} }
		case "tab", "down":
			f.nextField()
			return f, nil
		case "shift+tab", "up":
			f.prevField()
			return f, nil
		case "enter":
			if f.focusedField == f.fieldCount-1 {
				return f, f.save()
			}
			f.nextField()
			return f, nil
		case "ctrl+s":
			return f, f.save()
		}
	}

	var cmd tea.Cmd
	switch f.focusedField {
	case 0:
		f.nameInput, cmd = f.nameInput.Update(msg)
	case 1:
		f.labelInput, cmd = f.labelInput.Update(msg)
	case 2:
		f.colorInput, cmd = f.colorInput.Update(msg)
	}

	return f, cmd
}

// View renders the form
func (f *RelTypeForm) View() string {
	var title string
	if f.isEdit {
		title = f.styles.Title.Render("Edit Relationship Type")
	} else {
		title = f.styles.Title.Render("New Relationship Type")
	}

	fields := []struct {
		label string
		input textinput.Model
	}{
		{"Name*", f.nameInput},
		{"Label*", f.labelInput},
		{"Color", f.colorInput},
	}

	var formFields []string
	for i, field := range fields {
		label := f.styles.FormLabel.Render(field.label + ":")
		var input string
		if i == f.focusedField {
			input = f.styles.FormInputFocus.Render(field.input.View())
		} else {
			input = f.styles.FormInput.Render(field.input.View())
		}
		formFields = append(formFields, label+"\n"+input)
	}

	form := lipgloss.JoinVertical(lipgloss.Left, formFields...)
	help := f.styles.Help.Render("tab/down: next | shift+tab/up: prev | ctrl+s: save | esc: cancel")

	return f.styles.Content.Render(
		lipgloss.JoinVertical(lipgloss.Left, title, "", form, "", help),
	)
}

// SetSize sets the form size
func (f *RelTypeForm) SetSize(width, height int) {
	f.width = width
	f.height = height
}

func (f *RelTypeForm) nextField() {
	f.blurAll()
	f.focusedField = (f.focusedField + 1) % f.fieldCount
	f.focusField(f.focusedField)
}

func (f *RelTypeForm) prevField() {
	f.blurAll()
	f.focusedField = (f.focusedField - 1 + f.fieldCount) % f.fieldCount
	f.focusField(f.focusedField)
}

func (f *RelTypeForm) blurAll() {
	f.nameInput.Blur()
	f.labelInput.Blur()
	f.colorInput.Blur()
}

func (f *RelTypeForm) focusField(field int) {
	switch field {
	case 0:
		f.nameInput.Focus()
	case 1:
		f.labelInput.Focus()
	case 2:
		f.colorInput.Focus()
	}
}

func (f *RelTypeForm) save() tea.Cmd {
	return func() tea.Msg {
		name := strings.TrimSpace(f.nameInput.Value())
		label := strings.TrimSpace(f.labelInput.Value())

		if name == "" || label == "" {
			return StatusMsg{Message: "Name and Label are required", IsError: true}
		}

		// Convert name to uppercase
		name = strings.ToUpper(name)

		if f.isEdit && f.relType != nil {
			f.relType.Name = name
			f.relType.Label = label
			f.relType.Color = strings.TrimSpace(f.colorInput.Value())

			if err := f.db.UpdateRelationshipType(f.relType); err != nil {
				return StatusMsg{Message: "Failed to update relationship type: " + err.Error(), IsError: true}
			}
		} else {
			rt := &models.RelationshipType{
				UserID: f.user.ID,
				Name:   name,
				Label:  label,
				Color:  strings.TrimSpace(f.colorInput.Value()),
			}

			if err := f.db.CreateRelationshipType(rt); err != nil {
				return StatusMsg{Message: "Failed to create relationship type: " + err.Error(), IsError: true}
			}
		}

		return relTypeFormSavedMsg{}
	}
}
