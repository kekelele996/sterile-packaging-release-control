package service

import (
	"errors"
	"gorm.io/gorm"
	"testing"
)

func TestReleaseServiceErrorKeepsDatabaseClass(t *testing.T) {
	err := wrapReleaseDecisionError(gorm.ErrRecordNotFound)
	if !errors.Is(err, gorm.ErrRecordNotFound) {
		t.Fatalf("service error lost database classification: %v", err)
	}
}
