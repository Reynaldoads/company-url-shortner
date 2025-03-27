package repository

import (
	"github.com/SelecaoGlobocom/reynaldo-silva/models"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
	"testing"

	"github.com/stretchr/testify/assert"
)

func setupTestDB(t *testing.T) *gorm.DB {
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	assert.NoError(t, err, "Failed to connect to test database")

	err = db.AutoMigrate(&models.Entry{})
	assert.NoError(t, err, "Failed to migrate test database")

	return db
}

func TestCreateEntry(t *testing.T) {
	db := setupTestDB(t)
	repo := NewEntry(db)

	id := int64(1)
	shortKey := "abc123"
	longURL := "https://globo.com"

	entry, err := repo.CreateEntry(id, shortKey, longURL)

	assert.NoError(t, err, "Error should not occur during entry creation")
	assert.NotNil(t, entry, "Entry should not be nil")
	assert.Equal(t, id, entry.ID, "ID should match")
	assert.Equal(t, shortKey, entry.ShortURLKey, "ShortURLKey should match")
	assert.Equal(t, longURL, entry.LongURL, "LongURL should match")
}

func TestLookupByShortKey(t *testing.T) {
	db := setupTestDB(t)
	repo := NewEntry(db)

	id := int64(2)
	shortKey := "xyz789"
	longURL := "https://bemobi.com"

	_, err := repo.CreateEntry(id, shortKey, longURL)
	assert.NoError(t, err, "Entry creation should not fail")

	entry, err := repo.LookupByShortKey(shortKey)

	assert.NoError(t, err, "Lookup should not return error")
	assert.NotNil(t, entry, "Entry should not be nil")
	assert.Equal(t, longURL, entry.LongURL, "LongURL should match the original")
}

func TestLookupByShortKeyAndUpdateAccess(t *testing.T) {
	db := setupTestDB(t)
	repo := NewEntry(db)

	id := int64(3)
	shortKey := "abn29ck"
	longURL := "https://google.com"

	_, err := repo.CreateEntry(id, shortKey, longURL)
	assert.NoError(t, err, "Entry creation should not fail")

	entry, err := repo.LookupByShortKeyAndUpdateAccess(shortKey)

	assert.NoError(t, err, "Update should not return error")
	assert.NotNil(t, entry, "Entry should not be nil")
}

func TestCountEntries(t *testing.T) {
	db := setupTestDB(t)
	repo := NewEntry(db)

	_, _ = repo.CreateEntry(1, "abc", "https://example.com")
	_, _ = repo.CreateEntry(2, "xyz", "https://globo.com")

	count, err := repo.CountEntries()
	assert.NoError(t, err, "Count should not return an error")
	assert.Equal(t, int64(2), count, "Expected 2 entries in database")
}

func TestDeleteEntry(t *testing.T) {
	db := setupTestDB(t)
	repo := NewEntry(db)

	id := int64(4)
	shortKey := "123xyz12"
	longURL := "https://github.com"

	_, err := repo.CreateEntry(id, shortKey, longURL)
	assert.NoError(t, err, "Entry creation should not fail")

	err = repo.DeleteEntry(shortKey)
	assert.NoError(t, err, "Delete should not return an error")

	_, err = repo.LookupByShortKey(shortKey)
	assert.Error(t, err, "Entry should no longer exist")
}

func TestUpdateAccessByShortKey(t *testing.T) {
	db := setupTestDB(t)
	repo := NewEntry(db)

	_, err := repo.CreateEntry(5, "3124ub9", "https://uol.com.br")
	assert.NoError(t, err)

	err = repo.UpdateAccessByShortKey("3124ub9")
	assert.NoError(t, err)

	entry, err := repo.LookupByShortKey("3124ub9")
	assert.NoError(t, err)
	assert.NotNil(t, entry.LastAccess)
	assert.Equal(t, uint(1), entry.Accesses)
}
