package server

import "strings"

// virtualNearestNames are mountpoint aliases that trigger nearest-base mode.
var virtualNearestNames = []string{".NEAREST", "NEAREST"}

// isVirtualNearestMount reports whether mountpoint requests nearest-base streaming.
func isVirtualNearestMount(mountpoint string) bool {
	m := strings.TrimSpace(mountpoint)
	for _, name := range virtualNearestNames {
		if strings.EqualFold(m, name) {
			return true
		}
	}
	return false
}

// isSourcetablePath reports whether the request path is a sourcetable query (GET / or GET /?...).
func isSourcetablePath(path string) bool {
	if path == "" || path == "/" {
		return true
	}
	return strings.HasPrefix(path, "/?")
}

// sourcetableUpstreamPath maps a client sourcetable request to the upstream IBSS path.
func sourcetableUpstreamPath(clientPath string, _ bool) string {
	if clientPath != "" && clientPath != "/" {
		return stripSourcetableFilters(clientPath)
	}
	return "/"
}

// stripSourcetableFilters removes optional NTRIP sourcetable query filters before upstream fetch.
func stripSourcetableFilters(path string) string {
	path = stripQueryParam(path, "auth=1")
	path = stripQueryParam(path, "match=STR")
	if path == "" || path == "/" || path == "?" {
		return "/"
	}
	return path
}

func stripQueryParam(path, param string) string {
	path = strings.ReplaceAll(path, param+"&", "")
	path = strings.ReplaceAll(path, "&"+param, "")
	path = strings.ReplaceAll(path, "?"+param, "")
	if strings.HasSuffix(path, "?") {
		path = strings.TrimSuffix(path, "?")
	}
	return path
}

// mergeSourcetableWithNearest appends the virtual .NEAREST STR to an upstream sourcetable body.
func mergeSourcetableWithNearest(upstreamBody, nearestSTR string) string {
	body := strings.ReplaceAll(upstreamBody, "\r\n", "\n")
	body = strings.TrimSpace(body)
	body = strings.TrimSuffix(body, "ENDSOURCETABLE")
	body = strings.TrimSpace(body)

	var kept []string
	for _, line := range strings.Split(body, "\n") {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		if strings.HasPrefix(line, "STR;") {
			parts := strings.Split(line, ";")
			if len(parts) >= 2 && isVirtualNearestMount(parts[1]) {
				continue
			}
		}
		kept = append(kept, strings.TrimRight(line, "\r"))
	}
	nearestSTR = strings.TrimRight(strings.TrimSpace(nearestSTR), "\r\n")
	kept = append(kept, nearestSTR)
	kept = append(kept, "ENDSOURCETABLE")
	return strings.Join(kept, "\r\n") + "\r\n"
}
