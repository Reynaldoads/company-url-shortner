package models

import (
	"testing"
	"time"

	"github.com/SelecaoGlobocom/reynaldo-silva/server/utils"

	"github.com/stretchr/testify/assert"
)

func TestEntryValidation(t *testing.T) {
	now := time.Now()
	encryptor := utils.NewBase62Encryptor()

	tests := []struct {
		name       string
		id         int64
		longURL    string
		accesses   uint
		lastAccess *time.Time
		wantErr    bool
	}{
		{
			name:       "Valid Entry",
			id:         1,
			longURL:    "https://globo.com/noticias-da-globo",
			accesses:   0,
			lastAccess: &now,
			wantErr:    false,
		},
		{
			name:       "Invalid LongURL",
			id:         4,
			longURL:    "htp:/globoSport.com",
			accesses:   0,
			lastAccess: nil,
			wantErr:    true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			shortKey := encryptor.EncryptID(tt.id)
			
			entry, err := (&Entry{}).NewEntry(tt.id, shortKey, tt.longURL, tt.accesses, tt.lastAccess)

			if tt.wantErr {
				assert.Error(t, err, "Expected error for invalid case: %s", tt.name)
			} else {
				assert.NoError(t, err, "No error should occur for valid case: %s", tt.name)
				assert.NotNil(t, entry, "Entry should not be nil for valid case")
			}
		})
	}
}
