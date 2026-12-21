package owner_test

import (
	"errors"
	"testing"

	"github.com/galkin24/ai-for-developers-project-386/server/internal/owner"
)

func TestNewServiceRejectsEmptyName(t *testing.T) {
	_, err := owner.NewService(owner.Owner{Name: "  "})

	if !errors.Is(err, owner.ErrEmptyName) {
		t.Fatalf("NewService() error = %v, want ErrEmptyName", err)
	}
}

func TestSeedIsValid(t *testing.T) {
	if _, err := owner.NewService(owner.Seed); err != nil {
		t.Fatalf("NewService(Seed) error = %v", err)
	}
}
