package admin

import (
	"fmt"
	"html/template"
	"net/http"
	"sort"
	"time"

	"github.com/gkirk/NTRIP-Nearest/internal/registry"
)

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
<p class="meta">Updated {{.Now}} · {{.Count}} online</p>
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
<th>Connected</th>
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
	reg *registry.Registry
}

func New(reg *registry.Registry) *Server {
	return &Server{reg: reg}
}

func (s *Server) Handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/", s.handleIndex)
	mux.HandleFunc("/api/rovers", s.handleAPI)
	return mux
}

type pageData struct {
	Now    string
	Count  int
	Rovers []registry.RoverState
}

func (s *Server) handleIndex(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		http.NotFound(w, r)
		return
	}
	rovers := s.sortRovers(s.reg.Snapshot())
	data := pageData{
		Now:    time.Now().Format(time.RFC3339),
		Count:  len(rovers),
		Rovers: rovers,
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	if err := pageTmpl.Execute(w, data); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}

func (s *Server) handleAPI(w http.ResponseWriter, r *http.Request) {
	rovers := s.sortRovers(s.reg.Snapshot())
	w.Header().Set("Content-Type", "application/json")
	fmt.Fprintf(w, `{"count":%d,"rovers":`, len(rovers))
	for i, rv := range rovers {
		if i > 0 {
			w.Write([]byte(","))
		}
		fmt.Fprintf(w, `{"remote_addr":%q,"username":%q,"mode":%q,"mountpoint":%q,"latitude":%f,"longitude":%f,"distance_m":%f,"connected_at":%q}`,
			rv.RemoteAddr, rv.Username, rv.Mode, rv.Mountpoint, rv.Latitude, rv.Longitude, rv.DistanceM, rv.ConnectedAt.Format(time.RFC3339))
	}
	w.Write([]byte("}\n"))
}

func (s *Server) sortRovers(rovers []registry.RoverState) []registry.RoverState {
	sort.Slice(rovers, func(i, j int) bool {
		return rovers[i].ConnectedAt.Before(rovers[j].ConnectedAt)
	})
	for i := range rovers {
		rovers[i].ConnectedAt = rovers[i].ConnectedAt.Local()
	}
	return rovers
}
