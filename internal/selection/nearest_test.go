package selection

import (
	"testing"

	ntrip "github.com/peinser/go-ntrip"
)

func TestIsTrimbleSerialID(t *testing.T) {
	if !isTrimbleSerialID("5346K47153") {
		t.Fatal("expected valid serial")
	}
	if isTrimbleSerialID("5346K4715") {
		t.Fatal("too short")
	}
	if isTrimbleSerialID("5346K471531") {
		t.Fatal("too long")
	}
	if isTrimbleSerialID("BASE1") {
		t.Fatal("non-serial should not match")
	}
	if isTrimbleSerialID("5346K4715O") {
		t.Fatal("letter in digit section")
	}
}

func TestSelectNearestFormatPriority(t *testing.T) {
	streams := []ntrip.StreamEntry{
		{Mountpoint: "RTCM3", Format: "RTCM 3", Latitude: 40.0, Longitude: -105.0},
		{Mountpoint: "CMRX", Format: "CMRx", Latitude: 40.0, Longitude: -105.0},
	}
	entry, _, ok := SelectNearest(streams, 40.001, -105.001, "")
	if !ok {
		t.Fatal("expected selection")
	}
	if entry.Mountpoint != "CMRX" {
		t.Fatalf("got %s", entry.Mountpoint)
	}
}

func TestSelectNearestDistance(t *testing.T) {
	streams := []ntrip.StreamEntry{
		{Mountpoint: "FAR", Identifier: "FAR", Format: "RTCM 3", Latitude: 50.0, Longitude: -105.0},
		{Mountpoint: "NEAR", Identifier: "NEAR", Format: "RTCM 3", Latitude: 40.0, Longitude: -105.0},
	}
	entry, _, ok := SelectNearest(streams, 40.001, -105.001, "")
	if !ok || entry.Mountpoint != "NEAR" {
		t.Fatalf("got %s", entry.Mountpoint)
	}
}

func TestSelectNearestSkipsTrimbleSerialInUsername(t *testing.T) {
	streams := []ntrip.StreamEntry{
		{Mountpoint: "MP1", Identifier: "5346K47153", Format: "RTCM 3", Latitude: 40.0, Longitude: -105.0},
		{Mountpoint: "MP2", Identifier: "1234A56789", Format: "RTCM 3", Latitude: 41.0, Longitude: -105.0},
	}
	entry, _, ok := SelectNearest(streams, 40.001, -105.001, "rover_5346K47153")
	if !ok || entry.Mountpoint != "MP2" {
		t.Fatalf("got %s", entry.Mountpoint)
	}
}

func TestSelectNearestSkipsTrimbleSerialCaseInsensitive(t *testing.T) {
	streams := []ntrip.StreamEntry{
		{Mountpoint: "MP1", Identifier: "5346K47153", Format: "RTCM 3", Latitude: 40.0, Longitude: -105.0},
		{Mountpoint: "MP2", Identifier: "1234A56789", Format: "RTCM 3", Latitude: 41.0, Longitude: -105.0},
	}
	entry, _, ok := SelectNearest(streams, 40.001, -105.001, "user_5346k47153_site")
	if !ok || entry.Mountpoint != "MP2" {
		t.Fatalf("got %s", entry.Mountpoint)
	}
}

func TestSelectNearestDoesNotSkipNonTrimbleIDInUsername(t *testing.T) {
	streams := []ntrip.StreamEntry{
		{Mountpoint: "BASE1", Identifier: "BASE1", Format: "RTCM 3", Latitude: 40.0, Longitude: -105.0},
		{Mountpoint: "BASE2", Identifier: "BASE2", Format: "RTCM 3", Latitude: 41.0, Longitude: -105.0},
	}
	entry, _, ok := SelectNearest(streams, 40.001, -105.001, "rover_BASE1")
	if !ok || entry.Mountpoint != "BASE1" {
		t.Fatalf("got %s", entry.Mountpoint)
	}
}
