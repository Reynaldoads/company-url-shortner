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

	expectedID := int64(123)
	expectedShortKey := "123bq82"
	expectedURL := "https://vinhos.com"

	mockIDGen.On("GenerateID").Return(expectedID)
	mockEncryptor.On("EncryptID", expectedID).Return(expectedShortKey)
	mockRepo.On("CreateEntry", expectedID, expectedShortKey, expectedURL).Return(&models.Entry{
		ID:          expectedID,
		ShortURLKey: expectedShortKey,
		LongURL:     expectedURL,
	}, nil)

	service := NewService(
		mockRepo,
		mockIDGen,
		mockEncryptor,
		nil,
		10,
		24*time.Hour,
	)

	entry, err := service.CreateNewEntry(expectedURL)

	assert.NoError(t, err)
	assert.NotNil(t, entry)
	assert.Equal(t, expectedID, entry.ID)
	assert.Equal(t, expectedShortKey, entry.ShortURLKey)
	assert.Equal(t, expectedURL, entry.LongURL)

	mockIDGen.AssertExpectations(t)
	mockEncryptor.AssertExpectations(t)
	mockRepo.AssertExpectations(t)
}

func TestLookupByShortKey(t *testing.T) {
	mockRepo := new(repository.MockRepository)
	service := NewService(
		mockRepo,
		nil,
		nil,
		nil,
		10,
		24*time.Hour,
	)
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
	service := NewService(
		mockRepo,
		nil,
		nil,
		nil,
		10,
		24*time.Hour,
	)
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
	service := NewService(
		mockRepo,
		nil,
		nil,
		nil,
		10,
		24*time.Hour,
	)
	mockRepo.On("CountEntries").Return(int64(10), nil)

	count, err := service.CountEntry()

	assert.NoError(t, err)
	assert.Equal(t, int64(10), count)
}

func TestDeleteEntry(t *testing.T) {
	mockRepo := new(repository.MockRepository)
	service := NewService(
		mockRepo,
		nil,
		nil,
		nil,
		10,
		24*time.Hour,
	)

	mockRepo.On("LookupByShortKey", "xyz789").Return(&models.Entry{}, nil)
	mockRepo.On("DeleteEntry", "xyz789").Return(nil)

	err := service.DeleteEntry("xyz789")

	assert.NoError(t, err)
}
