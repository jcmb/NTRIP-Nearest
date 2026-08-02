package upstream

import (
	"strings"
	"testing"
)

func TestFormatHTTPRequestForLog(t *testing.T) {
	req := "GET /?auth=1 HTTP/1.1\r\nHost: ibss.trimbleos.com:2101\r\nAuthorization: Basic dXNlcjpzZWNyZXQ=\r\n\r\n"
	out := formatHTTPRequestForLog(req)
	if !strings.Contains(out, "GET /?auth=1 HTTP/1.1") {
		t.Fatalf("missing request line: %q", out)
	}
	if !strings.Contains(out, "user:***") {
		t.Fatalf("expected redacted user: %q", out)
	}
	if strings.Contains(out, "secret") {
		t.Fatal("password leaked")
	}
	if strings.Contains(out, "\\n") {
		t.Fatal("should use real newlines not escaped")
	}
}
