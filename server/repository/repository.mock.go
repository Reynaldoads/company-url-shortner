package repository

import (
	"github.com/SelecaoGlobocom/reynaldo-silva/models"
	"github.com/stretchr/testify/mock"
)

type MockRepository struct {
	mock.Mock
}

func (m *MockRepository) CreateEntry(id int64, shortURLKey, longURL string) (*models.Entry, error) {
	args := m.Called(id, shortURLKey, longURL)
	return args.Get(0).(*models.Entry), args.Error(1)
}

func (m *MockRepository) LookupByShortKey(shortURLKey string) (*models.Entry, error) {
	args := m.Called(shortURLKey)
	return args.Get(0).(*models.Entry), args.Error(1)
}

func (m *MockRepository) LookupByShortKeyAndUpdateAccess(shortURLKey string) (*models.Entry, error) {
	args := m.Called(shortURLKey)
	return args.Get(0).(*models.Entry), args.Error(1)
}

func (m *MockRepository) CountEntries() (int64, error) {
	args := m.Called()
	return args.Get(0).(int64), args.Error(1)
}

func (m *MockRepository) DeleteEntry(shortURLKey string) error {
	args := m.Called(shortURLKey)
	return args.Error(0)
}

func (m *MockRepository) FindMostAccessedURLs() ([]models.Entry, error) {
	args := m.Called()
	return args.Get(0).([]models.Entry), args.Error(1)
}
