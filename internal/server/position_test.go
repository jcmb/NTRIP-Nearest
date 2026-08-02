package server

import (
	"strings"
	"testing"

	"github.com/gkirk/NTRIP-Nearest/internal/config"
	"github.com/gkirk/NTRIP-Nearest/internal/registry"
)

func TestVirtualNearestSTRLineUsesUserPosition(t *testing.T) {
	reg := registry.New()
	reg.RecordUserPosition("rover1", 40.1234, -105.5678)
	s := &Server{
		cfg: config.Default(),
		reg: reg,
	}
	line := s.virtualNearestSTRLine("Rover1")
	if !strings.Contains(line, "40.12") || !strings.Contains(line, "-105.57") {
		t.Fatalf("expected user position in STR: %s", line)
	}
}
