package services

import (
	"github.com/SelecaoGlobocom/reynaldo-silva/cache"
	"github.com/SelecaoGlobocom/reynaldo-silva/models"
	"github.com/SelecaoGlobocom/reynaldo-silva/repository"
	"github.com/SelecaoGlobocom/reynaldo-silva/utils"

	"time"
)

type Service struct {
	repository  repository.EntryInterface
	IDGenerator utils.IDGenerator
	encryptor   utils.Encryptor
	cache       *cache.Cache
}

func NewService(repository repository.EntryInterface, IDGenerator utils.IDGenerator, encryptor utils.Encryptor, cache *cache.Cache) *Service {
	return &Service{
		repository:  repository,
		IDGenerator: IDGenerator,
		encryptor:   encryptor,
		cache:       cache,
	}
}

func (s *Service) CreateNewEntry(longURL string) (*models.Entry, error) {
	ID := s.IDGenerator.GenerateID()
	shortURLKey := s.encryptor.EncryptID(ID)

	entry, err := s.repository.CreateEntry(ID, shortURLKey, longURL)
	if err != nil {
		return &models.Entry{}, err
	}

	return entry, nil
}

func (s *Service) LookupByShortKey(shortURLKey string) (*models.Entry, error) {
	entry, err := s.repository.LookupByShortKey(shortURLKey)
	if err != nil {
		return &models.Entry{}, err
	}

	return entry, nil
}

func (s *Service) CountEntry() (int64, error) {
	count, err := s.repository.CountEntries()
	if err != nil {
		return 0, err
	}

	return count, nil
}

func (s *Service) DeleteEntry(shortURLKey string) error {
	_, err := s.repository.LookupByShortKey(shortURLKey)
	if err != nil {
		return err
	}

	err = s.repository.DeleteEntry(shortURLKey)
	if err != nil {
		return err
	}
	return nil
}

func (s *Service) LookupByShortKeyAndUpdateAccess(shortURLKey string) (*models.Entry, error) {
	entry, err := s.repository.LookupByShortKeyAndUpdateAccess(shortURLKey)
	if err != nil {
		return &models.Entry{}, err
	}

	return entry, nil
}

func (s *Service) MostAccessedURLs() ([]models.Entry, error) {
	entries, err := s.cache.GetMostAccessedURLs()
	if err != nil {
		return nil, err
	}

	if entries == nil {
		entries, err = s.repository.FindMostAccessedURLs()
		if err != nil {
			return nil, err
		}

		_ = s.cache.SetMostAccessedURLs(entries, time.Minute)
	}

	return entries, nil
}
