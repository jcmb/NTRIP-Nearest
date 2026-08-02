package nmea

import (
	"math"
	"testing"
)

func TestParseGGA(t *testing.T) {
	pos, err := ParseGGA("$GPGGA,123519,4807.038,N,01131.000,E,1,08,0.9,545.4,M,46.9,M,,*47")
	if err != nil {
		t.Fatal(err)
	}
	if math.Abs(pos.Latitude-48.1173) > 0.001 {
		t.Fatalf("lat got %v", pos.Latitude)
	}
	if math.Abs(pos.Longitude-11.5167) > 0.001 {
		t.Fatalf("lon got %v", pos.Longitude)
	}
}

func TestIsGGA(t *testing.T) {
	if !IsGGA("$GNGGA,123519,4807.038,N,01131.000,E,1,08,0.9,545.4,M,46.9,M,,*XX") {
		t.Fatal("expected GGA")
	}
	if IsGGA("$GPRMC,...") {
		t.Fatal("not GGA")
	}
}
