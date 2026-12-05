package server

import (
	"context"
	"errors"
	"fmt"
	"net"
	"net/http"
	"strconv"
	"time"
)

// SetPlatformHealthListen selects a separate listener for container platform
// probes. Platform probes reach the pod address directly, so they cannot
// satisfy the hosted proxy policy (allowed host, trusted peer, HTTPS) that
// protects the main listener. The probe listener serves only the redacted
// health status, never reads credentials and must not be exposed through
// ingress.
func (a *App) SetPlatformHealthListen(address string) error {
	host, port, err := net.SplitHostPort(address)
	if err != nil {
		return fmt.Errorf("--health-listen must be host:port: %w", err)
	}
	if number, err := strconv.Atoi(port); err != nil || number < 0 || number > 65535 {
		return errors.New("--health-listen port must be numeric")
	}
	if host != "" && net.ParseIP(host) == nil {
		return errors.New("--health-listen host must be a numeric address")
	}
	if address == a.config.Listen {
		return errors.New("--health-listen must differ from --listen")
	}
	a.config.HealthListen = address
	return nil
}

// PlatformHealthHandler serves platform probes: /startupz and /livez report
// that the process serves HTTP without touching dependencies, and /readyz
// reports the public database health. Startup has its own path because
// orchestrators such as Aspire key probe checks by path. Request headers are
// discarded so cookies or bearer tokens can never unlock health details on
// this listener.
func (a *App) PlatformHealthHandler() http.Handler {
	mux := http.NewServeMux()
	alive := func(response http.ResponseWriter, _ *http.Request) {
		writeJSON(response, http.StatusOK, map[string]string{"status": "alive"})
	}
	mux.HandleFunc("GET /startupz", alive)
	mux.HandleFunc("GET /livez", alive)
	mux.HandleFunc("GET /readyz", func(response http.ResponseWriter, request *http.Request) {
		probe := request.Clone(request.Context())
		probe.Header = http.Header{}
		a.health(response, probe)
	})
	return mux
}

// servePlatformHealth starts the probe listener and returns a function that
// stops it.
func (a *App) servePlatformHealth(ctx context.Context) (func(), error) {
	if a.config.HealthListen == "" {
		return func() {}, nil
	}
	var listenConfig net.ListenConfig
	listener, err := listenConfig.Listen(ctx, "tcp", a.config.HealthListen)
	if err != nil {
		return nil, fmt.Errorf("platform health listener: %w", err)
	}
	server := &http.Server{
		Handler:           a.PlatformHealthHandler(),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      10 * time.Second,
		IdleTimeout:       30 * time.Second,
	}
	serverLog.PrintfContext(ctx, "platform health listener ready")
	go func() {
		if err := server.Serve(listener); err != nil && !errors.Is(err, http.ErrServerClosed) {
			serverLog.PrintfContext(ctx, "platform health listener failed")
		}
	}()
	return func() { _ = server.Close() }, nil
}
