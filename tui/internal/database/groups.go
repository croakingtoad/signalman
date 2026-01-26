package database

import (
	"database/sql"
	"time"

	"github.com/mattogodoy/nametag-tui/internal/models"
)

// CreateGroup creates a new group
func (db *DB) CreateGroup(g *models.Group) error {
	g.ID = generateID()
	g.CreatedAt = time.Now()
	g.UpdatedAt = time.Now()

	_, err := db.Exec(`
		INSERT INTO groups (id, user_id, name, description, color, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?, ?, ?)`,
		g.ID, g.UserID, g.Name, g.Description, g.Color, g.CreatedAt, g.UpdatedAt,
	)
	return err
}

// UpdateGroup updates an existing group
func (db *DB) UpdateGroup(g *models.Group) error {
	g.UpdatedAt = time.Now()

	_, err := db.Exec(`
		UPDATE groups SET name = ?, description = ?, color = ?, updated_at = ?
		WHERE id = ? AND deleted_at IS NULL`,
		g.Name, g.Description, g.Color, g.UpdatedAt, g.ID,
	)
	return err
}

// DeleteGroup soft-deletes a group
func (db *DB) DeleteGroup(id string) error {
	now := time.Now()
	_, err := db.Exec("UPDATE groups SET deleted_at = ? WHERE id = ?", now, id)
	return err
}

// RestoreGroup restores a soft-deleted group
func (db *DB) RestoreGroup(id string) error {
	_, err := db.Exec("UPDATE groups SET deleted_at = NULL, updated_at = ? WHERE id = ?", time.Now(), id)
	return err
}

// GetGroup retrieves a group by ID
func (db *DB) GetGroup(id string) (*models.Group, error) {
	var g models.Group
	var description, color sql.NullString
	var deletedAt sql.NullTime

	err := db.QueryRow(`
		SELECT id, user_id, name, description, color, created_at, updated_at, deleted_at
		FROM groups WHERE id = ?`, id).Scan(
		&g.ID, &g.UserID, &g.Name, &description, &color, &g.CreatedAt, &g.UpdatedAt, &deletedAt,
	)
	if err != nil {
		return nil, err
	}

	g.Description = description.String
	g.Color = color.String
	if deletedAt.Valid {
		g.DeletedAt = &deletedAt.Time
	}

	return &g, nil
}

// ListGroups returns all groups for a user
func (db *DB) ListGroups(userID string, includeDeleted bool) ([]models.Group, error) {
	query := `
		SELECT id, user_id, name, description, color, created_at, updated_at, deleted_at
		FROM groups WHERE user_id = ?`
	if !includeDeleted {
		query += " AND deleted_at IS NULL"
	}
	query += " ORDER BY name ASC"

	rows, err := db.Query(query, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var groups []models.Group
	for rows.Next() {
		var g models.Group
		var description, color sql.NullString
		var deletedAt sql.NullTime

		err := rows.Scan(
			&g.ID, &g.UserID, &g.Name, &description, &color, &g.CreatedAt, &g.UpdatedAt, &deletedAt,
		)
		if err != nil {
			return nil, err
		}

		g.Description = description.String
		g.Color = color.String
		if deletedAt.Valid {
			g.DeletedAt = &deletedAt.Time
		}

		groups = append(groups, g)
	}

	return groups, nil
}

// AddPersonToGroup adds a person to a group
func (db *DB) AddPersonToGroup(personID, groupID string) error {
	_, err := db.Exec(`
		INSERT OR IGNORE INTO person_groups (person_id, group_id, added_at)
		VALUES (?, ?, ?)`,
		personID, groupID, time.Now(),
	)
	return err
}

// RemovePersonFromGroup removes a person from a group
func (db *DB) RemovePersonFromGroup(personID, groupID string) error {
	_, err := db.Exec("DELETE FROM person_groups WHERE person_id = ? AND group_id = ?", personID, groupID)
	return err
}

// GetPersonGroups returns all groups a person belongs to
func (db *DB) GetPersonGroups(personID string) ([]models.Group, error) {
	rows, err := db.Query(`
		SELECT g.id, g.user_id, g.name, g.description, g.color, g.created_at, g.updated_at, g.deleted_at
		FROM groups g
		INNER JOIN person_groups pg ON g.id = pg.group_id
		WHERE pg.person_id = ? AND g.deleted_at IS NULL
		ORDER BY g.name ASC`, personID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var groups []models.Group
	for rows.Next() {
		var g models.Group
		var description, color sql.NullString
		var deletedAt sql.NullTime

		err := rows.Scan(
			&g.ID, &g.UserID, &g.Name, &description, &color, &g.CreatedAt, &g.UpdatedAt, &deletedAt,
		)
		if err != nil {
			return nil, err
		}

		g.Description = description.String
		g.Color = color.String
		if deletedAt.Valid {
			g.DeletedAt = &deletedAt.Time
		}

		groups = append(groups, g)
	}

	return groups, nil
}

// GetGroupMembers returns all people in a group
func (db *DB) GetGroupMembers(groupID string) ([]models.Person, error) {
	rows, err := db.Query(`
		SELECT p.id, p.user_id, p.name, p.surname, p.middle_name, p.second_last_name, p.nickname,
			p.last_contact, p.notes, p.relationship_to_user_id, p.contact_reminder_enabled,
			p.contact_reminder_interval, p.contact_reminder_interval_unit, p.created_at, p.updated_at, p.deleted_at
		FROM people p
		INNER JOIN person_groups pg ON p.id = pg.person_id
		WHERE pg.group_id = ? AND p.deleted_at IS NULL
		ORDER BY p.name ASC`, groupID)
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

// CountGroups returns the total count of groups for a user
func (db *DB) CountGroups(userID string) (int, error) {
	var count int
	err := db.QueryRow("SELECT COUNT(*) FROM groups WHERE user_id = ? AND deleted_at IS NULL", userID).Scan(&count)
	return count, err
}
