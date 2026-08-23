package repository

import (
	"errors"
	"gorm.io/gorm"
	"testing"
)

func TestReleaseRepositoryErrorKeepsDatabaseClass(t *testing.T) {
	err := wrapReleasePersistenceError(gorm.ErrRecordNotFound)
	if !errors.Is(err, gorm.ErrRecordNotFound) {
		t.Fatalf("repository error lost database classification: %v", err)
	}
}
