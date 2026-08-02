package ntrip

import (
	"strings"
	"testing"
)

func TestRequestFormatForLog(t *testing.T) {
	req := Request{
		RawHeader: "GET /.NEAREST HTTP/1.1\r\nHost: localhost\r\nAuthorization: Basic dXNlcjpzZWNyZXQ=\r\n\r\n",
	}
	out := req.FormatForLog()
	if !strings.Contains(out, "GET /.NEAREST HTTP/1.1") {
		t.Fatalf("missing line: %q", out)
	}
	if !strings.Contains(out, "user:***") {
		t.Fatalf("expected redacted auth: %q", out)
	}
}
