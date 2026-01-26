package database

import (
	"database/sql"
	"time"

	"github.com/mattogodoy/nametag-tui/internal/models"
)

// CreateRelationshipType creates a new relationship type
func (db *DB) CreateRelationshipType(rt *models.RelationshipType) error {
	rt.ID = generateID()
	rt.CreatedAt = time.Now()
	rt.UpdatedAt = time.Now()

	_, err := db.Exec(`
		INSERT INTO relationship_types (id, user_id, name, label, color, inverse_id, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?)`,
		rt.ID, rt.UserID, rt.Name, rt.Label, rt.Color, nullString(rt.InverseID), rt.CreatedAt, rt.UpdatedAt,
	)
	return err
}

// UpdateRelationshipType updates an existing relationship type
func (db *DB) UpdateRelationshipType(rt *models.RelationshipType) error {
	rt.UpdatedAt = time.Now()

	_, err := db.Exec(`
		UPDATE relationship_types SET name = ?, label = ?, color = ?, inverse_id = ?, updated_at = ?
		WHERE id = ? AND deleted_at IS NULL`,
		rt.Name, rt.Label, rt.Color, nullString(rt.InverseID), rt.UpdatedAt, rt.ID,
	)
	return err
}

// DeleteRelationshipType soft-deletes a relationship type
func (db *DB) DeleteRelationshipType(id string) error {
	now := time.Now()
	_, err := db.Exec("UPDATE relationship_types SET deleted_at = ? WHERE id = ?", now, id)
	return err
}

// GetRelationshipType retrieves a relationship type by ID
func (db *DB) GetRelationshipType(id string) (*models.RelationshipType, error) {
	var rt models.RelationshipType
	var color, inverseID sql.NullString
	var deletedAt sql.NullTime

	err := db.QueryRow(`
		SELECT id, user_id, name, label, color, inverse_id, created_at, updated_at, deleted_at
		FROM relationship_types WHERE id = ?`, id).Scan(
		&rt.ID, &rt.UserID, &rt.Name, &rt.Label, &color, &inverseID, &rt.CreatedAt, &rt.UpdatedAt, &deletedAt,
	)
	if err != nil {
		return nil, err
	}

	rt.Color = color.String
	rt.InverseID = inverseID.String
	if deletedAt.Valid {
		rt.DeletedAt = &deletedAt.Time
	}

	return &rt, nil
}

// ListRelationshipTypes returns all relationship types for a user
func (db *DB) ListRelationshipTypes(userID string, includeDeleted bool) ([]models.RelationshipType, error) {
	query := `
		SELECT id, user_id, name, label, color, inverse_id, created_at, updated_at, deleted_at
		FROM relationship_types WHERE user_id = ?`
	if !includeDeleted {
		query += " AND deleted_at IS NULL"
	}
	query += " ORDER BY label ASC"

	rows, err := db.Query(query, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var types []models.RelationshipType
	for rows.Next() {
		var rt models.RelationshipType
		var color, inverseID sql.NullString
		var deletedAt sql.NullTime

		err := rows.Scan(
			&rt.ID, &rt.UserID, &rt.Name, &rt.Label, &color, &inverseID, &rt.CreatedAt, &rt.UpdatedAt, &deletedAt,
		)
		if err != nil {
			return nil, err
		}

		rt.Color = color.String
		rt.InverseID = inverseID.String
		if deletedAt.Valid {
			rt.DeletedAt = &deletedAt.Time
		}

		types = append(types, rt)
	}

	return types, nil
}

// CreateRelationship creates a new relationship between two people
func (db *DB) CreateRelationship(r *models.Relationship) error {
	r.ID = generateID()
	r.CreatedAt = time.Now()
	r.UpdatedAt = time.Now()

	_, err := db.Exec(`
		INSERT INTO relationships (id, person_id, related_person_id, relationship_type_id, notes, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?, ?, ?)`,
		r.ID, r.PersonID, r.RelatedPersonID, nullString(r.RelationshipTypeID), r.Notes, r.CreatedAt, r.UpdatedAt,
	)
	return err
}

// UpdateRelationship updates an existing relationship
func (db *DB) UpdateRelationship(r *models.Relationship) error {
	r.UpdatedAt = time.Now()

	_, err := db.Exec(`
		UPDATE relationships SET relationship_type_id = ?, notes = ?, updated_at = ?
		WHERE id = ? AND deleted_at IS NULL`,
		nullString(r.RelationshipTypeID), r.Notes, r.UpdatedAt, r.ID,
	)
	return err
}

// DeleteRelationship soft-deletes a relationship
func (db *DB) DeleteRelationship(id string) error {
	now := time.Now()
	_, err := db.Exec("UPDATE relationships SET deleted_at = ? WHERE id = ?", now, id)
	return err
}

// GetRelationship retrieves a relationship by ID
func (db *DB) GetRelationship(id string) (*models.Relationship, error) {
	var r models.Relationship
	var relationshipTypeID, notes sql.NullString
	var deletedAt sql.NullTime

	err := db.QueryRow(`
		SELECT id, person_id, related_person_id, relationship_type_id, notes, created_at, updated_at, deleted_at
		FROM relationships WHERE id = ?`, id).Scan(
		&r.ID, &r.PersonID, &r.RelatedPersonID, &relationshipTypeID, &notes, &r.CreatedAt, &r.UpdatedAt, &deletedAt,
	)
	if err != nil {
		return nil, err
	}

	r.RelationshipTypeID = relationshipTypeID.String
	r.Notes = notes.String
	if deletedAt.Valid {
		r.DeletedAt = &deletedAt.Time
	}

	return &r, nil
}

// GetPersonRelationships returns all relationships for a person
func (db *DB) GetPersonRelationships(personID string) ([]models.Relationship, error) {
	rows, err := db.Query(`
		SELECT r.id, r.person_id, r.related_person_id, r.relationship_type_id, r.notes,
			r.created_at, r.updated_at, r.deleted_at,
			p.id, p.name, p.surname, p.nickname,
			rt.id, rt.name, rt.label, rt.color
		FROM relationships r
		LEFT JOIN people p ON r.related_person_id = p.id
		LEFT JOIN relationship_types rt ON r.relationship_type_id = rt.id
		WHERE r.person_id = ? AND r.deleted_at IS NULL
		ORDER BY p.name ASC`, personID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var relationships []models.Relationship
	for rows.Next() {
		var r models.Relationship
		var relationshipTypeID, notes sql.NullString
		var deletedAt sql.NullTime
		var personName, personSurname, personNickname sql.NullString
		var relatedPersonID sql.NullString
		var rtID, rtName, rtLabel, rtColor sql.NullString

		err := rows.Scan(
			&r.ID, &r.PersonID, &r.RelatedPersonID, &relationshipTypeID, &notes,
			&r.CreatedAt, &r.UpdatedAt, &deletedAt,
			&relatedPersonID, &personName, &personSurname, &personNickname,
			&rtID, &rtName, &rtLabel, &rtColor,
		)
		if err != nil {
			return nil, err
		}

		r.RelationshipTypeID = relationshipTypeID.String
		r.Notes = notes.String
		if deletedAt.Valid {
			r.DeletedAt = &deletedAt.Time
		}

		// Attach related person
		if relatedPersonID.Valid {
			r.RelatedPerson = &models.Person{
				ID:       relatedPersonID.String,
				Name:     personName.String,
				Surname:  personSurname.String,
				Nickname: personNickname.String,
			}
		}

		// Attach relationship type
		if rtID.Valid {
			r.RelationshipType = &models.RelationshipType{
				ID:    rtID.String,
				Name:  rtName.String,
				Label: rtLabel.String,
				Color: rtColor.String,
			}
		}

		relationships = append(relationships, r)
	}

	return relationships, nil
}

// CountRelationships returns the total count of relationships for a user
func (db *DB) CountRelationships(userID string) (int, error) {
	var count int
	err := db.QueryRow(`
		SELECT COUNT(*) FROM relationships r
		INNER JOIN people p ON r.person_id = p.id
		WHERE p.user_id = ? AND r.deleted_at IS NULL`, userID).Scan(&count)
	return count, err
}

// CreateDefaultRelationshipTypes creates default relationship types for a new user
func (db *DB) CreateDefaultRelationshipTypes(userID string) error {
	defaults := []struct {
		name    string
		label   string
		color   string
		inverse string
	}{
		{"PARENT", "Parent", "#4CAF50", "CHILD"},
		{"CHILD", "Child", "#8BC34A", "PARENT"},
		{"SIBLING", "Sibling", "#2196F3", "SIBLING"},
		{"SPOUSE", "Spouse", "#E91E63", "SPOUSE"},
		{"PARTNER", "Partner", "#FF4081", "PARTNER"},
		{"FRIEND", "Friend", "#9C27B0", "FRIEND"},
		{"COLLEAGUE", "Colleague", "#FF9800", "COLLEAGUE"},
		{"MENTOR", "Mentor", "#795548", "MENTEE"},
		{"MENTEE", "Mentee", "#A1887F", "MENTOR"},
	}

	// First pass: create all types
	typeIDs := make(map[string]string)
	for _, d := range defaults {
		rt := &models.RelationshipType{
			UserID: userID,
			Name:   d.name,
			Label:  d.label,
			Color:  d.color,
		}
		if err := db.CreateRelationshipType(rt); err != nil {
			return err
		}
		typeIDs[d.name] = rt.ID
	}

	// Second pass: set inverse relationships
	for _, d := range defaults {
		if inverseID, ok := typeIDs[d.inverse]; ok {
			_, err := db.Exec("UPDATE relationship_types SET inverse_id = ? WHERE id = ?", inverseID, typeIDs[d.name])
			if err != nil {
				return err
			}
		}
	}

	return nil
}
