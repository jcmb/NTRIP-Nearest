package upstream

import "testing"

func TestMergeUpstreamHeadersForwardsClient(t *testing.T) {
	client := map[string][]string{
		"User-Agent":   {"TrimbleClient/1.0"},
		"Ntrip-GGA":    {"$GPGGA,123519,4807.038,N,01131.000,E,1,08,0.9,545.4,M,46.9,M,,*47"},
		"Authorization": {"Basic dXNlcjpzZWNyZXQ="},
		"Host":          {"wrong.example.com"},
		"Connection":    {"keep-alive"},
		"X-Custom":      {"value"},
	}
	out := mergeUpstreamHeaders(client, Credentials{}, "NTRIP-Nearest/1.0", nil)
	if out["User-Agent"] != "TrimbleClient/1.0" {
		t.Fatalf("User-Agent: %s", out["User-Agent"])
	}
	if out["Ntrip-GGA"] == "" {
		t.Fatal("missing Ntrip-GGA")
	}
	if out["Authorization"] != "Basic dXNlcjpzZWNyZXQ=" {
		t.Fatal("should forward client Authorization")
	}
	if _, ok := out["Host"]; ok {
		t.Fatal("should not forward Host")
	}
	if _, ok := out["Connection"]; ok {
		t.Fatal("should not forward Connection")
	}
	if out["X-Custom"] != "value" {
		t.Fatal("missing custom header")
	}
}

func TestMergeUpstreamHeadersOverrideGGA(t *testing.T) {
	client := map[string][]string{"Ntrip-GGA": {"old"}}
	out := mergeUpstreamHeaders(client, Credentials{}, "", map[string]string{"Ntrip-GGA": "new"})
	if out["Ntrip-GGA"] != "new" {
		t.Fatalf("got %s", out["Ntrip-GGA"])
	}
}

func TestMergeUpstreamHeadersCredFallback(t *testing.T) {
	out := mergeUpstreamHeaders(nil, Credentials{Username: "u", Password: "p"}, "agent", nil)
	if out["Authorization"] == "" {
		t.Fatal("expected generated auth")
	}
	if out["User-Agent"] != "agent" {
		t.Fatal("expected default user agent")
	}
}
