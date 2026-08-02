package config

import (
	"fmt"
	"time"
)

const (
	DefaultListenAddr     = "0.0.0.0:2101"
	DefaultAdminAddr      = "127.0.0.1:7009"
	DefaultUpstreamHost   = "ibss.trimbleos.com"
	DefaultUpstreamPort   = 2101
	DefaultVirtualMount   = ".NEAREST"
	DefaultGGATimeout     = 15 * time.Second
	DefaultReselectDistM  = 2000
	DefaultUserAgent      = "NTRIP-Nearest/1.0"
)

type Config struct {
	ListenAddr       string
	AdminAddr        string
	UpstreamHost     string
	UpstreamPort     int
	VirtualMount     string
	GGATimeout       time.Duration
	ReselectDistM    float64
	UserAgent        string
	UpstreamBaseURL  string
	VerboseLevel     int
}

func Default() Config {
	c := Config{
		ListenAddr:    DefaultListenAddr,
		AdminAddr:     DefaultAdminAddr,
		UpstreamHost:  DefaultUpstreamHost,
		UpstreamPort:  DefaultUpstreamPort,
		VirtualMount:  DefaultVirtualMount,
		GGATimeout:    DefaultGGATimeout,
		ReselectDistM: DefaultReselectDistM,
		UserAgent:     DefaultUserAgent,
	}
	c.UpstreamBaseURL = fmt.Sprintf("http://%s:%d", c.UpstreamHost, c.UpstreamPort)
	return c
}
