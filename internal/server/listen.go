package server

import "net"

// resolveListenAddr maps shorthand listen addresses to an explicit network bind.
// On Linux, "tcp" on ":port" often listens IPv6-only (::port), which breaks IPv4 clients
// when the kernel does not dual-stack IPv4 onto that socket.
func resolveListenAddr(addr string) (network, listenAddr string) {
	host, port, err := net.SplitHostPort(addr)
	if err != nil {
		return "tcp", addr
	}
	if host == "" {
		return "tcp4", net.JoinHostPort("0.0.0.0", port)
	}
	if host == "0.0.0.0" {
		return "tcp4", addr
	}
	return "tcp", addr
}
