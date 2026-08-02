package nmea

import (
	"fmt"
	"math"
	"strconv"
	"strings"
)

// Position holds decimal-degree latitude and longitude parsed from GGA.
type Position struct {
	Latitude  float64
	Longitude float64
	Sentence  string
}

// ParseGGA extracts latitude and longitude from a GGA NMEA sentence.
func ParseGGA(sentence string) (Position, error) {
	sentence = strings.TrimSpace(sentence)
	if !strings.HasPrefix(sentence, "$") {
		return Position{}, fmt.Errorf("not a NMEA sentence")
	}
	star := strings.LastIndex(sentence, "*")
	if star < 0 {
		return Position{}, fmt.Errorf("missing checksum")
	}
	body := sentence[1:star]
	parts := strings.Split(body, ",")
	if len(parts) < 6 || len(parts[0]) < 5 || parts[0][2:5] != "GGA" {
		return Position{}, fmt.Errorf("not a GGA sentence")
	}
	lat, err := parseCoord(parts[2], parts[3])
	if err != nil {
		return Position{}, fmt.Errorf("latitude: %w", err)
	}
	lon, err := parseCoord(parts[4], parts[5])
	if err != nil {
		return Position{}, fmt.Errorf("longitude: %w", err)
	}
	return Position{Latitude: lat, Longitude: lon, Sentence: sentence}, nil
}

func parseCoord(value, hemi string) (float64, error) {
	if value == "" {
		return math.NaN(), fmt.Errorf("empty coordinate")
	}
	dot := strings.Index(value, ".")
	if dot < 2 {
		return math.NaN(), fmt.Errorf("invalid coordinate %q", value)
	}
	degDigits := dot - 2
	deg, err := strconv.ParseFloat(value[:degDigits], 64)
	if err != nil {
		return math.NaN(), err
	}
	min, err := strconv.ParseFloat(value[degDigits:], 64)
	if err != nil {
		return math.NaN(), err
	}
	coord := deg + min/60
	switch strings.ToUpper(hemi) {
	case "S", "W":
		coord = -coord
	case "N", "E":
	default:
		return math.NaN(), fmt.Errorf("invalid hemisphere %q", hemi)
	}
	return coord, nil
}

// IsGGA reports whether a line looks like a GGA sentence.
func IsGGA(line string) bool {
	line = strings.TrimSpace(line)
	if !strings.HasPrefix(line, "$") {
		return false
	}
	star := strings.LastIndex(line, "*")
	if star < 0 {
		return false
	}
	body := line[1:star]
	parts := strings.Split(body, ",")
	return len(parts) > 0 && len(parts[0]) >= 5 && parts[0][2:5] == "GGA"
}
