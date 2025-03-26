package repository

import (
	"context"
	"fmt"
	"github.com/SelecaoGlobocom/reynaldo-silva/models"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
	"time"
)

type Entry struct {
	DB *gorm.DB
}

func NewEntry(db *gorm.DB) *Entry {
	return &Entry{
		DB: db,
	}
}

func (e *Entry) CreateEntry(id int64, shortURLKey, longURL string) (*models.Entry, error) {
	entry := models.Entry{
		ID:          id,
		ShortURLKey: shortURLKey,
		LongURL:     longURL,
		Accesses:    0,
		LastAccess:  nil,
		CreatedAt:   time.Now(),
	}

	ctx, cancel := context.WithTimeout(context.Background(), time.Second*10)
	defer cancel()

	if err := e.DB.WithContext(ctx).Create(&entry).Error; err != nil {
		return &models.Entry{}, err
	}
	return &entry, nil
}

func (e *Entry) LookupByShortKey(shortURLKey string) (*models.Entry, error) {
	var entry models.Entry

	ctx, cancel := context.WithTimeout(context.Background(), time.Second*10)
	defer cancel()

	if err := e.DB.WithContext(ctx).First(&entry, "short_url_key = ?", shortURLKey).Error; err != nil {
		return &models.Entry{}, err
	}

	return &entry, nil
}

func (e *Entry) LookupByShortKeyAndUpdateAccess(shortURLKey string) (*models.Entry, error) {
	var entry models.Entry

	ctx, cancel := context.WithTimeout(context.Background(), time.Second*10)
	defer cancel()

	if err := e.DB.WithContext(ctx).Model(&entry).
		Clauses(clause.Returning{}).
		Where("short_url_key = ?", shortURLKey).
		Updates(map[string]interface{}{
			"last_access": time.Now(),
			"accesses":    gorm.Expr("accesses + ?", 1),
		}).Error; err != nil {
		return &models.Entry{}, err
	}

	return &entry, nil
}

func (e *Entry) CountEntries() (int64, error) {
	var count int64

	ctx, cancel := context.WithTimeout(context.Background(), time.Second*10)
	defer cancel()

	err := e.DB.WithContext(ctx).Model(&models.Entry{}).Count(&count).Error

	if err != nil {
		return 0, err
	}

	return count, nil
}

func (e *Entry) DeleteEntry(shortURLKey string) error {
	ctx, cancel := context.WithTimeout(context.Background(), time.Second*10)
	defer cancel()

	result := e.DB.WithContext(ctx).Where("short_url_key = ?", shortURLKey).Delete(&models.Entry{})
	if result.Error != nil {
		return result.Error
	}

	if result.RowsAffected == 0 {
		return fmt.Errorf("entry with shortURLKey %s not found", shortURLKey)
	}

	return nil
}

func (e *Entry) FindMostAccessedURLs() ([]models.Entry, error) {
	var entries []models.Entry
	var maxAccesses int64

	ctx, cancel := context.WithTimeout(context.Background(), time.Second*10)
	defer cancel()

	if err := e.DB.WithContext(ctx).Model(&models.Entry{}).
		Select("MAX(accesses)").Scan(&maxAccesses).Error; err != nil {
		return nil, err
	}

	if err := e.DB.WithContext(ctx).
		Where("accesses = ?", maxAccesses).
		Find(&entries).Error; err != nil {
		return nil, err
	}

	return entries, nil
}
