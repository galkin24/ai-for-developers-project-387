package owner_test

import (
	"context"
	"errors"
	"slices"
	"strings"
	"testing"

	"google.golang.org/genproto/googleapis/rpc/errdetails"
	"google.golang.org/grpc/status"

	calendarv1 "github.com/galkin24/ai-for-developers-project-386/server/gen/calendar/v1"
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

func TestUpdateOwnerBoundaries(t *testing.T) {
	longName := strings.Repeat("я", 101)
	longBio := strings.Repeat("я", 501)
	tests := []struct {
		name       string
		patch      *calendarv1.OwnerPatch
		wantFields []string
	}{
		{"пустое имя", &calendarv1.OwnerPatch{Name: strPtr("")}, []string{"name"}},
		{"имя из пробелов", &calendarv1.OwnerPatch{Name: strPtr("   ")}, []string{"name"}},
		{"имя длиннее 100", &calendarv1.OwnerPatch{Name: strPtr(longName)}, []string{"name"}},
		{"описание длиннее 500", &calendarv1.OwnerPatch{Bio: strPtr(longBio)}, []string{"bio"}},
		{
			"оба поля сразу",
			&calendarv1.OwnerPatch{Name: strPtr(" "), Bio: strPtr(longBio)},
			[]string{"name", "bio"},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			svc, err := owner.NewService(owner.Seed)
			if err != nil {
				t.Fatal(err)
			}
			_, err = svc.UpdateOwner(context.Background(), &calendarv1.UpdateOwnerRequest{Patch: tt.patch})
			if err == nil {
				t.Fatal("UpdateOwner: want validation error")
			}
			apiErr := apiErrorFields(t, err)
			for _, want := range tt.wantFields {
				if !slices.Contains(apiErr, want) {
					t.Errorf("fields = %v, want поле %s", apiErr, want)
				}
			}
			got, err := svc.GetOwner(context.Background(), &calendarv1.GetOwnerRequest{})
			if err != nil {
				t.Fatal(err)
			}
			if got.Owner.Name != owner.Seed.Name || got.Owner.GetBio() != owner.Seed.Bio {
				t.Errorf("профиль изменился после ошибки: %+v", got.Owner)
			}
		})
	}
}

func TestUpdateOwnerValid(t *testing.T) {
	svc, err := owner.NewService(owner.Seed)
	if err != nil {
		t.Fatal(err)
	}

	name100 := strings.Repeat("я", 100)
	bio500 := strings.Repeat("я", 500)

	resp, err := svc.UpdateOwner(context.Background(), &calendarv1.UpdateOwnerRequest{
		Patch: &calendarv1.OwnerPatch{Name: strPtr("  " + name100 + " "), Bio: strPtr(bio500)},
	})
	if err != nil {
		t.Fatalf("UpdateOwner: %v", err)
	}
	if resp.Owner.Name != name100 || resp.Owner.GetBio() != bio500 {
		t.Errorf("owner = %+v, want обрезанное имя и описание", resp.Owner)
	}

	// Пустое описание очищает bio; имя не передано — остаётся прежним.
	resp, err = svc.UpdateOwner(context.Background(), &calendarv1.UpdateOwnerRequest{
		Patch: &calendarv1.OwnerPatch{Bio: strPtr("")},
	})
	if err != nil {
		t.Fatalf("UpdateOwner(clear bio): %v", err)
	}
	if resp.Owner.Name != name100 || resp.Owner.Bio != nil {
		t.Errorf("owner = %+v, want имя без bio", resp.Owner)
	}
}

func TestUpdateOwnerEmptyPatchKeepsProfile(t *testing.T) {
	svc, err := owner.NewService(owner.Seed)
	if err != nil {
		t.Fatal(err)
	}
	resp, err := svc.UpdateOwner(context.Background(), &calendarv1.UpdateOwnerRequest{Patch: &calendarv1.OwnerPatch{}})
	if err != nil {
		t.Fatalf("UpdateOwner: %v", err)
	}
	if resp.Owner.Name != owner.Seed.Name || resp.Owner.GetBio() != owner.Seed.Bio {
		t.Errorf("owner = %+v, want начальный профиль", resp.Owner)
	}
}

func apiErrorFields(t *testing.T, err error) []string {
	t.Helper()
	var fields []string
	for _, detail := range status.Convert(err).Details() {
		badRequest, ok := detail.(*errdetails.BadRequest)
		if !ok {
			continue
		}
		for _, violation := range badRequest.GetFieldViolations() {
			fields = append(fields, violation.GetField())
		}
	}
	if len(fields) == 0 {
		t.Fatalf("ошибка %v без fields", err)
	}
	return fields
}

func strPtr(s string) *string { return &s }
