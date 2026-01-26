// Package models defines the core data structures for Nametag TUI
package models

import (
	"time"
)

// Theme represents the UI theme preference
type Theme string

const (
	ThemeLight Theme = "LIGHT"
	ThemeDark  Theme = "DARK"
)

// DateFormat represents the date display format preference
type DateFormat string

const (
	DateFormatMDY DateFormat = "MDY" // MM/DD/YYYY
	DateFormatDMY DateFormat = "DMY" // DD/MM/YYYY
	DateFormatYMD DateFormat = "YMD" // YYYY-MM-DD
)

// ReminderType represents the type of reminder
type ReminderType string

const (
	ReminderOnce      ReminderType = "ONCE"
	ReminderRecurring ReminderType = "RECURRING"
)

// ReminderIntervalUnit represents the unit for reminder intervals
type ReminderIntervalUnit string

const (
	IntervalDays   ReminderIntervalUnit = "DAYS"
	IntervalWeeks  ReminderIntervalUnit = "WEEKS"
	IntervalMonths ReminderIntervalUnit = "MONTHS"
	IntervalYears  ReminderIntervalUnit = "YEARS"
)

// User represents a user of the application
type User struct {
	ID         string     `json:"id"`
	Email      string     `json:"email"`
	Name       string     `json:"name"`
	Surname    string     `json:"surname,omitempty"`
	Nickname   string     `json:"nickname,omitempty"`
	Theme      Theme      `json:"theme"`
	DateFormat DateFormat `json:"dateFormat"`
	Language   string     `json:"language"`
	CreatedAt  time.Time  `json:"createdAt"`
	UpdatedAt  time.Time  `json:"updatedAt"`
}

// Person represents a person in the user's network
type Person struct {
	ID                          string                `json:"id"`
	UserID                      string                `json:"userId"`
	Name                        string                `json:"name"`
	Surname                     string                `json:"surname,omitempty"`
	MiddleName                  string                `json:"middleName,omitempty"`
	SecondLastName              string                `json:"secondLastName,omitempty"`
	Nickname                    string                `json:"nickname,omitempty"`
	LastContact                 *time.Time            `json:"lastContact,omitempty"`
	Notes                       string                `json:"notes,omitempty"`
	RelationshipToUserID        string                `json:"relationshipToUserId,omitempty"`
	ContactReminderEnabled      bool                  `json:"contactReminderEnabled"`
	ContactReminderInterval     *int                  `json:"contactReminderInterval,omitempty"`
	ContactReminderIntervalUnit *ReminderIntervalUnit `json:"contactReminderIntervalUnit,omitempty"`
	LastContactReminderSent     *time.Time            `json:"lastContactReminderSent,omitempty"`
	CreatedAt                   time.Time             `json:"createdAt"`
	UpdatedAt                   time.Time             `json:"updatedAt"`
	DeletedAt                   *time.Time            `json:"deletedAt,omitempty"`

	// Loaded relations
	RelationshipToUser *RelationshipType `json:"relationshipToUser,omitempty"`
	Groups             []Group           `json:"groups,omitempty"`
	ImportantDates     []ImportantDate   `json:"importantDates,omitempty"`
	RelationshipsFrom  []Relationship    `json:"relationshipsFrom,omitempty"`
	RelationshipsTo    []Relationship    `json:"relationshipsTo,omitempty"`
}

// FullName returns the full name of the person
func (p *Person) FullName() string {
	name := p.Name
	if p.MiddleName != "" {
		name += " " + p.MiddleName
	}
	if p.Surname != "" {
		name += " " + p.Surname
	}
	if p.SecondLastName != "" {
		name += " " + p.SecondLastName
	}
	return name
}

// DisplayName returns a display-friendly name
func (p *Person) DisplayName() string {
	if p.Nickname != "" {
		return p.Nickname
	}
	if p.Surname != "" {
		return p.Name + " " + p.Surname
	}
	return p.Name
}

// Group represents a user-defined category for organizing people
type Group struct {
	ID          string     `json:"id"`
	UserID      string     `json:"userId"`
	Name        string     `json:"name"`
	Description string     `json:"description,omitempty"`
	Color       string     `json:"color,omitempty"`
	CreatedAt   time.Time  `json:"createdAt"`
	UpdatedAt   time.Time  `json:"updatedAt"`
	DeletedAt   *time.Time `json:"deletedAt,omitempty"`

	// Loaded relations
	People []Person `json:"people,omitempty"`
}

// Relationship represents a connection between two people
type Relationship struct {
	ID                 string     `json:"id"`
	PersonID           string     `json:"personId"`
	RelatedPersonID    string     `json:"relatedPersonId"`
	RelationshipTypeID string     `json:"relationshipTypeId,omitempty"`
	Notes              string     `json:"notes,omitempty"`
	CreatedAt          time.Time  `json:"createdAt"`
	UpdatedAt          time.Time  `json:"updatedAt"`
	DeletedAt          *time.Time `json:"deletedAt,omitempty"`

	// Loaded relations
	Person           *Person           `json:"person,omitempty"`
	RelatedPerson    *Person           `json:"relatedPerson,omitempty"`
	RelationshipType *RelationshipType `json:"relationshipType,omitempty"`
}

// RelationshipType represents a user-defined type of relationship
type RelationshipType struct {
	ID        string     `json:"id"`
	UserID    string     `json:"userId"`
	Name      string     `json:"name"`
	Label     string     `json:"label"`
	Color     string     `json:"color,omitempty"`
	InverseID string     `json:"inverseId,omitempty"`
	CreatedAt time.Time  `json:"createdAt"`
	UpdatedAt time.Time  `json:"updatedAt"`
	DeletedAt *time.Time `json:"deletedAt,omitempty"`

	// Loaded relations
	Inverse *RelationshipType `json:"inverse,omitempty"`
}

// ImportantDate represents an important date for a person
type ImportantDate struct {
	ID                   string                `json:"id"`
	PersonID             string                `json:"personId"`
	Title                string                `json:"title"`
	Date                 time.Time             `json:"date"`
	ReminderEnabled      bool                  `json:"reminderEnabled"`
	ReminderType         *ReminderType         `json:"reminderType,omitempty"`
	ReminderInterval     *int                  `json:"reminderInterval,omitempty"`
	ReminderIntervalUnit *ReminderIntervalUnit `json:"reminderIntervalUnit,omitempty"`
	LastReminderSent     *time.Time            `json:"lastReminderSent,omitempty"`
	CreatedAt            time.Time             `json:"createdAt"`
	UpdatedAt            time.Time             `json:"updatedAt"`
	DeletedAt            *time.Time            `json:"deletedAt,omitempty"`

	// Loaded relations
	Person *Person `json:"person,omitempty"`
}

// PersonGroup represents a many-to-many relationship between Person and Group
type PersonGroup struct {
	PersonID string    `json:"personId"`
	GroupID  string    `json:"groupId"`
	AddedAt  time.Time `json:"addedAt"`
}

// Settings represents user settings stored locally
type Settings struct {
	Theme      Theme      `json:"theme"`
	DateFormat DateFormat `json:"dateFormat"`
	Language   string     `json:"language"`
}

// DefaultSettings returns the default settings
func DefaultSettings() Settings {
	return Settings{
		Theme:      ThemeDark,
		DateFormat: DateFormatMDY,
		Language:   "en",
	}
}
