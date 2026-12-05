package collectnative

import (
	"context"
	"strings"

	"go.opentelemetry.io/otel/attribute"

	"github.com/githubnext/gh-cao/server/internal/telemetry"
)

// TraceReference identifies a source of UAS evidence for one exact attempt.
// Key is opaque to consumers; Source is a logical evidence-bundle name.
type TraceReference struct {
	Identity
	Key    string
	Source string
}

// TraceBundle contains the UAS, its identity sidecar and optional supplemental
// evidence. A discovered source need not contain an available UAS.
type TraceBundle struct {
	Reference TraceReference
	Files     map[string][]byte
	// AcquiredBytes includes transport bytes and expanded evidence.
	AcquiredBytes int
}

// TraceService discovers sources without downloading them. Downloads remain
// scoped to the exact attempt; neither operation grants enrollment authority.
type TraceService interface {
	DiscoverTraces(context.Context, Run, func(TraceReference) error) error
	DownloadTrace(context.Context, TraceReference) (TraceBundle, error)
}

func (c Collector) traceService() (TraceService, error) {
	if c.Traces != nil {
		return c.Traces, nil
	}
	if source, ok := c.Provider.(TraceService); ok {
		return source, nil
	}
	return nil, ErrUnsupported
}

func acquireTraces(ctx context.Context, service TraceService, run Run, limits Limits, visit func(TraceBundle) error) (err error) {
	ctx, span := startNativeSpan(ctx, telemetry.SpanCollectionDiscover, run.Identity)
	count, acquired, entries := 0, 0, 0
	defer func() {
		span.SetAttributes(
			attribute.Int("cao_dashboard.collection.traces", count),
			attribute.Int("cao_dashboard.collection.bytes", acquired),
			attribute.Int("cao_dashboard.collection.entries", entries))
		telemetry.FinishCollectionSpan(span, err)
	}()
	if err := ctx.Err(); err != nil {
		return err
	}
	if run.Validate() != nil {
		return ErrIdentity
	}
	limits = limits.defaults()
	seen := map[TraceReference]bool{}
	err = service.DiscoverTraces(ctx, run, func(reference TraceReference) (err error) {
		if err := ctx.Err(); err != nil {
			return err
		}
		if reference.Identity != run.Identity || reference.Validate() != nil ||
			strings.TrimSpace(reference.Key) == "" || len(reference.Key) > 256 || !artifactName(reference.Source) || seen[reference] {
			return ErrIdentity
		}
		seen[reference] = true
		count++
		if count > limits.Artifacts {
			return ErrCapacity
		}
		download, downloadSpan := startNativeSpan(ctx, telemetry.SpanCollectionDownload, run.Identity)
		bundle, err := service.DownloadTrace(download, reference)
		telemetry.FinishCollectionSpan(downloadSpan, err)
		if err != nil {
			return err
		}
		_, verifySpan := startNativeSpan(ctx, telemetry.SpanCollectionVerify, run.Identity)
		defer func() { telemetry.FinishCollectionSpan(verifySpan, err) }()
		if err := ctx.Err(); err != nil {
			return err
		}
		if bundle.Reference != reference || bundle.Files == nil {
			return ErrIdentity
		}
		if len(bundle.Files) > limits.Entries-entries {
			return ErrCapacity
		}
		entries += len(bundle.Files)
		size := 0
		for _, content := range bundle.Files {
			if len(content) > limits.Bytes-size {
				return ErrCapacity
			}
			size += len(content)
		}
		if bundle.AcquiredBytes < size || bundle.AcquiredBytes > limits.Bytes-acquired {
			return ErrCapacity
		}
		acquired += bundle.AcquiredBytes
		verifySpan.SetAttributes(
			attribute.Int("cao_dashboard.collection.bytes", bundle.AcquiredBytes),
			attribute.Int("cao_dashboard.collection.entries", len(bundle.Files)))
		return visit(bundle)
	})
	if err != nil {
		return err
	}
	return ctx.Err()
}
