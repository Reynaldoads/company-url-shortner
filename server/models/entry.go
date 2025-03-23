package models

import (
	"time"

	validation "github.com/go-ozzo/ozzo-validation/v4"
	"github.com/go-ozzo/ozzo-validation/v4/is"
)														
type Entry struct {
	ID          int64      `gorm:"column:id;primaryKey"`
	ShortURLKey string     `gorm:"column:short_url_key"`
	LongURL     string     `gorm:"column:long_url"`
	Accesses    uint       `gorm:"column:accesses"`
	LastAccess  *time.Time `gorm:"column:last_access;type:timestamptz"`
	CreatedAt   time.Time  `gorm:"column:created_at;type:timestamptz"`
}

func (s *Entry) GetTableName() string {
	return "shortener.entry" 
}

func (e *Entry) Validate() error {
	return validation.ValidateStruct(e,
		validation.Field(&e.ShortURLKey, validation.Required), 
		validation.Field(&e.LongURL, validation.Required, is.URL),                      
		validation.Field(&e.Accesses, validation.Min(0)),                               
	)
}

func (e *Entry) NewEntry(id int64, shortURLKey string, longURL string, accesses uint, lastAccess *time.Time) (*Entry, error) {

	entry := &Entry{
		ID:          id, 
		ShortURLKey: shortURLKey,
		LongURL:     longURL,
		Accesses:    accesses,
		LastAccess:  lastAccess,
		CreatedAt:   time.Now(),
	}

	if err := entry.Validate(); err != nil {
		return nil, err
	}

	return entry, nil
}