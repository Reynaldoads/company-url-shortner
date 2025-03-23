package repository

import "github.com/SelecaoGlobocom/reynaldo-silva/server/models"

type EntryInterface interface {
	CreateEntry(string, string) (*models.Entry, error)
	LookupByShortKey(string) (*models.Entry, error)
	LookupByShortKeyAndUpdateAccess(string) (*models.Entry, error)
	CountEntries() (int, error)
	DeleteEntry(int64) error
}
