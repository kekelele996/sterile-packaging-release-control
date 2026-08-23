package middleware

import (
	"errors"
	"gorm.io/gorm"
	"testing"
)

func TestReleaseMiddlewareErrorKeepsDatabaseClass(t *testing.T) {
	err := wrapRequestFailure(gorm.ErrRecordNotFound)
	if !errors.Is(err, gorm.ErrRecordNotFound) {
		t.Fatalf("middleware error lost database classification: %v", err)
	}
}
