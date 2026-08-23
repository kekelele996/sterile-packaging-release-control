package handler

import (
	"errors"
	"gorm.io/gorm"
	"testing"
)

func TestReleaseHandlerErrorKeepsDatabaseClass(t *testing.T) {
	err := wrapReleaseRequestError(gorm.ErrRecordNotFound)
	if !errors.Is(err, gorm.ErrRecordNotFound) {
		t.Fatalf("handler error lost database classification: %v", err)
	}
}
