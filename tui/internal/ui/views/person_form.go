package views

import (
	"strings"

	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"github.com/mattogodoy/nametag-tui/internal/database"
	"github.com/mattogodoy/nametag-tui/internal/models"
	"github.com/mattogodoy/nametag-tui/internal/ui/styles"
)

// PersonForm is a form for creating/editing a person
type PersonForm struct {
	db     *database.DB
	user   *models.User
	styles styles.Styles
	width  int
	height int

	person *models.Person
	isEdit bool

	// Form fields
	nameInput           textinput.Model
	surnameInput        textinput.Model
	middleNameInput     textinput.Model
	secondLastNameInput textinput.Model
	nicknameInput       textinput.Model
	notesInput          textinput.Model

	focusedField int
	fieldCount   int
}

// Messages
type personFormSavedMsg struct{}
type personFormCancelledMsg struct{}

// NewPersonForm creates a new person form
func NewPersonForm(db *database.DB, user *models.User, s styles.Styles, person *models.Person) *PersonForm {
	f := &PersonForm{
		db:         db,
		user:       user,
		styles:     s,
		person:     person,
		isEdit:     person != nil,
		fieldCount: 6,
	}

	// Initialize inputs
	f.nameInput = textinput.New()
	f.nameInput.Placeholder = "First name (required)"
	f.nameInput.CharLimit = 100
	f.nameInput.Width = 40

	f.surnameInput = textinput.New()
	f.surnameInput.Placeholder = "Surname"
	f.surnameInput.CharLimit = 100
	f.surnameInput.Width = 40

	f.middleNameInput = textinput.New()
	f.middleNameInput.Placeholder = "Middle name"
	f.middleNameInput.CharLimit = 100
	f.middleNameInput.Width = 40

	f.secondLastNameInput = textinput.New()
	f.secondLastNameInput.Placeholder = "Second last name"
	f.secondLastNameInput.CharLimit = 100
	f.secondLastNameInput.Width = 40

	f.nicknameInput = textinput.New()
	f.nicknameInput.Placeholder = "Nickname"
	f.nicknameInput.CharLimit = 50
	f.nicknameInput.Width = 40

	f.notesInput = textinput.New()
	f.notesInput.Placeholder = "Notes"
	f.notesInput.CharLimit = 1000
	f.notesInput.Width = 60

	// Populate if editing
	if person != nil {
		f.nameInput.SetValue(person.Name)
		f.surnameInput.SetValue(person.Surname)
		f.middleNameInput.SetValue(person.MiddleName)
		f.secondLastNameInput.SetValue(person.SecondLastName)
		f.nicknameInput.SetValue(person.Nickname)
		f.notesInput.SetValue(person.Notes)
	}

	return f
}

// Init initializes the form
func (f *PersonForm) Init() tea.Cmd {
	f.focusedField = 0
	f.nameInput.Focus()
	return textinput.Blink
}

// Update handles updates
func (f *PersonForm) Update(msg tea.Msg) (*PersonForm, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "esc":
			return f, func() tea.Msg { return personFormCancelledMsg{} }
		case "tab", "down":
			f.nextField()
			return f, nil
		case "shift+tab", "up":
			f.prevField()
			return f, nil
		case "enter":
			if f.focusedField == f.fieldCount-1 || msg.String() == "ctrl+s" {
				return f, f.save()
			}
			f.nextField()
			return f, nil
		case "ctrl+s":
			return f, f.save()
		}
	}

	// Update focused input
	var cmd tea.Cmd
	switch f.focusedField {
	case 0:
		f.nameInput, cmd = f.nameInput.Update(msg)
	case 1:
		f.surnameInput, cmd = f.surnameInput.Update(msg)
	case 2:
		f.middleNameInput, cmd = f.middleNameInput.Update(msg)
	case 3:
		f.secondLastNameInput, cmd = f.secondLastNameInput.Update(msg)
	case 4:
		f.nicknameInput, cmd = f.nicknameInput.Update(msg)
	case 5:
		f.notesInput, cmd = f.notesInput.Update(msg)
	}

	return f, cmd
}

// View renders the form
func (f *PersonForm) View() string {
	var title string
	if f.isEdit {
		title = f.styles.Title.Render("Edit Person")
	} else {
		title = f.styles.Title.Render("New Person")
	}

	fields := []struct {
		label string
		input textinput.Model
	}{
		{"First Name*", f.nameInput},
		{"Surname", f.surnameInput},
		{"Middle Name", f.middleNameInput},
		{"Second Last Name", f.secondLastNameInput},
		{"Nickname", f.nicknameInput},
		{"Notes", f.notesInput},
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
func (f *PersonForm) SetSize(width, height int) {
	f.width = width
	f.height = height
}

// nextField moves to the next field
func (f *PersonForm) nextField() {
	f.blurAll()
	f.focusedField = (f.focusedField + 1) % f.fieldCount
	f.focusField(f.focusedField)
}

// prevField moves to the previous field
func (f *PersonForm) prevField() {
	f.blurAll()
	f.focusedField = (f.focusedField - 1 + f.fieldCount) % f.fieldCount
	f.focusField(f.focusedField)
}

// blurAll blurs all inputs
func (f *PersonForm) blurAll() {
	f.nameInput.Blur()
	f.surnameInput.Blur()
	f.middleNameInput.Blur()
	f.secondLastNameInput.Blur()
	f.nicknameInput.Blur()
	f.notesInput.Blur()
}

// focusField focuses a specific field
func (f *PersonForm) focusField(field int) {
	switch field {
	case 0:
		f.nameInput.Focus()
	case 1:
		f.surnameInput.Focus()
	case 2:
		f.middleNameInput.Focus()
	case 3:
		f.secondLastNameInput.Focus()
	case 4:
		f.nicknameInput.Focus()
	case 5:
		f.notesInput.Focus()
	}
}

// save saves the person
func (f *PersonForm) save() tea.Cmd {
	return func() tea.Msg {
		name := strings.TrimSpace(f.nameInput.Value())
		if name == "" {
			return StatusMsg{Message: "Name is required", IsError: true}
		}

		if f.isEdit && f.person != nil {
			f.person.Name = name
			f.person.Surname = strings.TrimSpace(f.surnameInput.Value())
			f.person.MiddleName = strings.TrimSpace(f.middleNameInput.Value())
			f.person.SecondLastName = strings.TrimSpace(f.secondLastNameInput.Value())
			f.person.Nickname = strings.TrimSpace(f.nicknameInput.Value())
			f.person.Notes = strings.TrimSpace(f.notesInput.Value())

			if err := f.db.UpdatePerson(f.person); err != nil {
				return StatusMsg{Message: "Failed to update person: " + err.Error(), IsError: true}
			}
		} else {
			person := &models.Person{
				UserID:         f.user.ID,
				Name:           name,
				Surname:        strings.TrimSpace(f.surnameInput.Value()),
				MiddleName:     strings.TrimSpace(f.middleNameInput.Value()),
				SecondLastName: strings.TrimSpace(f.secondLastNameInput.Value()),
				Nickname:       strings.TrimSpace(f.nicknameInput.Value()),
				Notes:          strings.TrimSpace(f.notesInput.Value()),
			}

			if err := f.db.CreatePerson(person); err != nil {
				return StatusMsg{Message: "Failed to create person: " + err.Error(), IsError: true}
			}
		}

		return personFormSavedMsg{}
	}
}
