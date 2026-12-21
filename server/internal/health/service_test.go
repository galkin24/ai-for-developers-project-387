package health

import (
	"context"
	"testing"

	healthv1 "github.com/galkin24/ai-for-developers-project-386/server/gen/health/v1"
)

func TestGetHealth(t *testing.T) {
	resp, err := New().GetHealth(context.Background(), &healthv1.GetHealthRequest{})
	if err != nil {
		t.Fatalf("GetHealth() error = %v", err)
	}
	if resp.GetStatus() != "ok" {
		t.Fatalf("GetHealth() status = %q, want %q", resp.GetStatus(), "ok")
	}
}
