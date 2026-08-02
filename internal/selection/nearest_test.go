package selection

import (
	"testing"

	ntrip "github.com/peinser/go-ntrip"
)

func TestSelectNearestFormatPriority(t *testing.T) {
	streams := []ntrip.StreamEntry{
		{Mountpoint: "RTCM3", Format: "RTCM 3", Latitude: 40.0, Longitude: -105.0},
		{Mountpoint: "CMRX", Format: "CMRx", Latitude: 40.0, Longitude: -105.0},
	}
	entry, _, ok := SelectNearest(streams, 40.001, -105.001)
	if !ok {
		t.Fatal("expected selection")
	}
	if entry.Mountpoint != "CMRX" {
		t.Fatalf("got %s", entry.Mountpoint)
	}
}

func TestSelectNearestDistance(t *testing.T) {
	streams := []ntrip.StreamEntry{
		{Mountpoint: "FAR", Format: "RTCM 3", Latitude: 50.0, Longitude: -105.0},
		{Mountpoint: "NEAR", Format: "RTCM 3", Latitude: 40.0, Longitude: -105.0},
	}
	entry, _, ok := SelectNearest(streams, 40.001, -105.001)
	if !ok || entry.Mountpoint != "NEAR" {
		t.Fatalf("got %s", entry.Mountpoint)
	}
}
