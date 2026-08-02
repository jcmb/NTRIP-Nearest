package server

import (
	"strings"
	"testing"

	"github.com/gkirk/NTRIP-Nearest/internal/config"
	"github.com/gkirk/NTRIP-Nearest/internal/registry"
	"github.com/gkirk/NTRIP-Nearest/internal/upstream"
)

func TestSourcetablePositionUserRequiresAuth(t *testing.T) {
	reg := registry.New()
	reg.RecordUserPosition("victim", 40.5, -105.1)
	s := &Server{cfg: config.Default(), reg: reg}

	body := []byte("STR;BASE1;Base;CMRx;;2;GPS;;USA;40;-105;0;0;;;B;N;500;none\r\nENDSOURCETABLE\r\n")
	badCred := upstream.Credentials{Username: "victim", Password: "wrong"}
	rejectedBody := []byte("ENDSOURCETABLE\r\n")

	if user := s.sourcetablePositionUser(rejectedBody, badCred); user != "" {
		t.Fatalf("rejected cred should not expose username: %q", user)
	}
	line := s.virtualNearestSTRLine(s.sourcetablePositionUser(rejectedBody, badCred))
	if strings.Contains(line, "40.50") {
		t.Fatalf("position leaked in STR: %s", line)
	}

	goodCred := upstream.Credentials{Username: "victim", Password: "pass"}
	if user := s.sourcetablePositionUser(body, goodCred); user != "victim" {
		t.Fatalf("authorized cred should return username: %q", user)
	}
	line = s.virtualNearestSTRLine(s.sourcetablePositionUser(body, goodCred))
	if !strings.Contains(line, "40.50") {
		t.Fatalf("expected position in STR: %s", line)
	}
}
