package services

import (
	"github.com/SelecaoGlobocom/reynaldo-silva/cache"
	"github.com/SelecaoGlobocom/reynaldo-silva/models"
	"github.com/SelecaoGlobocom/reynaldo-silva/repository"
	"github.com/SelecaoGlobocom/reynaldo-silva/utils"
	"github.com/rs/zerolog/log"

	"time"
)

type Service struct {
	repository     repository.EntryInterface
	IDGenerator    utils.IDGenerator
	encryptor      utils.Encryptor
	cache          *cache.Cache
	cacheThreshold uint
	cacheTTL       time.Duration
}

func NewService(repository repository.EntryInterface, IDGenerator utils.IDGenerator, encryptor utils.Encryptor, cache *cache.Cache, cacheThreshold uint,
	cacheTTL time.Duration) *Service {
	return &Service{
		repository:     repository,
		IDGenerator:    IDGenerator,
		encryptor:      encryptor,
		cache:          cache,
		cacheThreshold: cacheThreshold,
		cacheTTL:       cacheTTL,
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

func (s *Service) GetRedirectURLFromCache(shortKey string) (string, error) {
	return s.cache.GetRedirectURL(shortKey)
}

func (s *Service) CacheRedirectURL(entry *models.Entry) error {
	if entry.Accesses < s.cacheThreshold {
		return nil
	}

	log.Info().
		Str("short_key", entry.ShortURLKey).
		Uint("accesses", entry.Accesses).
		Msg("Redirect entry added to cache")

	return s.cache.SetRedirectURL(entry.ShortURLKey, entry.LongURL, s.cacheTTL)
}

func (s *Service) UpdateAccessByShortKey(shortURLKey string) error {
	return s.repository.UpdateAccessByShortKey(shortURLKey)
}
