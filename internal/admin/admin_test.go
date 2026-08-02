package admin

import (
	"testing"
	"time"
)

func TestFormatConnectedDuration(t *testing.T) {
	if got := formatConnectedDuration(45 * time.Second); got != "45s" {
		t.Fatalf("got %q", got)
	}
	if got := formatConnectedDuration(2*time.Minute + 5*time.Second); got != "2m 5s" {
		t.Fatalf("got %q", got)
	}
	if got := formatConnectedDuration(1*time.Hour + 2*time.Minute + 3*time.Second); got != "1h 2m 3s" {
		t.Fatalf("got %q", got)
	}
}
