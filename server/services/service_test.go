package services

import (
	"testing"
	"time"

	"github.com/SelecaoGlobocom/reynaldo-silva/models"
	"github.com/SelecaoGlobocom/reynaldo-silva/repository"
	"github.com/SelecaoGlobocom/reynaldo-silva/utils"
	"github.com/stretchr/testify/assert"
)

func TestCreateNewEntry(t *testing.T) {
	mockRepo := new(repository.MockRepository)
	mockIDGen := new(utils.MockIDGenerator)
	mockEncryptor := new(utils.MockEncryptor)

	service := NewService(mockRepo, mockIDGen, mockEncryptor, nil)

	mockIDGen.On("GenerateID").Return(int64(123456))
	mockEncryptor.On("EncryptID", int64(123456)).Return("xyz789")

	expectedEntry := &models.Entry{
		ID:          123456,
		ShortURLKey: "xyz789",
		LongURL:     "https://globo.com",
		Accesses:    0,
		LastAccess:  nil,
		CreatedAt:   time.Now(),
	}

	mockRepo.On("CreateEntry", int64(123456), "xyz789", "https://globo.com").Return(expectedEntry, nil)

	entry, err := service.CreateNewEntry("https://globo.com")

	assert.NoError(t, err)
	assert.NotNil(t, entry)
	assert.Equal(t, "xyz789", entry.ShortURLKey)
}

func TestLookupByShortKey(t *testing.T) {
	mockRepo := new(repository.MockRepository)
	service := NewService(mockRepo, nil, nil, nil)

	expectedEntry := &models.Entry{
		ID:          123456,
		ShortURLKey: "xyz789",
		LongURL:     "https://globo.com",
		Accesses:    0,
		LastAccess:  nil,
		CreatedAt:   time.Now(),
	}

	mockRepo.On("LookupByShortKey", "xyz789").Return(expectedEntry, nil)

	entry, err := service.LookupByShortKey("xyz789")

	assert.NoError(t, err)
	assert.NotNil(t, entry)
	assert.Equal(t, "https://globo.com", entry.LongURL)
}

func TestLookupByShortKeyAndUpdateAccess(t *testing.T) {
	mockRepo := new(repository.MockRepository)
	service := NewService(mockRepo, nil, nil, nil)

	expectedEntry := &models.Entry{
		ID:          123456,
		ShortURLKey: "xyz789",
		LongURL:     "https://globo.com",
		Accesses:    5,
		LastAccess:  nil,
		CreatedAt:   time.Now(),
	}

	mockRepo.On("LookupByShortKeyAndUpdateAccess", "xyz789").Return(expectedEntry, nil)

	entry, err := service.LookupByShortKeyAndUpdateAccess("xyz789")

	assert.NoError(t, err)
	assert.NotNil(t, entry)
	assert.Equal(t, uint(5), entry.Accesses)
}

func TestCountEntry(t *testing.T) {
	mockRepo := new(repository.MockRepository)
	service := NewService(mockRepo, nil, nil, nil)

	mockRepo.On("CountEntries").Return(int64(10), nil)

	count, err := service.CountEntry()

	assert.NoError(t, err)
	assert.Equal(t, int64(10), count)
}

func TestDeleteEntry(t *testing.T) {
	mockRepo := new(repository.MockRepository)
	service := NewService(mockRepo, nil, nil, nil)

	mockRepo.On("LookupByShortKey", "xyz789").Return(&models.Entry{}, nil)
	mockRepo.On("DeleteEntry", "xyz789").Return(nil)

	err := service.DeleteEntry("xyz789")

	assert.NoError(t, err)
}
