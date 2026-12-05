package collectnative

import (
	"context"
	"errors"
	"testing"
	"time"
)

type traceServiceFuncs struct {
	discover func(context.Context, Run, func(TraceReference) error) error
	download func(context.Context, TraceReference) (TraceBundle, error)
}

func (s traceServiceFuncs) DiscoverTraces(ctx context.Context, run Run, visit func(TraceReference) error) error {
	return s.discover(ctx, run, visit)
}
func (s traceServiceFuncs) DownloadTrace(ctx context.Context, reference TraceReference) (TraceBundle, error) {
	return s.download(ctx, reference)
}

func TestTraceServiceRejectsScopeChangesAndAggregateLimits(t *testing.T) {
	for _, test := range []struct {
		name string
		want error
	}{
		{"discovered-identity", ErrIdentity},
		{"downloaded-identity", ErrIdentity},
		{"duplicate-reference", ErrIdentity},
		{"aggregate-bytes", ErrCapacity},
		{"aggregate-entries", ErrCapacity},
		{"download-error", ErrBusy},
	} {
		t.Run(test.name, func(t *testing.T) {
			reference := TraceReference{Identity: nativeRun().Identity, Key: "one", Source: "usage"}
			downloads := 0
			source := traceServiceFuncs{
				discover: func(_ context.Context, _ Run, visit func(TraceReference) error) error {
					first := reference
					if test.name == "discovered-identity" {
						first.Attempt++
					}
					if err := visit(first); err != nil {
						return err
					}
					if test.name == "aggregate-bytes" || test.name == "aggregate-entries" {
						reference.Key = "two"
						return visit(reference)
					}
					if test.name == "duplicate-reference" {
						return visit(reference)
					}
					return nil
				},
				download: func(_ context.Context, reference TraceReference) (TraceBundle, error) {
					downloads++
					if test.name == "download-error" {
						return TraceBundle{}, ErrBusy
					}
					if test.name == "downloaded-identity" {
						reference.Repository = "other/repo"
					}
					return TraceBundle{Reference: reference, Files: map[string][]byte{
						"aw_session.jsonl": []byte("synthetic"),
					}, AcquiredBytes: 9}, nil
				},
			}
			limits := Limits{Bytes: 10}
			if test.name == "aggregate-entries" {
				limits = Limits{Bytes: 32, Entries: 1}
			}
			err := acquireTraces(t.Context(), source, nativeRun(), limits, func(TraceBundle) error { return nil })
			if !errors.Is(err, test.want) {
				t.Fatalf("trace service violated its boundary: %v, want %v", err, test.want)
			}
			if test.name == "discovered-identity" && downloads != 0 {
				t.Fatal("changed discovery scope caused a download")
			}
		})
	}
}

func TestTraceServiceCancellationAndUnsupportedProvider(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	source := traceServiceFuncs{
		discover: func(context.Context, Run, func(TraceReference) error) error {
			t.Fatal("canceled acquisition reached its adapter")
			return nil
		},
	}
	if err := acquireTraces(ctx, source, nativeRun(), Limits{}, nil); !errors.Is(err, context.Canceled) {
		t.Fatal("trace acquisition lost cancellation")
	}
	collector := Collector{Provider: runOnlyProvider{}, Store: &testEvidenceStore{}}
	if err := collector.Validate(); !errors.Is(err, ErrUnsupported) {
		t.Fatal("missing trace service must not select a fallback")
	}
}

type runOnlyProvider struct{}

func (runOnlyProvider) Runs(context.Context, string, int64, time.Time, func(Run) error) error {
	return ErrUnsupported
}
