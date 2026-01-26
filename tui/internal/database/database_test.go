package database

import (
	"os"
	"testing"
	"time"

	"github.com/mattogodoy/nametag-tui/internal/models"
)

func setupTestDB(t *testing.T) (*DB, func()) {
	t.Helper()

	// Create temp file for test database
	tmpFile, err := os.CreateTemp("", "nametag-test-*.db")
	if err != nil {
		t.Fatalf("Failed to create temp file: %v", err)
	}
	tmpFile.Close()

	db, err := New(tmpFile.Name())
	if err != nil {
		os.Remove(tmpFile.Name())
		t.Fatalf("Failed to create database: %v", err)
	}

	cleanup := func() {
		db.Close()
		os.Remove(tmpFile.Name())
	}

	return db, cleanup
}

func TestNew(t *testing.T) {
	db, cleanup := setupTestDB(t)
	defer cleanup()

	if db == nil {
		t.Error("Expected non-nil database")
	}
}

func TestEnsureDefaultUser(t *testing.T) {
	db, cleanup := setupTestDB(t)
	defer cleanup()

	// First call should create user
	user1, err := db.EnsureDefaultUser()
	if err != nil {
		t.Fatalf("EnsureDefaultUser() error = %v", err)
	}
	if user1 == nil {
		t.Fatal("Expected non-nil user")
	}
	if user1.ID == "" {
		t.Error("Expected user to have ID")
	}
	if user1.Email != "local@nametag.local" {
		t.Errorf("User email = %q, want %q", user1.Email, "local@nametag.local")
	}

	// Second call should return same user
	user2, err := db.EnsureDefaultUser()
	if err != nil {
		t.Fatalf("EnsureDefaultUser() second call error = %v", err)
	}
	if user2.ID != user1.ID {
		t.Errorf("User IDs don't match: %q vs %q", user2.ID, user1.ID)
	}
}

func TestPersonCRUD(t *testing.T) {
	db, cleanup := setupTestDB(t)
	defer cleanup()

	user, err := db.EnsureDefaultUser()
	if err != nil {
		t.Fatalf("Failed to create user: %v", err)
	}

	// Create
	person := &models.Person{
		UserID:   user.ID,
		Name:     "John",
		Surname:  "Doe",
		Nickname: "Johnny",
		Notes:    "Test notes",
	}
	err = db.CreatePerson(person)
	if err != nil {
		t.Fatalf("CreatePerson() error = %v", err)
	}
	if person.ID == "" {
		t.Error("Expected person to have ID after creation")
	}

	// Read
	retrieved, err := db.GetPerson(person.ID)
	if err != nil {
		t.Fatalf("GetPerson() error = %v", err)
	}
	if retrieved.Name != person.Name {
		t.Errorf("Retrieved name = %q, want %q", retrieved.Name, person.Name)
	}
	if retrieved.Surname != person.Surname {
		t.Errorf("Retrieved surname = %q, want %q", retrieved.Surname, person.Surname)
	}

	// Update
	person.Name = "Jane"
	err = db.UpdatePerson(person)
	if err != nil {
		t.Fatalf("UpdatePerson() error = %v", err)
	}
	updated, _ := db.GetPerson(person.ID)
	if updated.Name != "Jane" {
		t.Errorf("Updated name = %q, want %q", updated.Name, "Jane")
	}

	// List
	people, err := db.ListPeople(user.ID, false)
	if err != nil {
		t.Fatalf("ListPeople() error = %v", err)
	}
	if len(people) != 1 {
		t.Errorf("ListPeople() returned %d people, want 1", len(people))
	}

	// Delete
	err = db.DeletePerson(person.ID)
	if err != nil {
		t.Fatalf("DeletePerson() error = %v", err)
	}

	// Verify soft delete
	people, _ = db.ListPeople(user.ID, false)
	if len(people) != 0 {
		t.Errorf("After delete, ListPeople() returned %d people, want 0", len(people))
	}

	// Include deleted
	people, _ = db.ListPeople(user.ID, true)
	if len(people) != 1 {
		t.Errorf("After delete with includeDeleted, ListPeople() returned %d people, want 1", len(people))
	}
}

func TestGroupCRUD(t *testing.T) {
	db, cleanup := setupTestDB(t)
	defer cleanup()

	user, _ := db.EnsureDefaultUser()

	// Create
	group := &models.Group{
		UserID:      user.ID,
		Name:        "Friends",
		Description: "Close friends",
		Color:       "#4CAF50",
	}
	err := db.CreateGroup(group)
	if err != nil {
		t.Fatalf("CreateGroup() error = %v", err)
	}
	if group.ID == "" {
		t.Error("Expected group to have ID after creation")
	}

	// Read
	retrieved, err := db.GetGroup(group.ID)
	if err != nil {
		t.Fatalf("GetGroup() error = %v", err)
	}
	if retrieved.Name != group.Name {
		t.Errorf("Retrieved name = %q, want %q", retrieved.Name, group.Name)
	}

	// List
	groups, err := db.ListGroups(user.ID, false)
	if err != nil {
		t.Fatalf("ListGroups() error = %v", err)
	}
	if len(groups) != 1 {
		t.Errorf("ListGroups() returned %d groups, want 1", len(groups))
	}

	// Delete
	err = db.DeleteGroup(group.ID)
	if err != nil {
		t.Fatalf("DeleteGroup() error = %v", err)
	}
	groups, _ = db.ListGroups(user.ID, false)
	if len(groups) != 0 {
		t.Errorf("After delete, ListGroups() returned %d groups, want 0", len(groups))
	}
}

func TestPersonGroupAssociation(t *testing.T) {
	db, cleanup := setupTestDB(t)
	defer cleanup()

	user, _ := db.EnsureDefaultUser()

	// Create person and group
	person := &models.Person{UserID: user.ID, Name: "John"}
	db.CreatePerson(person)

	group := &models.Group{UserID: user.ID, Name: "Friends"}
	db.CreateGroup(group)

	// Add person to group
	err := db.AddPersonToGroup(person.ID, group.ID)
	if err != nil {
		t.Fatalf("AddPersonToGroup() error = %v", err)
	}

	// Get person's groups
	groups, err := db.GetPersonGroups(person.ID)
	if err != nil {
		t.Fatalf("GetPersonGroups() error = %v", err)
	}
	if len(groups) != 1 {
		t.Errorf("GetPersonGroups() returned %d groups, want 1", len(groups))
	}

	// Get group members
	members, err := db.GetGroupMembers(group.ID)
	if err != nil {
		t.Fatalf("GetGroupMembers() error = %v", err)
	}
	if len(members) != 1 {
		t.Errorf("GetGroupMembers() returned %d members, want 1", len(members))
	}

	// Remove person from group
	err = db.RemovePersonFromGroup(person.ID, group.ID)
	if err != nil {
		t.Fatalf("RemovePersonFromGroup() error = %v", err)
	}
	groups, _ = db.GetPersonGroups(person.ID)
	if len(groups) != 0 {
		t.Errorf("After removal, GetPersonGroups() returned %d groups, want 0", len(groups))
	}
}

func TestRelationshipTypeCRUD(t *testing.T) {
	db, cleanup := setupTestDB(t)
	defer cleanup()

	user, _ := db.EnsureDefaultUser()

	// Create
	rt := &models.RelationshipType{
		UserID: user.ID,
		Name:   "PARENT",
		Label:  "Parent",
		Color:  "#4CAF50",
	}
	err := db.CreateRelationshipType(rt)
	if err != nil {
		t.Fatalf("CreateRelationshipType() error = %v", err)
	}

	// List
	types, err := db.ListRelationshipTypes(user.ID, false)
	if err != nil {
		t.Fatalf("ListRelationshipTypes() error = %v", err)
	}
	if len(types) != 1 {
		t.Errorf("ListRelationshipTypes() returned %d types, want 1", len(types))
	}

	// Create defaults
	err = db.CreateDefaultRelationshipTypes(user.ID)
	if err != nil {
		t.Fatalf("CreateDefaultRelationshipTypes() error = %v", err)
	}
	types, _ = db.ListRelationshipTypes(user.ID, false)
	if len(types) < 5 {
		t.Errorf("After creating defaults, ListRelationshipTypes() returned %d types, want at least 5", len(types))
	}
}

func TestImportantDateCRUD(t *testing.T) {
	db, cleanup := setupTestDB(t)
	defer cleanup()

	user, _ := db.EnsureDefaultUser()
	person := &models.Person{UserID: user.ID, Name: "John"}
	db.CreatePerson(person)

	// Create
	date := &models.ImportantDate{
		PersonID:        person.ID,
		Title:           "Birthday",
		Date:            time.Date(1990, 6, 15, 0, 0, 0, 0, time.UTC),
		ReminderEnabled: true,
	}
	err := db.CreateImportantDate(date)
	if err != nil {
		t.Fatalf("CreateImportantDate() error = %v", err)
	}

	// List
	dates, err := db.ListImportantDates(person.ID)
	if err != nil {
		t.Fatalf("ListImportantDates() error = %v", err)
	}
	if len(dates) != 1 {
		t.Errorf("ListImportantDates() returned %d dates, want 1", len(dates))
	}

	// Delete
	err = db.DeleteImportantDate(date.ID)
	if err != nil {
		t.Fatalf("DeleteImportantDate() error = %v", err)
	}
	dates, _ = db.ListImportantDates(person.ID)
	if len(dates) != 0 {
		t.Errorf("After delete, ListImportantDates() returned %d dates, want 0", len(dates))
	}
}

func TestSearchPeople(t *testing.T) {
	db, cleanup := setupTestDB(t)
	defer cleanup()

	user, _ := db.EnsureDefaultUser()

	// Create test people
	people := []models.Person{
		{UserID: user.ID, Name: "John", Surname: "Doe"},
		{UserID: user.ID, Name: "Jane", Surname: "Smith"},
		{UserID: user.ID, Name: "Johnny", Surname: "Appleseed"},
	}
	for i := range people {
		db.CreatePerson(&people[i])
	}

	// Search by first name
	results, err := db.SearchPeople(user.ID, "John")
	if err != nil {
		t.Fatalf("SearchPeople() error = %v", err)
	}
	if len(results) != 2 { // John and Johnny
		t.Errorf("SearchPeople('John') returned %d results, want 2", len(results))
	}

	// Search by surname
	results, _ = db.SearchPeople(user.ID, "Doe")
	if len(results) != 1 {
		t.Errorf("SearchPeople('Doe') returned %d results, want 1", len(results))
	}

	// Search with no results
	results, _ = db.SearchPeople(user.ID, "xyz")
	if len(results) != 0 {
		t.Errorf("SearchPeople('xyz') returned %d results, want 0", len(results))
	}
}

func TestCountFunctions(t *testing.T) {
	db, cleanup := setupTestDB(t)
	defer cleanup()

	user, _ := db.EnsureDefaultUser()

	// Initial counts should be 0
	count, _ := db.CountPeople(user.ID)
	if count != 0 {
		t.Errorf("CountPeople() = %d, want 0", count)
	}

	count, _ = db.CountGroups(user.ID)
	if count != 0 {
		t.Errorf("CountGroups() = %d, want 0", count)
	}

	// Create some data
	person := &models.Person{UserID: user.ID, Name: "John"}
	db.CreatePerson(person)

	group := &models.Group{UserID: user.ID, Name: "Friends"}
	db.CreateGroup(group)

	// Check counts
	count, _ = db.CountPeople(user.ID)
	if count != 1 {
		t.Errorf("CountPeople() = %d, want 1", count)
	}

	count, _ = db.CountGroups(user.ID)
	if count != 1 {
		t.Errorf("CountGroups() = %d, want 1", count)
	}
}
