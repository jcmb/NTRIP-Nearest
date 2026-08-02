package upstream

import (
	"strings"

	ntrip "github.com/peinser/go-ntrip"
)

// AuthorizedSourcetable reports whether upstream accepted the credentials and returned
// authorized stream entries. Unauthenticated requests always return false.
func AuthorizedSourcetable(body []byte, cred Credentials) bool {
	if cred.Username == "" && cred.Password == "" {
		return false
	}
	if len(body) == 0 || !strings.Contains(string(body), "STR;") {
		return false
	}
	st, err := ntrip.ParseSourcetable(string(body))
	if err != nil {
		return false
	}
	return len(st.Streams) > 0
}
