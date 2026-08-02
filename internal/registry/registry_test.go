package registry

import "testing"

func TestUserPositionCaseInsensitive(t *testing.T) {
	r := New()
	r.RecordUserPosition("UserA", 40.5, -105.1)
	pos, ok := r.UserPosition("usera")
	if !ok {
		t.Fatal("expected position")
	}
	if pos.Latitude != 40.5 || pos.Longitude != -105.1 {
		t.Fatalf("got %v %v", pos.Latitude, pos.Longitude)
	}
	r.RecordUserPosition("USERA", 41.0, -106.0)
	pos, ok = r.UserPosition("UserA")
	if !ok || pos.Latitude != 41.0 {
		t.Fatalf("update failed: %v", pos)
	}
}

func TestUserPositionInvalidSkipped(t *testing.T) {
	r := New()
	r.RecordUserPosition("user", 0, 0)
	if _, ok := r.UserPosition("user"); ok {
		t.Fatal("0,0 should not be stored")
	}
}
