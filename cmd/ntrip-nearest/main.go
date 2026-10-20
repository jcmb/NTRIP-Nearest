package main

import (
	"context"
	"flag"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gkirk/NTRIP-Nearest/internal/admin"
	"github.com/gkirk/NTRIP-Nearest/internal/config"
	"github.com/gkirk/NTRIP-Nearest/internal/registry"
	"github.com/gkirk/NTRIP-Nearest/internal/server"
)

var version = "1.0.20"

func main() {
	cfg := config.Default()
	listen := flag.String("listen", cfg.ListenAddr, "NTRIP listen address")
	adminAddr := flag.String("admin", cfg.AdminAddr, "Admin HTTP listen address")
	upstreamHost := flag.String("upstream-host", cfg.UpstreamHost, "Upstream caster hostname")
	upstreamPort := flag.Int("upstream-port", cfg.UpstreamPort, "Upstream caster port")
	verboseLevel := flag.Int("verbose", 0, "Log verbosity: -verbose (=1), -verbose=2 or -verbose 2 (wire dumps)")
	flag.Usage = func() {
		fmt.Fprintf(flag.CommandLine.Output(), "NTRIP-Nearest version %s\n\n", version)
		fmt.Fprintf(flag.CommandLine.Output(), "Usage of %s:\n", os.Args[0])
		flag.PrintDefaults()
	}
	if err := flag.CommandLine.Parse(normalizeVerboseArgs(os.Args[1:])); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(2)
	}

	cfg.ListenAddr = *listen
	cfg.AdminAddr = *adminAddr
	cfg.UpstreamHost = *upstreamHost
	cfg.UpstreamPort = *upstreamPort
	cfg.UpstreamBaseURL = fmt.Sprintf("http://%s:%d", cfg.UpstreamHost, cfg.UpstreamPort)
	cfg.VerboseLevel = *verboseLevel

	logLevel := slog.LevelInfo
	if cfg.VerboseLevel >= 1 {
		logLevel = slog.LevelDebug
	}
	logger := slog.New(slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{Level: logLevel}))

	reg := registry.New()
	ntripSrv := server.New(cfg, reg, logger)
	adminSrv := admin.New(reg, version)

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	logger.Info("starting NTRIP-Nearest",
		"version", version,
		"listen", cfg.ListenAddr,
		"admin", cfg.AdminAddr,
		"upstream", cfg.UpstreamBaseURL,
		"virtual_mount", cfg.VirtualMount,
		"verbose", cfg.VerboseLevel,
	)

	httpSrv := &http.Server{
		Addr:    cfg.AdminAddr,
		Handler: adminSrv.Handler(),
	}

	go func() {
		if err := httpSrv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			logger.Error("admin server error", "error", err)
			stop()
		}
	}()

	go func() {
		if err := ntripSrv.ListenAndServe(ctx); err != nil && ctx.Err() == nil {
			logger.Error("ntrip server error", "error", err)
			stop()
		}
	}()

	<-ctx.Done()
	logger.Info("shutting down")
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	_ = httpSrv.Shutdown(shutdownCtx)
}
