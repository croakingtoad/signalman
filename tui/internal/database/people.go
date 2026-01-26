package database

import (
	"database/sql"
	"fmt"
	"time"

	"github.com/mattogodoy/nametag-tui/internal/models"
)

// CreatePerson creates a new person
func (db *DB) CreatePerson(p *models.Person) error {
	p.ID = generateID()
	p.CreatedAt = time.Now()
	p.UpdatedAt = time.Now()

	_, err := db.Exec(`
		INSERT INTO people (id, user_id, name, surname, middle_name, second_last_name, nickname,
			last_contact, notes, relationship_to_user_id, contact_reminder_enabled,
			contact_reminder_interval, contact_reminder_interval_unit, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		p.ID, p.UserID, p.Name, p.Surname, p.MiddleName, p.SecondLastName, p.Nickname,
		p.LastContact, p.Notes, nullString(p.RelationshipToUserID), p.ContactReminderEnabled,
		p.ContactReminderInterval, p.ContactReminderIntervalUnit, p.CreatedAt, p.UpdatedAt,
	)
	return err
}

// UpdatePerson updates an existing person
func (db *DB) UpdatePerson(p *models.Person) error {
	p.UpdatedAt = time.Now()

	_, err := db.Exec(`
		UPDATE people SET name = ?, surname = ?, middle_name = ?, second_last_name = ?,
			nickname = ?, last_contact = ?, notes = ?, relationship_to_user_id = ?,
			contact_reminder_enabled = ?, contact_reminder_interval = ?,
			contact_reminder_interval_unit = ?, updated_at = ?
		WHERE id = ? AND deleted_at IS NULL`,
		p.Name, p.Surname, p.MiddleName, p.SecondLastName, p.Nickname,
		p.LastContact, p.Notes, nullString(p.RelationshipToUserID), p.ContactReminderEnabled,
		p.ContactReminderInterval, p.ContactReminderIntervalUnit, p.UpdatedAt, p.ID,
	)
	return err
}

// DeletePerson soft-deletes a person
func (db *DB) DeletePerson(id string) error {
	now := time.Now()
	_, err := db.Exec("UPDATE people SET deleted_at = ? WHERE id = ?", now, id)
	return err
}

// RestorePerson restores a soft-deleted person
func (db *DB) RestorePerson(id string) error {
	_, err := db.Exec("UPDATE people SET deleted_at = NULL, updated_at = ? WHERE id = ?", time.Now(), id)
	return err
}

// GetPerson retrieves a person by ID
func (db *DB) GetPerson(id string) (*models.Person, error) {
	var p models.Person
	var lastContact, deletedAt sql.NullTime
	var surname, middleName, secondLastName, nickname, notes, relationshipToUserID sql.NullString
	var contactReminderInterval sql.NullInt64
	var contactReminderIntervalUnit sql.NullString

	err := db.QueryRow(`
		SELECT id, user_id, name, surname, middle_name, second_last_name, nickname,
			last_contact, notes, relationship_to_user_id, contact_reminder_enabled,
			contact_reminder_interval, contact_reminder_interval_unit, created_at, updated_at, deleted_at
		FROM people WHERE id = ?`, id).Scan(
		&p.ID, &p.UserID, &p.Name, &surname, &middleName, &secondLastName, &nickname,
		&lastContact, &notes, &relationshipToUserID, &p.ContactReminderEnabled,
		&contactReminderInterval, &contactReminderIntervalUnit, &p.CreatedAt, &p.UpdatedAt, &deletedAt,
	)
	if err != nil {
		return nil, err
	}

	p.Surname = surname.String
	p.MiddleName = middleName.String
	p.SecondLastName = secondLastName.String
	p.Nickname = nickname.String
	p.Notes = notes.String
	p.RelationshipToUserID = relationshipToUserID.String
	if lastContact.Valid {
		p.LastContact = &lastContact.Time
	}
	if deletedAt.Valid {
		p.DeletedAt = &deletedAt.Time
	}
	if contactReminderInterval.Valid {
		interval := int(contactReminderInterval.Int64)
		p.ContactReminderInterval = &interval
	}
	if contactReminderIntervalUnit.Valid {
		unit := models.ReminderIntervalUnit(contactReminderIntervalUnit.String)
		p.ContactReminderIntervalUnit = &unit
	}

	return &p, nil
}

// ListPeople returns all people for a user
func (db *DB) ListPeople(userID string, includeDeleted bool) ([]models.Person, error) {
	query := `
		SELECT id, user_id, name, surname, middle_name, second_last_name, nickname,
			last_contact, notes, relationship_to_user_id, contact_reminder_enabled,
			contact_reminder_interval, contact_reminder_interval_unit, created_at, updated_at, deleted_at
		FROM people WHERE user_id = ?`
	if !includeDeleted {
		query += " AND deleted_at IS NULL"
	}
	query += " ORDER BY name ASC"

	rows, err := db.Query(query, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var people []models.Person
	for rows.Next() {
		var p models.Person
		var lastContact, deletedAt sql.NullTime
		var surname, middleName, secondLastName, nickname, notes, relationshipToUserID sql.NullString
		var contactReminderInterval sql.NullInt64
		var contactReminderIntervalUnit sql.NullString

		err := rows.Scan(
			&p.ID, &p.UserID, &p.Name, &surname, &middleName, &secondLastName, &nickname,
			&lastContact, &notes, &relationshipToUserID, &p.ContactReminderEnabled,
			&contactReminderInterval, &contactReminderIntervalUnit, &p.CreatedAt, &p.UpdatedAt, &deletedAt,
		)
		if err != nil {
			return nil, err
		}

		p.Surname = surname.String
		p.MiddleName = middleName.String
		p.SecondLastName = secondLastName.String
		p.Nickname = nickname.String
		p.Notes = notes.String
		p.RelationshipToUserID = relationshipToUserID.String
		if lastContact.Valid {
			p.LastContact = &lastContact.Time
		}
		if deletedAt.Valid {
			p.DeletedAt = &deletedAt.Time
		}
		if contactReminderInterval.Valid {
			interval := int(contactReminderInterval.Int64)
			p.ContactReminderInterval = &interval
		}
		if contactReminderIntervalUnit.Valid {
			unit := models.ReminderIntervalUnit(contactReminderIntervalUnit.String)
			p.ContactReminderIntervalUnit = &unit
		}

		people = append(people, p)
	}

	return people, nil
}

// SearchPeople searches for people by name
func (db *DB) SearchPeople(userID, query string) ([]models.Person, error) {
	searchQuery := "%" + query + "%"
	sqlQuery := `
		SELECT id, user_id, name, surname, middle_name, second_last_name, nickname,
			last_contact, notes, relationship_to_user_id, contact_reminder_enabled,
			contact_reminder_interval, contact_reminder_interval_unit, created_at, updated_at, deleted_at
		FROM people
		WHERE user_id = ? AND deleted_at IS NULL
		AND (name LIKE ? OR surname LIKE ? OR nickname LIKE ? OR middle_name LIKE ?)
		ORDER BY name ASC`

	rows, err := db.Query(sqlQuery, userID, searchQuery, searchQuery, searchQuery, searchQuery)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var people []models.Person
	for rows.Next() {
		var p models.Person
		var lastContact, deletedAt sql.NullTime
		var surname, middleName, secondLastName, nickname, notes, relationshipToUserID sql.NullString
		var contactReminderInterval sql.NullInt64
		var contactReminderIntervalUnit sql.NullString

		err := rows.Scan(
			&p.ID, &p.UserID, &p.Name, &surname, &middleName, &secondLastName, &nickname,
			&lastContact, &notes, &relationshipToUserID, &p.ContactReminderEnabled,
			&contactReminderInterval, &contactReminderIntervalUnit, &p.CreatedAt, &p.UpdatedAt, &deletedAt,
		)
		if err != nil {
			return nil, err
		}

		p.Surname = surname.String
		p.MiddleName = middleName.String
		p.SecondLastName = secondLastName.String
		p.Nickname = nickname.String
		p.Notes = notes.String
		p.RelationshipToUserID = relationshipToUserID.String
		if lastContact.Valid {
			p.LastContact = &lastContact.Time
		}
		if deletedAt.Valid {
			p.DeletedAt = &deletedAt.Time
		}
		if contactReminderInterval.Valid {
			interval := int(contactReminderInterval.Int64)
			p.ContactReminderInterval = &interval
		}
		if contactReminderIntervalUnit.Valid {
			unit := models.ReminderIntervalUnit(contactReminderIntervalUnit.String)
			p.ContactReminderIntervalUnit = &unit
		}

		people = append(people, p)
	}

	return people, nil
}

// CountPeople returns the total count of people for a user
func (db *DB) CountPeople(userID string) (int, error) {
	var count int
	err := db.QueryRow("SELECT COUNT(*) FROM people WHERE user_id = ? AND deleted_at IS NULL", userID).Scan(&count)
	return count, err
}

// nullString converts an empty string to sql.NullString
func nullString(s string) sql.NullString {
	if s == "" {
		return sql.NullString{Valid: false}
	}
	return sql.NullString{String: s, Valid: true}
}

// GetPersonWithRelations retrieves a person with their relations loaded
func (db *DB) GetPersonWithRelations(id string) (*models.Person, error) {
	p, err := db.GetPerson(id)
	if err != nil {
		return nil, err
	}

	// Load groups
	groups, err := db.GetPersonGroups(id)
	if err != nil {
		return nil, fmt.Errorf("failed to load groups: %w", err)
	}
	p.Groups = groups

	// Load important dates
	dates, err := db.ListImportantDates(id)
	if err != nil {
		return nil, fmt.Errorf("failed to load important dates: %w", err)
	}
	p.ImportantDates = dates

	// Load relationships
	relationships, err := db.GetPersonRelationships(id)
	if err != nil {
		return nil, fmt.Errorf("failed to load relationships: %w", err)
	}
	p.RelationshipsFrom = relationships

	return p, nil
}
