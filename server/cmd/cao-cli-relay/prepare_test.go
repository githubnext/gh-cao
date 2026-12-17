package main

import (
	"context"
	"errors"
	"net"
	"testing"
)

func TestPrepareRelayStartsListenerWhenSocketReachable(t *testing.T) {
	socket := shortSocketPath(t)
	upstream, err := (&net.ListenConfig{}).Listen(t.Context(), "unix", socket)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = upstream.Close() }()
	go func() {
		for {
			conn, err := upstream.Accept()
			if err != nil {
				return
			}
			_ = conn.Close()
		}
	}()

	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	listener, err := prepareRelay(ctx, cancel, "127.0.0.1:0", socket)
	if err != nil {
		t.Fatalf("prepareRelay: %v", err)
	}
	defer func() { _ = listener.Close() }()
	if ctx.Err() != nil {
		t.Fatal("healthy relay cancelled the workload context")
	}
}

func TestPrepareRelayReportsUnavailableSocket(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	listener, err := prepareRelay(ctx, cancel, "127.0.0.1:0", shortSocketPath(t))
	if listener != nil {
		_ = listener.Close()
		t.Fatal("listener started without a reachable egress socket")
	}
	if !errors.Is(err, errEgressSocketUnavailable) {
		t.Fatalf("error = %v, want %v", err, errEgressSocketUnavailable)
	}
}

func TestPrepareRelayReportsUnavailableRelayAddress(t *testing.T) {
	socket := shortSocketPath(t)
	upstream, err := (&net.ListenConfig{}).Listen(t.Context(), "unix", socket)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = upstream.Close() }()
	go func() {
		for {
			conn, err := upstream.Accept()
			if err != nil {
				return
			}
			_ = conn.Close()
		}
	}()
	occupied, err := (&net.ListenConfig{}).Listen(t.Context(), "tcp4", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = occupied.Close() }()

	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	listener, err := prepareRelay(ctx, cancel, occupied.Addr().String(), socket)
	if listener != nil {
		_ = listener.Close()
		t.Fatal("listener started on an occupied address")
	}
	if !errors.Is(err, errEgressRelayUnavailable) {
		t.Fatalf("error = %v, want %v", err, errEgressRelayUnavailable)
	}
}
