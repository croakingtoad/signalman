package models

import (
	"testing"
)

func TestPerson_FullName(t *testing.T) {
	tests := []struct {
		name     string
		person   Person
		expected string
	}{
		{
			name:     "first name only",
			person:   Person{Name: "John"},
			expected: "John",
		},
		{
			name:     "first and last name",
			person:   Person{Name: "John", Surname: "Doe"},
			expected: "John Doe",
		},
		{
			name:     "full name with middle name",
			person:   Person{Name: "John", MiddleName: "William", Surname: "Doe"},
			expected: "John William Doe",
		},
		{
			name:     "full name with all parts",
			person:   Person{Name: "Maria", MiddleName: "Elena", Surname: "Garcia", SecondLastName: "Lopez"},
			expected: "Maria Elena Garcia Lopez",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := tt.person.FullName()
			if result != tt.expected {
				t.Errorf("FullName() = %q, want %q", result, tt.expected)
			}
		})
	}
}

func TestPerson_DisplayName(t *testing.T) {
	tests := []struct {
		name     string
		person   Person
		expected string
	}{
		{
			name:     "uses nickname if present",
			person:   Person{Name: "John", Surname: "Doe", Nickname: "Johnny"},
			expected: "Johnny",
		},
		{
			name:     "uses first and last name if no nickname",
			person:   Person{Name: "John", Surname: "Doe"},
			expected: "John Doe",
		},
		{
			name:     "uses first name only if no surname or nickname",
			person:   Person{Name: "John"},
			expected: "John",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := tt.person.DisplayName()
			if result != tt.expected {
				t.Errorf("DisplayName() = %q, want %q", result, tt.expected)
			}
		})
	}
}

func TestDefaultSettings(t *testing.T) {
	settings := DefaultSettings()

	if settings.Theme != ThemeDark {
		t.Errorf("DefaultSettings().Theme = %v, want %v", settings.Theme, ThemeDark)
	}

	if settings.DateFormat != DateFormatMDY {
		t.Errorf("DefaultSettings().DateFormat = %v, want %v", settings.DateFormat, DateFormatMDY)
	}

	if settings.Language != "en" {
		t.Errorf("DefaultSettings().Language = %q, want %q", settings.Language, "en")
	}
}

func TestThemeConstants(t *testing.T) {
	if ThemeLight != "LIGHT" {
		t.Errorf("ThemeLight = %q, want %q", ThemeLight, "LIGHT")
	}
	if ThemeDark != "DARK" {
		t.Errorf("ThemeDark = %q, want %q", ThemeDark, "DARK")
	}
}

func TestDateFormatConstants(t *testing.T) {
	if DateFormatMDY != "MDY" {
		t.Errorf("DateFormatMDY = %q, want %q", DateFormatMDY, "MDY")
	}
	if DateFormatDMY != "DMY" {
		t.Errorf("DateFormatDMY = %q, want %q", DateFormatDMY, "DMY")
	}
	if DateFormatYMD != "YMD" {
		t.Errorf("DateFormatYMD = %q, want %q", DateFormatYMD, "YMD")
	}
}

func TestReminderTypeConstants(t *testing.T) {
	if ReminderOnce != "ONCE" {
		t.Errorf("ReminderOnce = %q, want %q", ReminderOnce, "ONCE")
	}
	if ReminderRecurring != "RECURRING" {
		t.Errorf("ReminderRecurring = %q, want %q", ReminderRecurring, "RECURRING")
	}
}

func TestReminderIntervalUnitConstants(t *testing.T) {
	units := map[ReminderIntervalUnit]string{
		IntervalDays:   "DAYS",
		IntervalWeeks:  "WEEKS",
		IntervalMonths: "MONTHS",
		IntervalYears:  "YEARS",
	}

	for unit, expected := range units {
		if string(unit) != expected {
			t.Errorf("Interval unit %v = %q, want %q", unit, string(unit), expected)
		}
	}
}
