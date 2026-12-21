package catalog_test

import (
	"strings"
	"testing"

	"github.com/galkin24/ai-for-developers-project-386/server/internal/catalog"
)

func TestValidateSlug(t *testing.T) {
	tests := []struct {
		slug  string
		valid bool
	}{
		{"konsultaciya", true},
		{"razbor-proekta", true},
		{"call-15", true},
		{"abc", true},
		{strings.Repeat("a", 64), true},
		{"ab", false},
		{strings.Repeat("a", 65), false},
		{"", false},
		{"Konsultaciya", false},
		{"консультация", false},
		{"razbor_proekta", false},
		{"razbor proekta", false},
		{"-razbor", false},
		{"razbor-", false},
		{"razbor--proekta", false},
	}

	for _, tt := range tests {
		t.Run(tt.slug, func(t *testing.T) {
			err := catalog.ValidateSlug(tt.slug)
			if tt.valid && err != nil {
				t.Fatalf("ValidateSlug(%q) = %v, want nil", tt.slug, err)
			}
			if !tt.valid && err == nil {
				t.Fatalf("ValidateSlug(%q) = nil, want error", tt.slug)
			}
		})
	}
}
