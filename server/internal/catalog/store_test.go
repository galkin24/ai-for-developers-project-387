package catalog_test

import (
	"errors"
	"testing"

	"github.com/galkin24/ai-for-developers-project-386/server/internal/catalog"
)

func TestNewStoreRejectsDuplicateSlug(t *testing.T) {
	_, err := catalog.NewStore([]catalog.MeetingType{
		{ID: "11111111-1111-4111-8111-111111111111", Slug: "konsultaciya", Name: "Консультация", DurationMinutes: 30},
		{ID: "22222222-2222-4222-8222-222222222222", Slug: "konsultaciya", Name: "Ещё консультация", DurationMinutes: 60},
	})

	if !errors.Is(err, catalog.ErrDuplicateSlug) {
		t.Fatalf("NewStore() error = %v, want ErrDuplicateSlug", err)
	}
}

func TestNewStoreRejectsInvalidSlug(t *testing.T) {
	_, err := catalog.NewStore([]catalog.MeetingType{
		{ID: "11111111-1111-4111-8111-111111111111", Slug: "Консультация", Name: "Консультация", DurationMinutes: 30},
	})

	if !errors.Is(err, catalog.ErrInvalidSlug) {
		t.Fatalf("NewStore() error = %v, want ErrInvalidSlug", err)
	}
}

func TestSeedStore(t *testing.T) {
	store, err := catalog.SeedStore()
	if err != nil {
		t.Fatalf("SeedStore() error = %v", err)
	}
	if len(store.MeetingTypes()) == 0 {
		t.Fatal("SeedStore() каталог пуст, нужны начальные типы встреч")
	}
}
