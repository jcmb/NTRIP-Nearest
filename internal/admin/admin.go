package admin

import (
	"fmt"
	"html/template"
	"net/http"
	"sort"
	"time"

	"github.com/gkirk/NTRIP-Nearest/internal/registry"
)

const timeSecond = "2006-01-02 15:04:05"

var pageTmpl = template.Must(template.New("admin").Parse(`<!DOCTYPE html>
<html lang="en">
<head>
<meta charset="utf-8">
<title>NTRIP-Nearest Admin</title>
<meta http-equiv="refresh" content="5">
<style>
body { font-family: system-ui, sans-serif; margin: 2rem; color: #1a1a1a; }
h1 { font-size: 1.4rem; margin-bottom: 0.25rem; }
p.meta { color: #555; margin-top: 0; }
table { border-collapse: collapse; width: 100%; margin-top: 1rem; }
th, td { border: 1px solid #ccc; padding: 0.5rem 0.75rem; text-align: left; }
th { background: #f4f4f4; }
tr:nth-child(even) { background: #fafafa; }
.empty { margin-top: 1rem; color: #666; }
</style>
</head>
<body>
<h1>NTRIP-Nearest — Active Rovers</h1>
<p class="meta">Updated {{.Now}} · {{.Count}} online · v{{.Version}}</p>
{{if .Rovers}}
<table>
<thead>
<tr>
<th>Client</th>
<th>User</th>
<th>Mode</th>
<th>Mountpoint</th>
<th>Latitude</th>
<th>Longitude</th>
<th>Distance (m)</th>
<th>Connected at</th>
<th>Time connected</th>
</tr>
</thead>
<tbody>
{{range .Rovers}}
<tr>
<td>{{.RemoteAddr}}</td>
<td>{{.Username}}</td>
<td>{{.Mode}}</td>
<td>{{.Mountpoint}}</td>
<td>{{printf "%.6f" .Latitude}}</td>
<td>{{printf "%.6f" .Longitude}}</td>
<td>{{printf "%.0f" .DistanceM}}</td>
<td>{{.ConnectedAt}}</td>
<td>{{.ConnectedFor}}</td>
</tr>
{{end}}
</tbody>
</table>
{{else}}
<p class="empty">No rovers connected.</p>
{{end}}
</body>
</html>`))

type Server struct {
	reg     *registry.Registry
	version string
}

func New(reg *registry.Registry, version string) *Server {
	return &Server{reg: reg, version: version}
}

func (s *Server) Handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/", s.handleIndex)
	mux.HandleFunc("/api/rovers", s.handleAPI)
	return mux
}

type roverRow struct {
	RemoteAddr   string
	Username     string
	Mode         string
	Mountpoint   string
	Latitude     float64
	Longitude    float64
	DistanceM    float64
	ConnectedAt  string
	ConnectedFor string
}

type pageData struct {
	Now     string
	Count   int
	Version string
	Rovers  []roverRow
}

func (s *Server) handleIndex(w http.ResponseWriter, r *http.Request) {
	now := time.Now()
	rows := s.roverRows(now, s.reg.Snapshot())
	data := pageData{
		Now:     now.Local().Format(timeSecond),
		Count:   len(rows),
		Version: s.version,
		Rovers:  rows,
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	if err := pageTmpl.Execute(w, data); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}

func (s *Server) handleAPI(w http.ResponseWriter, r *http.Request) {
	now := time.Now()
	rows := s.roverRows(now, s.reg.Snapshot())
	w.Header().Set("Content-Type", "application/json")
	fmt.Fprintf(w, `{"count":%d,"updated_at":%q,"version":%q,"rovers":`, len(rows), now.Local().Format(timeSecond), s.version)
	for i, rv := range rows {
		if i > 0 {
			w.Write([]byte(","))
		}
		fmt.Fprintf(w, `{"remote_addr":%q,"username":%q,"mode":%q,"mountpoint":%q,"latitude":%f,"longitude":%f,"distance_m":%f,"connected_at":%q,"connected_for":%q}`,
			rv.RemoteAddr, rv.Username, rv.Mode, rv.Mountpoint, rv.Latitude, rv.Longitude, rv.DistanceM, rv.ConnectedAt, rv.ConnectedFor)
	}
	w.Write([]byte("}\n"))
}

func (s *Server) roverRows(now time.Time, rovers []registry.RoverState) []roverRow {
	sort.Slice(rovers, func(i, j int) bool {
		return rovers[i].ConnectedAt.Before(rovers[j].ConnectedAt)
	})
	rows := make([]roverRow, 0, len(rovers))
	for _, rv := range rovers {
		at := rv.ConnectedAt.Local()
		rows = append(rows, roverRow{
			RemoteAddr:   rv.RemoteAddr,
			Username:     rv.Username,
			Mode:         rv.Mode,
			Mountpoint:   rv.Mountpoint,
			Latitude:     rv.Latitude,
			Longitude:    rv.Longitude,
			DistanceM:    rv.DistanceM,
			ConnectedAt:  at.Format(timeSecond),
			ConnectedFor: formatConnectedDuration(now.Sub(rv.ConnectedAt)),
		})
	}
	return rows
}

func formatConnectedDuration(d time.Duration) string {
	if d < 0 {
		d = 0
	}
	d = d.Round(time.Second)
	h := d / time.Hour
	d -= h * time.Hour
	m := d / time.Minute
	d -= m * time.Minute
	s := d / time.Second
	if h > 0 {
		return fmt.Sprintf("%dh %dm %ds", h, m, s)
	}
	if m > 0 {
		return fmt.Sprintf("%dm %ds", m, s)
	}
	return fmt.Sprintf("%ds", s)
}
