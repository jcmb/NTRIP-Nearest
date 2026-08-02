package server

import "testing"

func TestResolveListenAddr(t *testing.T) {
	network, addr := resolveListenAddr(":2101")
	if network != "tcp4" || addr != "0.0.0.0:2101" {
		t.Fatalf("got %s %s", network, addr)
	}
	network, addr = resolveListenAddr("0.0.0.0:2101")
	if network != "tcp4" || addr != "0.0.0.0:2101" {
		t.Fatalf("got %s %s", network, addr)
	}
	network, addr = resolveListenAddr("127.0.0.1:2101")
	if network != "tcp" || addr != "127.0.0.1:2101" {
		t.Fatalf("got %s %s", network, addr)
	}
	network, addr = resolveListenAddr("[::]:2101")
	if network != "tcp" || addr != "[::]:2101" {
		t.Fatalf("got %s %s", network, addr)
	}
}
