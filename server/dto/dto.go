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
	ShortURLKey string `json:"short_url_key"`
}

type CountResponse struct {
	Count int64 `json:"count"`
}

type GetEntry struct {
	ID          int64      `json:"id"`
	ShortURLKey string     `json:"short_url_key"`
	LongURL     string     `json:"long_url"`
	Accesses    uint       `json:"accesses"`
	LastAccess  *time.Time `json:"last_access"`
	CreatedAt   time.Time  `json:"created_at"`
}

func (req CreateEntry) Validate() error {
	return validation.ValidateStruct(&req,
		validation.Field(&req.LongURL, validation.Required, is.RequestURL),
	)
}
