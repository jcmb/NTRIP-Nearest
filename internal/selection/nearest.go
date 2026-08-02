package selection

import (
	"fmt"
	"math"
	"strings"

	ntrip "github.com/peinser/go-ntrip"
)

const positionEpsilon = 1e-4

// SelectNearest picks the closest stream to lat/lon. When multiple mountpoints share
// the same position at the minimum distance, CMRx is preferred over RTCM 3.
func SelectNearest(streams []ntrip.StreamEntry, lat, lon float64) (ntrip.StreamEntry, float64, bool) {
	var candidates []ntrip.StreamDistance
	minDist := math.MaxFloat64

	for _, stream := range streams {
		if !hasPosition(stream) {
			continue
		}
		d := ntrip.DistanceMeters(lat, lon, stream.Latitude, stream.Longitude)
		if d < minDist {
			minDist = d
			candidates = []ntrip.StreamDistance{{Stream: stream, Meters: d}}
		} else if math.Abs(d-minDist) < 0.5 {
			candidates = append(candidates, ntrip.StreamDistance{Stream: stream, Meters: d})
		}
	}
	if len(candidates) == 0 {
		return ntrip.StreamEntry{}, 0, false
	}
	best := pickFormatPriority(candidates)
	return best.Stream, best.Meters, true
}

func hasPosition(s ntrip.StreamEntry) bool {
	if math.IsNaN(s.Latitude) || math.IsNaN(s.Longitude) {
		return false
	}
	if s.Latitude == 0 && s.Longitude == 0 {
		return false
	}
	if s.Latitude < -90 || s.Latitude > 90 || s.Longitude < -180 || s.Longitude > 180 {
		return false
	}
	return true
}

func samePosition(a, b ntrip.StreamEntry) bool {
	return math.Abs(a.Latitude-b.Latitude) < positionEpsilon &&
		math.Abs(a.Longitude-b.Longitude) < positionEpsilon
}

func pickFormatPriority(candidates []ntrip.StreamDistance) ntrip.StreamDistance {
	if len(candidates) == 1 {
		return candidates[0]
	}
	groups := make(map[string][]ntrip.StreamDistance)
	for _, c := range candidates {
		key := positionKey(c.Stream)
		groups[key] = append(groups[key], c)
	}
	best := candidates[0]
	for _, group := range groups {
		chosen := group[0]
		for i := 1; i < len(group); i++ {
			if formatRank(group[i].Stream.Format) < formatRank(chosen.Stream.Format) {
				chosen = group[i]
			}
		}
		if chosen.Meters < best.Meters ||
			(math.Abs(chosen.Meters-best.Meters) < 0.5 && formatRank(chosen.Stream.Format) < formatRank(best.Stream.Format)) {
			best = chosen
		}
	}
	return best
}

func positionKey(s ntrip.StreamEntry) string {
	return fmt.Sprintf("%.6f,%.6f", s.Latitude, s.Longitude)
}

func formatRank(format string) int {
	f := strings.ToUpper(strings.TrimSpace(format))
	if strings.Contains(f, "CMRX") {
		return 0
	}
	if strings.Contains(f, "RTCM 3") || strings.Contains(f, "RTCM3") {
		return 1
	}
	return 2
}
