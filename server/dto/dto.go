package dto

import (
	validation "github.com/go-ozzo/ozzo-validation/v4"
	"github.com/go-ozzo/ozzo-validation/v4/is"
	"time"
)

type CreateEntry struct {
	LongURL string `json:"long_url"`
}

type CreatedEntryResponse struct {
	ID          int64  `json:"id"`
	ShortURLKey string `json:"shortURLKey"`
}

type GetEntry struct {
	ID          int64      `json:"id"`
	ShortURLKey string     `json:"shortURLKey"`
	LongURL     string     `json:"longURL"`
	Accesses    uint       `json:"accesses"`
	LastAccess  *time.Time `json:"lastAccess"`
	CreatedAt   time.Time  `json:"createdAt"`
}

func (req CreateEntry) Validate() error {
	return validation.ValidateStruct(&req,
		validation.Field(&req.LongURL, validation.Required, is.RequestURL),
	)
}
