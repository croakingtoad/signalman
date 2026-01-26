package database

import (
	"database/sql"
	"time"

	"github.com/mattogodoy/nametag-tui/internal/models"
)

// CreateImportantDate creates a new important date
func (db *DB) CreateImportantDate(d *models.ImportantDate) error {
	d.ID = generateID()
	d.CreatedAt = time.Now()
	d.UpdatedAt = time.Now()

	var reminderType, reminderIntervalUnit interface{}
	var reminderInterval interface{}

	if d.ReminderType != nil {
		reminderType = string(*d.ReminderType)
	}
	if d.ReminderInterval != nil {
		reminderInterval = *d.ReminderInterval
	}
	if d.ReminderIntervalUnit != nil {
		reminderIntervalUnit = string(*d.ReminderIntervalUnit)
	}

	_, err := db.Exec(`
		INSERT INTO important_dates (id, person_id, title, date, reminder_enabled,
			reminder_type, reminder_interval, reminder_interval_unit, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		d.ID, d.PersonID, d.Title, d.Date, d.ReminderEnabled,
		reminderType, reminderInterval, reminderIntervalUnit, d.CreatedAt, d.UpdatedAt,
	)
	return err
}

// UpdateImportantDate updates an existing important date
func (db *DB) UpdateImportantDate(d *models.ImportantDate) error {
	d.UpdatedAt = time.Now()

	var reminderType, reminderIntervalUnit interface{}
	var reminderInterval interface{}

	if d.ReminderType != nil {
		reminderType = string(*d.ReminderType)
	}
	if d.ReminderInterval != nil {
		reminderInterval = *d.ReminderInterval
	}
	if d.ReminderIntervalUnit != nil {
		reminderIntervalUnit = string(*d.ReminderIntervalUnit)
	}

	_, err := db.Exec(`
		UPDATE important_dates SET title = ?, date = ?, reminder_enabled = ?,
			reminder_type = ?, reminder_interval = ?, reminder_interval_unit = ?, updated_at = ?
		WHERE id = ? AND deleted_at IS NULL`,
		d.Title, d.Date, d.ReminderEnabled,
		reminderType, reminderInterval, reminderIntervalUnit, d.UpdatedAt, d.ID,
	)
	return err
}

// DeleteImportantDate soft-deletes an important date
func (db *DB) DeleteImportantDate(id string) error {
	now := time.Now()
	_, err := db.Exec("UPDATE important_dates SET deleted_at = ? WHERE id = ?", now, id)
	return err
}

// RestoreImportantDate restores a soft-deleted important date
func (db *DB) RestoreImportantDate(id string) error {
	_, err := db.Exec("UPDATE important_dates SET deleted_at = NULL, updated_at = ? WHERE id = ?", time.Now(), id)
	return err
}

// GetImportantDate retrieves an important date by ID
func (db *DB) GetImportantDate(id string) (*models.ImportantDate, error) {
	var d models.ImportantDate
	var reminderType, reminderIntervalUnit sql.NullString
	var reminderInterval sql.NullInt64
	var lastReminderSent, deletedAt sql.NullTime

	err := db.QueryRow(`
		SELECT id, person_id, title, date, reminder_enabled,
			reminder_type, reminder_interval, reminder_interval_unit,
			last_reminder_sent, created_at, updated_at, deleted_at
		FROM important_dates WHERE id = ?`, id).Scan(
		&d.ID, &d.PersonID, &d.Title, &d.Date, &d.ReminderEnabled,
		&reminderType, &reminderInterval, &reminderIntervalUnit,
		&lastReminderSent, &d.CreatedAt, &d.UpdatedAt, &deletedAt,
	)
	if err != nil {
		return nil, err
	}

	if reminderType.Valid {
		rt := models.ReminderType(reminderType.String)
		d.ReminderType = &rt
	}
	if reminderInterval.Valid {
		ri := int(reminderInterval.Int64)
		d.ReminderInterval = &ri
	}
	if reminderIntervalUnit.Valid {
		riu := models.ReminderIntervalUnit(reminderIntervalUnit.String)
		d.ReminderIntervalUnit = &riu
	}
	if lastReminderSent.Valid {
		d.LastReminderSent = &lastReminderSent.Time
	}
	if deletedAt.Valid {
		d.DeletedAt = &deletedAt.Time
	}

	return &d, nil
}

// ListImportantDates returns all important dates for a person
func (db *DB) ListImportantDates(personID string) ([]models.ImportantDate, error) {
	rows, err := db.Query(`
		SELECT id, person_id, title, date, reminder_enabled,
			reminder_type, reminder_interval, reminder_interval_unit,
			last_reminder_sent, created_at, updated_at, deleted_at
		FROM important_dates
		WHERE person_id = ? AND deleted_at IS NULL
		ORDER BY date ASC`, personID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var dates []models.ImportantDate
	for rows.Next() {
		var d models.ImportantDate
		var reminderType, reminderIntervalUnit sql.NullString
		var reminderInterval sql.NullInt64
		var lastReminderSent, deletedAt sql.NullTime

		err := rows.Scan(
			&d.ID, &d.PersonID, &d.Title, &d.Date, &d.ReminderEnabled,
			&reminderType, &reminderInterval, &reminderIntervalUnit,
			&lastReminderSent, &d.CreatedAt, &d.UpdatedAt, &deletedAt,
		)
		if err != nil {
			return nil, err
		}

		if reminderType.Valid {
			rt := models.ReminderType(reminderType.String)
			d.ReminderType = &rt
		}
		if reminderInterval.Valid {
			ri := int(reminderInterval.Int64)
			d.ReminderInterval = &ri
		}
		if reminderIntervalUnit.Valid {
			riu := models.ReminderIntervalUnit(reminderIntervalUnit.String)
			d.ReminderIntervalUnit = &riu
		}
		if lastReminderSent.Valid {
			d.LastReminderSent = &lastReminderSent.Time
		}
		if deletedAt.Valid {
			d.DeletedAt = &deletedAt.Time
		}

		dates = append(dates, d)
	}

	return dates, nil
}

// GetUpcomingBirthdays returns people with birthdays in the next N days
func (db *DB) GetUpcomingBirthdays(userID string, days int) ([]models.ImportantDate, error) {
	// Get current date parts
	now := time.Now()

	rows, err := db.Query(`
		SELECT d.id, d.person_id, d.title, d.date, d.reminder_enabled,
			d.reminder_type, d.reminder_interval, d.reminder_interval_unit,
			d.last_reminder_sent, d.created_at, d.updated_at, d.deleted_at,
			p.id, p.name, p.surname, p.nickname
		FROM important_dates d
		INNER JOIN people p ON d.person_id = p.id
		WHERE p.user_id = ?
		AND d.deleted_at IS NULL
		AND p.deleted_at IS NULL
		AND LOWER(d.title) LIKE '%birthday%'
		ORDER BY
			CASE
				WHEN (strftime('%m-%d', d.date) >= strftime('%m-%d', 'now'))
				THEN strftime('%m-%d', d.date)
				ELSE strftime('%m-%d', d.date, '+1 year')
			END
		LIMIT 20`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var dates []models.ImportantDate
	for rows.Next() {
		var d models.ImportantDate
		var reminderType, reminderIntervalUnit sql.NullString
		var reminderInterval sql.NullInt64
		var lastReminderSent, deletedAt sql.NullTime
		var personID, personName, personSurname, personNickname sql.NullString

		err := rows.Scan(
			&d.ID, &d.PersonID, &d.Title, &d.Date, &d.ReminderEnabled,
			&reminderType, &reminderInterval, &reminderIntervalUnit,
			&lastReminderSent, &d.CreatedAt, &d.UpdatedAt, &deletedAt,
			&personID, &personName, &personSurname, &personNickname,
		)
		if err != nil {
			return nil, err
		}

		if reminderType.Valid {
			rt := models.ReminderType(reminderType.String)
			d.ReminderType = &rt
		}
		if reminderInterval.Valid {
			ri := int(reminderInterval.Int64)
			d.ReminderInterval = &ri
		}
		if reminderIntervalUnit.Valid {
			riu := models.ReminderIntervalUnit(reminderIntervalUnit.String)
			d.ReminderIntervalUnit = &riu
		}
		if lastReminderSent.Valid {
			d.LastReminderSent = &lastReminderSent.Time
		}
		if deletedAt.Valid {
			d.DeletedAt = &deletedAt.Time
		}

		// Attach person info
		if personID.Valid {
			d.Person = &models.Person{
				ID:       personID.String,
				Name:     personName.String,
				Surname:  personSurname.String,
				Nickname: personNickname.String,
			}
		}

		// Calculate if within the specified days
		thisYear := time.Date(now.Year(), d.Date.Month(), d.Date.Day(), 0, 0, 0, 0, time.Local)
		if thisYear.Before(now) {
			thisYear = thisYear.AddDate(1, 0, 0)
		}
		daysUntil := int(thisYear.Sub(now).Hours() / 24)
		if daysUntil <= days {
			dates = append(dates, d)
		}
	}

	return dates, nil
}

// CountImportantDates returns the total count of important dates for a user
func (db *DB) CountImportantDates(userID string) (int, error) {
	var count int
	err := db.QueryRow(`
		SELECT COUNT(*) FROM important_dates d
		INNER JOIN people p ON d.person_id = p.id
		WHERE p.user_id = ? AND d.deleted_at IS NULL AND p.deleted_at IS NULL`, userID).Scan(&count)
	return count, err
}
