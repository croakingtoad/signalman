package database

import (
	"encoding/json"
	"fmt"
	"os"
	"time"

	"github.com/mattogodoy/nametag-tui/internal/models"
)

// ExportData represents the complete data export
type ExportData struct {
	ExportedAt        time.Time                 `json:"exportedAt"`
	Version           string                    `json:"version"`
	People            []models.Person           `json:"people"`
	Groups            []models.Group            `json:"groups"`
	RelationshipTypes []models.RelationshipType `json:"relationshipTypes"`
	Relationships     []models.Relationship     `json:"relationships"`
	ImportantDates    []models.ImportantDate    `json:"importantDates"`
	PersonGroups      []models.PersonGroup      `json:"personGroups"`
}

// ExportAll exports all data for a user
func (db *DB) ExportAll(userID string) (*ExportData, error) {
	export := &ExportData{
		ExportedAt: time.Now(),
		Version:    "1.0",
	}

	// Export people
	people, err := db.ListPeople(userID, false)
	if err != nil {
		return nil, fmt.Errorf("failed to export people: %w", err)
	}
	export.People = people

	// Export groups
	groups, err := db.ListGroups(userID, false)
	if err != nil {
		return nil, fmt.Errorf("failed to export groups: %w", err)
	}
	export.Groups = groups

	// Export relationship types
	types, err := db.ListRelationshipTypes(userID, false)
	if err != nil {
		return nil, fmt.Errorf("failed to export relationship types: %w", err)
	}
	export.RelationshipTypes = types

	// Export relationships and important dates for each person
	var allRelationships []models.Relationship
	var allDates []models.ImportantDate
	for _, p := range people {
		rels, err := db.GetPersonRelationships(p.ID)
		if err != nil {
			return nil, fmt.Errorf("failed to export relationships for person %s: %w", p.ID, err)
		}
		allRelationships = append(allRelationships, rels...)

		dates, err := db.ListImportantDates(p.ID)
		if err != nil {
			return nil, fmt.Errorf("failed to export important dates for person %s: %w", p.ID, err)
		}
		allDates = append(allDates, dates...)
	}
	export.Relationships = allRelationships
	export.ImportantDates = allDates

	// Export person-group associations
	var personGroups []models.PersonGroup
	rows, err := db.Query(`
		SELECT pg.person_id, pg.group_id, pg.added_at
		FROM person_groups pg
		INNER JOIN people p ON pg.person_id = p.id
		WHERE p.user_id = ? AND p.deleted_at IS NULL`, userID)
	if err != nil {
		return nil, fmt.Errorf("failed to export person groups: %w", err)
	}
	defer rows.Close()

	for rows.Next() {
		var pg models.PersonGroup
		if err := rows.Scan(&pg.PersonID, &pg.GroupID, &pg.AddedAt); err != nil {
			return nil, err
		}
		personGroups = append(personGroups, pg)
	}
	export.PersonGroups = personGroups

	return export, nil
}

// ExportToFile exports all data to a JSON file
func (db *DB) ExportToFile(userID, filePath string) error {
	export, err := db.ExportAll(userID)
	if err != nil {
		return err
	}

	data, err := json.MarshalIndent(export, "", "  ")
	if err != nil {
		return fmt.Errorf("failed to marshal export data: %w", err)
	}

	if err := os.WriteFile(filePath, data, 0644); err != nil {
		return fmt.Errorf("failed to write export file: %w", err)
	}

	return nil
}

// ImportFromFile imports data from a JSON file
func (db *DB) ImportFromFile(userID, filePath string) error {
	data, err := os.ReadFile(filePath)
	if err != nil {
		return fmt.Errorf("failed to read import file: %w", err)
	}

	var importData ExportData
	if err := json.Unmarshal(data, &importData); err != nil {
		return fmt.Errorf("failed to parse import file: %w", err)
	}

	return db.ImportData(userID, &importData)
}

// ImportData imports data from an ExportData structure
func (db *DB) ImportData(userID string, data *ExportData) error {
	// Map old IDs to new IDs
	personIDMap := make(map[string]string)
	groupIDMap := make(map[string]string)
	relationshipTypeIDMap := make(map[string]string)

	// Import relationship types first (they might be referenced by people)
	for _, rt := range data.RelationshipTypes {
		oldID := rt.ID
		rt.UserID = userID
		rt.ID = ""        // Will be regenerated
		rt.InverseID = "" // Will be fixed in second pass
		if err := db.CreateRelationshipType(&rt); err != nil {
			return fmt.Errorf("failed to import relationship type %s: %w", rt.Name, err)
		}
		relationshipTypeIDMap[oldID] = rt.ID
	}

	// Fix inverse relationships
	for oldID, newID := range relationshipTypeIDMap {
		for _, rt := range data.RelationshipTypes {
			if rt.ID == oldID && rt.InverseID != "" {
				if newInverseID, ok := relationshipTypeIDMap[rt.InverseID]; ok {
					_, err := db.Exec("UPDATE relationship_types SET inverse_id = ? WHERE id = ?", newInverseID, newID)
					if err != nil {
						return err
					}
				}
			}
		}
	}

	// Import groups
	for _, g := range data.Groups {
		oldID := g.ID
		g.UserID = userID
		g.ID = "" // Will be regenerated
		if err := db.CreateGroup(&g); err != nil {
			return fmt.Errorf("failed to import group %s: %w", g.Name, err)
		}
		groupIDMap[oldID] = g.ID
	}

	// Import people
	for _, p := range data.People {
		oldID := p.ID
		p.UserID = userID
		p.ID = "" // Will be regenerated
		if p.RelationshipToUserID != "" {
			if newID, ok := relationshipTypeIDMap[p.RelationshipToUserID]; ok {
				p.RelationshipToUserID = newID
			} else {
				p.RelationshipToUserID = ""
			}
		}
		if err := db.CreatePerson(&p); err != nil {
			return fmt.Errorf("failed to import person %s: %w", p.Name, err)
		}
		personIDMap[oldID] = p.ID
	}

	// Import relationships
	for _, r := range data.Relationships {
		newPersonID, ok1 := personIDMap[r.PersonID]
		newRelatedPersonID, ok2 := personIDMap[r.RelatedPersonID]
		if !ok1 || !ok2 {
			continue // Skip if either person wasn't imported
		}
		r.PersonID = newPersonID
		r.RelatedPersonID = newRelatedPersonID
		r.ID = "" // Will be regenerated
		if r.RelationshipTypeID != "" {
			if newID, ok := relationshipTypeIDMap[r.RelationshipTypeID]; ok {
				r.RelationshipTypeID = newID
			} else {
				r.RelationshipTypeID = ""
			}
		}
		if err := db.CreateRelationship(&r); err != nil {
			return fmt.Errorf("failed to import relationship: %w", err)
		}
	}

	// Import important dates
	for _, d := range data.ImportantDates {
		newPersonID, ok := personIDMap[d.PersonID]
		if !ok {
			continue // Skip if person wasn't imported
		}
		d.PersonID = newPersonID
		d.ID = "" // Will be regenerated
		if err := db.CreateImportantDate(&d); err != nil {
			return fmt.Errorf("failed to import important date %s: %w", d.Title, err)
		}
	}

	// Import person-group associations
	for _, pg := range data.PersonGroups {
		newPersonID, ok1 := personIDMap[pg.PersonID]
		newGroupID, ok2 := groupIDMap[pg.GroupID]
		if !ok1 || !ok2 {
			continue // Skip if either wasn't imported
		}
		if err := db.AddPersonToGroup(newPersonID, newGroupID); err != nil {
			return fmt.Errorf("failed to import person-group association: %w", err)
		}
	}

	return nil
}
