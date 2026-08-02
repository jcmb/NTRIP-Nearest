package registry

import (
	"math"
	"strings"
	"sync"
	"time"
)

// RoverState tracks an active rover session for the admin view.
type RoverState struct {
	ID          string
	RemoteAddr  string
	Username    string
	Mode        string
	Mountpoint  string
	Latitude    float64
	Longitude   float64
	DistanceM   float64
	ConnectedAt time.Time
}

// UserPosition is the last known rover position for a username.
type UserPosition struct {
	Username  string
	Latitude  float64
	Longitude float64
	UpdatedAt time.Time
}

// Registry holds online rover sessions and last-known positions per user.
type Registry struct {
	mu        sync.RWMutex
	rovers    map[string]*RoverState
	userPos   map[string]UserPosition
}

func New() *Registry {
	return &Registry{
		rovers:  make(map[string]*RoverState),
		userPos: make(map[string]UserPosition),
	}
}

func userKey(username string) string {
	return strings.ToLower(strings.TrimSpace(username))
}

// RecordUserPosition stores the latest position for a username (case-insensitive key).
func (r *Registry) RecordUserPosition(username string, lat, lon float64) {
	key := userKey(username)
	if key == "" || !validPosition(lat, lon) {
		return
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	r.userPos[key] = UserPosition{
		Username:  username,
		Latitude:  lat,
		Longitude: lon,
		UpdatedAt: time.Now(),
	}
}

// UserPosition returns the last known position for a username.
func (r *Registry) UserPosition(username string) (UserPosition, bool) {
	key := userKey(username)
	if key == "" {
		return UserPosition{}, false
	}
	r.mu.RLock()
	defer r.mu.RUnlock()
	pos, ok := r.userPos[key]
	return pos, ok
}

func validPosition(lat, lon float64) bool {
	if math.IsNaN(lat) || math.IsNaN(lon) {
		return false
	}
	if lat < -90 || lat > 90 || lon < -180 || lon > 180 {
		return false
	}
	// 0,0 is used in the sourcetable when no position is known.
	if lat == 0 && lon == 0 {
		return false
	}
	return true
}

func (r *Registry) Register(state RoverState) {
	r.mu.Lock()
	defer r.mu.Unlock()
	cp := state
	r.rovers[state.ID] = &cp
}

func (r *Registry) Update(id string, mountpoint string, lat, lon, distM float64) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if s, ok := r.rovers[id]; ok {
		s.Mountpoint = mountpoint
		s.Latitude = lat
		s.Longitude = lon
		s.DistanceM = distM
	}
}

func (r *Registry) Unregister(id string) {
	r.mu.Lock()
	defer r.mu.Unlock()
	delete(r.rovers, id)
}

func (r *Registry) Snapshot() []RoverState {
	r.mu.RLock()
	defer r.mu.RUnlock()
	out := make([]RoverState, 0, len(r.rovers))
	for _, s := range r.rovers {
		out = append(out, *s)
	}
	return out
}
