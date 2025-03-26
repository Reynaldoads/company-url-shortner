package repository

import "github.com/SelecaoGlobocom/reynaldo-silva/models"

type EntryInterface interface {
	CreateEntry(int64, string, string) (*models.Entry, error)
	LookupByShortKey(string) (*models.Entry, error)
	LookupByShortKeyAndUpdateAccess(string) (*models.Entry, error)
	CountEntries() (int64, error)
	DeleteEntry(string) error
	FindMostAccessedURLs() ([]models.Entry, error)
}
