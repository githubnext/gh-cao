package main

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/spf13/cobra"

	"github.com/githubnext/gh-cao/server/internal/auditlifecycle"
	debuglogger "github.com/githubnext/gh-cao/server/internal/logger"
	"github.com/githubnext/gh-cao/server/internal/server"
)

var auditLifecyclesLog = debuglogger.New("cao:dashboard:audit-lifecycles")

// validateLifecycleTimeout bounds the whole-invocation deadline.
func validateLifecycleTimeout(timeout time.Duration) error {
	if timeout < time.Second || timeout > 30*time.Minute {
		return errors.New("audit lifecycle timeout must be between 1s and 30m")
	}
	return nil
}

// buildLifecycleOptions validates the scan bounds and the whole-invocation
// deadline before any audit reader is opened. Scan options are checked first so
// their error takes precedence over the timeout error.
func buildLifecycleOptions(after int64, maxEvents int, grace, timeout time.Duration, now time.Time) (auditlifecycle.Options, error) {
	options := auditlifecycle.Options{AfterSequence: after, MaxEvents: maxEvents, Grace: grace, Now: now}
	if err := options.Validate(); err != nil {
		auditLifecyclesLog.Printf("audit lifecycle options rejected: reason=invalid_scan_options")
		return auditlifecycle.Options{}, err
	}
	if err := validateLifecycleTimeout(timeout); err != nil {
		auditLifecyclesLog.Printf("audit lifecycle options rejected: reason=timeout_out_of_range")
		return auditlifecycle.Options{}, err
	}
	return options, nil
}

// lifecycleOutcome maps a completed scan to the command's exit error. A scan
// error takes precedence over a non-ok status.
func lifecycleOutcome(result auditlifecycle.Result, scanErr error) error {
	if scanErr != nil {
		auditLifecyclesLog.Printf("audit lifecycle scan failed: scanned=%d", result.Scanned)
		return scanErr
	}
	if result.Status != "ok" {
		auditLifecyclesLog.Printf("audit lifecycle needs attention: status=%s missing_terminal=%d pending=%d", result.Status, result.MissingTerminal, result.Pending)
		return errors.New("audit lifecycle evidence requires operator attention; inspect the JSON result")
	}
	auditLifecyclesLog.Printf("audit lifecycle scan ok: scanned=%d completed=%d pending=%d", result.Scanned, result.Completed, result.Pending)
	return nil
}

// reportLifecycleResult preserves the scan evidence even on failure. A write
// failure takes precedence over the scan outcome because the report was lost.
func reportLifecycleResult(out io.Writer, result auditlifecycle.Result, scanErr error) error {
	if err := json.NewEncoder(out).Encode(result); err != nil {
		auditLifecyclesLog.Printf("audit lifecycle result write failed")
		return errors.New("audit lifecycle scan could not write its operational result")
	}
	return lifecycleOutcome(result, scanErr)
}

func newAuditLifecyclesCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "lifecycles",
		Short: "read-only bounded check for missing administrative rebuild terminal evidence",
		Args:  cobra.NoArgs,
	}
	after := cmd.Flags().Int64("after", 0, "scan a selected suffix; earlier lifecycle evidence remains unknown")
	maxEvents := cmd.Flags().Int("max-events", 10000, "maximum rows scanned, plus one lookahead (1-100000)")
	grace := cmd.Flags().Duration("grace", auditlifecycle.DefaultGrace, "minimum age before missing-terminal alert (35m-168h)")
	timeout := cmd.Flags().Duration("timeout", 2*time.Minute, "whole invocation deadline (1s-30m)")
	cmd.RunE = func(cmd *cobra.Command, _ []string) error {
		options, err := buildLifecycleOptions(*after, *maxEvents, *grace, *timeout, time.Now())
		if err != nil {
			return err
		}
		ctx, stop := signal.NotifyContext(cmd.Context(), os.Interrupt, syscall.SIGTERM)
		defer stop()
		ctx, cancel := context.WithTimeout(ctx, *timeout)
		defer cancel()
		// Unlike audit verify, this path never records its own outcome.
		store, closeStore, err := server.OpenAuditReader(ctx)
		if err != nil {
			return errors.New("audit lifecycle scan could not open the configured audit reader")
		}
		defer func() { _ = closeStore() }()
		result, scanErr := auditlifecycle.Scan(ctx, store, options)
		return reportLifecycleResult(cmd.OutOrStdout(), result, scanErr)
	}
	return cmd
}
