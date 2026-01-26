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

// GroupsView displays and manages groups
type GroupsView struct {
	db     *database.DB
	user   *models.User
	styles styles.Styles
	width  int
	height int

	// List
	list   list.Model
	groups []models.Group

	// Form mode
	formMode     bool
	editingGroup *models.Group
	form         *GroupForm

	// Detail view
	detailMode    bool
	selectedGroup *models.Group
	members       []models.Person

	loaded bool
	err    error
}

// groupItem implements list.Item
type groupItem struct {
	group models.Group
}

func (i groupItem) Title() string {
	return i.group.Name
}

func (i groupItem) Description() string {
	if i.group.Description != "" {
		if len(i.group.Description) > 50 {
			return i.group.Description[:47] + "..."
		}
		return i.group.Description
	}
	return "No description"
}

func (i groupItem) FilterValue() string {
	return i.group.Name
}

// NewGroupsView creates a new groups view
func NewGroupsView(db *database.DB, user *models.User, s styles.Styles) *GroupsView {
	// Setup list
	delegate := list.NewDefaultDelegate()
	delegate.Styles.SelectedTitle = s.ListItemActive
	delegate.Styles.SelectedDesc = s.TextMuted
	delegate.Styles.NormalTitle = s.ListItem
	delegate.Styles.NormalDesc = s.TextMuted

	l := list.New([]list.Item{}, delegate, 0, 0)
	l.Title = "Groups"
	l.SetShowStatusBar(true)
	l.SetFilteringEnabled(true)
	l.Styles.Title = s.Title

	return &GroupsView{
		db:     db,
		user:   user,
		styles: s,
		list:   l,
	}
}

// Init implements View
func (v *GroupsView) Init() tea.Cmd {
	return v.loadGroups
}

// Update implements tea.Model
func (v *GroupsView) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	var cmds []tea.Cmd

	// Handle form mode
	if v.formMode && v.form != nil {
		switch msg := msg.(type) {
		case tea.KeyMsg:
			if msg.String() == "esc" {
				v.formMode = false
				v.form = nil
				v.editingGroup = nil
				return v, nil
			}
		case groupFormSavedMsg:
			v.formMode = false
			v.form = nil
			v.editingGroup = nil
			return v, tea.Batch(v.loadGroups, SendStatus("Group saved successfully", false))
		case groupFormCancelledMsg:
			v.formMode = false
			v.form = nil
			v.editingGroup = nil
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
				v.selectedGroup = nil
				v.members = nil
				return v, nil
			case "e":
				if v.selectedGroup != nil {
					v.editingGroup = v.selectedGroup
					v.form = NewGroupForm(v.db, v.user, v.styles, v.editingGroup)
					v.formMode = true
					v.detailMode = false
					return v, v.form.Init()
				}
			case "d":
				if v.selectedGroup != nil {
					if err := v.db.DeleteGroup(v.selectedGroup.ID); err != nil {
						return v, SendStatus("Failed to delete group: "+err.Error(), true)
					}
					v.detailMode = false
					v.selectedGroup = nil
					return v, tea.Batch(v.loadGroups, SendStatus("Group deleted", false))
				}
			}
		}
		return v, nil
	}

	// Handle normal mode
	switch msg := msg.(type) {
	case groupsDataMsg:
		v.groups = msg.groups
		v.loaded = true
		v.err = msg.err

		items := make([]list.Item, len(v.groups))
		for i, g := range v.groups {
			items[i] = groupItem{group: g}
		}
		v.list.SetItems(items)
		return v, nil

	case groupMembersMsg:
		v.members = msg.members
		return v, nil

	case tea.KeyMsg:
		switch msg.String() {
		case "n", "a":
			v.editingGroup = nil
			v.form = NewGroupForm(v.db, v.user, v.styles, nil)
			v.formMode = true
			return v, v.form.Init()
		case "enter":
			if item, ok := v.list.SelectedItem().(groupItem); ok {
				group, err := v.db.GetGroup(item.group.ID)
				if err != nil {
					return v, SendStatus("Failed to load group: "+err.Error(), true)
				}
				v.selectedGroup = group
				v.detailMode = true
				return v, v.loadMembers(group.ID)
			}
			return v, nil
		case "e":
			if item, ok := v.list.SelectedItem().(groupItem); ok {
				group, err := v.db.GetGroup(item.group.ID)
				if err != nil {
					return v, SendStatus("Failed to load group: "+err.Error(), true)
				}
				v.editingGroup = group
				v.form = NewGroupForm(v.db, v.user, v.styles, group)
				v.formMode = true
				return v, v.form.Init()
			}
		case "d":
			if item, ok := v.list.SelectedItem().(groupItem); ok {
				if err := v.db.DeleteGroup(item.group.ID); err != nil {
					return v, SendStatus("Failed to delete group: "+err.Error(), true)
				}
				return v, tea.Batch(v.loadGroups, SendStatus("Group deleted", false))
			}
		case "r":
			return v, v.loadGroups
		}
	}

	// Update list
	var cmd tea.Cmd
	v.list, cmd = v.list.Update(msg)
	cmds = append(cmds, cmd)

	return v, tea.Batch(cmds...)
}

// View implements View
func (v *GroupsView) View() string {
	if v.formMode && v.form != nil {
		return v.form.View()
	}

	if v.detailMode && v.selectedGroup != nil {
		return v.renderGroupDetail()
	}

	if !v.loaded {
		return v.styles.Content.Render("Loading groups...")
	}

	if v.err != nil {
		return v.styles.StatusError.Render(fmt.Sprintf("Error: %v", v.err))
	}

	var content strings.Builder
	content.WriteString(v.list.View())
	content.WriteString("\n\n")

	help := v.styles.Help.Render("n: new | e: edit | d: delete | enter: details | r: refresh")
	content.WriteString(help)

	return v.styles.Content.Render(content.String())
}

// renderGroupDetail renders the group detail view
func (v *GroupsView) renderGroupDetail() string {
	g := v.selectedGroup

	var sections []string

	// Header
	title := v.styles.Title.Render(g.Name)
	sections = append(sections, title)

	// Description
	if g.Description != "" {
		desc := v.styles.Text.Render(g.Description)
		sections = append(sections, desc)
	}

	// Color
	if g.Color != "" {
		color := v.styles.TextMuted.Render("Color: " + g.Color)
		sections = append(sections, color)
	}

	// Members
	membersTitle := v.styles.Subtitle.Render("Members")
	if len(v.members) == 0 {
		sections = append(sections, membersTitle+"\n"+v.styles.Empty.Render("No members in this group"))
	} else {
		var memberList []string
		for _, m := range v.members {
			memberList = append(memberList, "• "+m.DisplayName())
		}
		sections = append(sections, membersTitle+"\n"+strings.Join(memberList, "\n"))
	}

	// Help
	help := v.styles.Help.Render("e: edit | d: delete | esc: back")
	sections = append(sections, "\n"+help)

	return v.styles.Content.Render(
		lipgloss.JoinVertical(lipgloss.Left, sections...),
	)
}

// SetSize implements View
func (v *GroupsView) SetSize(width, height int) {
	v.width = width
	v.height = height
	v.list.SetSize(width-4, height-8)
	if v.form != nil {
		v.form.SetSize(width, height)
	}
}

// IsEditing implements View
func (v *GroupsView) IsEditing() bool {
	return v.formMode
}

// groupsDataMsg contains groups data
type groupsDataMsg struct {
	groups []models.Group
	err    error
}

// groupMembersMsg contains group members
type groupMembersMsg struct {
	members []models.Person
}

// loadGroups loads groups from the database
func (v *GroupsView) loadGroups() tea.Msg {
	groups, err := v.db.ListGroups(v.user.ID, false)
	return groupsDataMsg{groups: groups, err: err}
}

// loadMembers loads group members
func (v *GroupsView) loadMembers(groupID string) tea.Cmd {
	return func() tea.Msg {
		members, _ := v.db.GetGroupMembers(groupID)
		return groupMembersMsg{members: members}
	}
}

// GroupForm is a form for creating/editing a group
type GroupForm struct {
	db     *database.DB
	user   *models.User
	styles styles.Styles
	width  int
	height int

	group  *models.Group
	isEdit bool

	nameInput        textinput.Model
	descriptionInput textinput.Model
	colorInput       textinput.Model

	focusedField int
	fieldCount   int
}

// Messages
type groupFormSavedMsg struct{}
type groupFormCancelledMsg struct{}

// NewGroupForm creates a new group form
func NewGroupForm(db *database.DB, user *models.User, s styles.Styles, group *models.Group) *GroupForm {
	f := &GroupForm{
		db:         db,
		user:       user,
		styles:     s,
		group:      group,
		isEdit:     group != nil,
		fieldCount: 3,
	}

	f.nameInput = textinput.New()
	f.nameInput.Placeholder = "Group name (required)"
	f.nameInput.CharLimit = 100
	f.nameInput.Width = 40

	f.descriptionInput = textinput.New()
	f.descriptionInput.Placeholder = "Description"
	f.descriptionInput.CharLimit = 500
	f.descriptionInput.Width = 60

	f.colorInput = textinput.New()
	f.colorInput.Placeholder = "#4CAF50 (hex color)"
	f.colorInput.CharLimit = 7
	f.colorInput.Width = 20

	if group != nil {
		f.nameInput.SetValue(group.Name)
		f.descriptionInput.SetValue(group.Description)
		f.colorInput.SetValue(group.Color)
	}

	return f
}

// Init initializes the form
func (f *GroupForm) Init() tea.Cmd {
	f.focusedField = 0
	f.nameInput.Focus()
	return textinput.Blink
}

// Update handles updates
func (f *GroupForm) Update(msg tea.Msg) (*GroupForm, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "esc":
			return f, func() tea.Msg { return groupFormCancelledMsg{} }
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
		f.descriptionInput, cmd = f.descriptionInput.Update(msg)
	case 2:
		f.colorInput, cmd = f.colorInput.Update(msg)
	}

	return f, cmd
}

// View renders the form
func (f *GroupForm) View() string {
	var title string
	if f.isEdit {
		title = f.styles.Title.Render("Edit Group")
	} else {
		title = f.styles.Title.Render("New Group")
	}

	fields := []struct {
		label string
		input textinput.Model
	}{
		{"Name*", f.nameInput},
		{"Description", f.descriptionInput},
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
func (f *GroupForm) SetSize(width, height int) {
	f.width = width
	f.height = height
}

func (f *GroupForm) nextField() {
	f.blurAll()
	f.focusedField = (f.focusedField + 1) % f.fieldCount
	f.focusField(f.focusedField)
}

func (f *GroupForm) prevField() {
	f.blurAll()
	f.focusedField = (f.focusedField - 1 + f.fieldCount) % f.fieldCount
	f.focusField(f.focusedField)
}

func (f *GroupForm) blurAll() {
	f.nameInput.Blur()
	f.descriptionInput.Blur()
	f.colorInput.Blur()
}

func (f *GroupForm) focusField(field int) {
	switch field {
	case 0:
		f.nameInput.Focus()
	case 1:
		f.descriptionInput.Focus()
	case 2:
		f.colorInput.Focus()
	}
}

func (f *GroupForm) save() tea.Cmd {
	return func() tea.Msg {
		name := strings.TrimSpace(f.nameInput.Value())
		if name == "" {
			return StatusMsg{Message: "Name is required", IsError: true}
		}

		if f.isEdit && f.group != nil {
			f.group.Name = name
			f.group.Description = strings.TrimSpace(f.descriptionInput.Value())
			f.group.Color = strings.TrimSpace(f.colorInput.Value())

			if err := f.db.UpdateGroup(f.group); err != nil {
				return StatusMsg{Message: "Failed to update group: " + err.Error(), IsError: true}
			}
		} else {
			group := &models.Group{
				UserID:      f.user.ID,
				Name:        name,
				Description: strings.TrimSpace(f.descriptionInput.Value()),
				Color:       strings.TrimSpace(f.colorInput.Value()),
			}

			if err := f.db.CreateGroup(group); err != nil {
				return StatusMsg{Message: "Failed to create group: " + err.Error(), IsError: true}
			}
		}

		return groupFormSavedMsg{}
	}
}
