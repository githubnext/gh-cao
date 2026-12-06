package collectnative

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"testing"
	"time"

	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/codes"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
	"go.opentelemetry.io/otel/sdk/trace/tracetest"

	"github.com/githubnext/gh-cao/server/internal/telemetry"
)

func nativeSpanExporter(t *testing.T) *tracetest.InMemoryExporter {
	t.Helper()
	previous := otel.GetTracerProvider()
	exporter := tracetest.NewInMemoryExporter()
	provider := sdktrace.NewTracerProvider(sdktrace.WithSyncer(exporter))
	otel.SetTracerProvider(provider)
	t.Cleanup(func() {
		_ = provider.Shutdown(context.Background())
		otel.SetTracerProvider(previous)
	})
	return exporter
}

type telemetryEvidenceStore struct {
	testEvidenceStore
	fail string
	err  error
}

func (s *telemetryEvidenceStore) Claim(ctx context.Context, identity Identity, ttl time.Duration) (Claim, error) {
	if s.fail == "claim" {
		return Claim{}, s.err
	}
	return s.testEvidenceStore.Claim(ctx, identity, ttl)
}

func (s *telemetryEvidenceStore) Publish(ctx context.Context, claim Claim, evidence Evidence) error {
	if s.fail == "publish" {
		return s.err
	}
	return s.testEvidenceStore.Publish(ctx, claim, evidence)
}

func (s *telemetryEvidenceStore) Release(ctx context.Context, claim Claim) error {
	if s.fail == "release" {
		return s.err
	}
	return s.testEvidenceStore.Release(ctx, claim)
}

func TestNativeCollectionSpanHierarchyAndPrivacy(t *testing.T) {
	exporter := nativeSpanExporter(t)
	store := &testEvidenceStore{}
	provider := &trackedAttemptProvider{staticProvider: staticProvider{
		artifacts: []Artifact{{Name: "usage", Files: fixtureFiles(t)}},
	}}
	ctx, parent := telemetry.Tracer().Start(t.Context(), "test.parent")
	parentID := parent.SpanContext()
	err := (Collector{Provider: provider, Store: store}).CollectAttempt(ctx, nativeRun().Identity)
	parent.End()
	if err != nil || len(store.published) != 1 {
		t.Fatalf("collection failed: %v", err)
	}
	spans := map[string]tracetest.SpanStub{}
	for _, span := range exporter.GetSpans() {
		spans[span.Name] = span
	}
	parents := map[string]string{
		telemetry.SpanCollectionAttempt:  "test.parent",
		telemetry.SpanCollectionClaim:    telemetry.SpanCollectionAttempt,
		telemetry.SpanCollectionLookup:   telemetry.SpanCollectionAttempt,
		telemetry.SpanCollectionExtract:  telemetry.SpanCollectionAttempt,
		telemetry.SpanCollectionDiscover: telemetry.SpanCollectionExtract,
		telemetry.SpanCollectionDownload: telemetry.SpanCollectionDiscover,
		telemetry.SpanCollectionVerify:   telemetry.SpanCollectionDiscover,
		telemetry.SpanCollectionEvidence: telemetry.SpanCollectionAttempt,
		telemetry.SpanCollectionRelease:  telemetry.SpanCollectionAttempt,
	}
	for name, parentName := range parents {
		span, ok := spans[name]
		if !ok || span.Status.Code != codes.Ok || span.SpanContext.TraceID() != parentID.TraceID() ||
			span.Parent.SpanID() != spans[parentName].SpanContext.SpanID() {
			t.Fatalf("missing, failed or uncorrelated stage %s: %+v", name, span)
		}
		if len(span.Events) != 0 || span.InstrumentationScope.Name != "github.com/githubnext/gh-cao/server" {
			t.Fatalf("unexpected telemetry events or scope: %+v", span)
		}
	}
	verify := spans[telemetry.SpanCollectionVerify]
	foundBytes, foundEntries := false, false
	for _, attr := range verify.Attributes {
		foundBytes = foundBytes || string(attr.Key) == "cao_dashboard.collection.bytes" && attr.Value.AsInt64() > 0
		foundEntries = foundEntries || string(attr.Key) == "cao_dashboard.collection.entries" && attr.Value.AsInt64() == 2
	}
	if !foundBytes || !foundEntries {
		t.Fatal("verified bundle sizes were not recorded")
	}
	encoded, err := json.Marshal(exporter.GetSpans())
	if err != nil {
		t.Fatal(err)
	}
	for _, forbidden := range []string{"PRIVATE_CONTEXT", "aw_session.jsonl", "aw_info.json", `"Token"`, `"usage"`} {
		if strings.Contains(string(encoded), forbidden) {
			t.Fatalf("source content or claim details leaked into spans: %s", forbidden)
		}
	}
}

func TestNativeCollectionFailureSpansPreserveErrors(t *testing.T) {
	for _, test := range []struct {
		stage string
		span  string
	}{
		{"claim", telemetry.SpanCollectionClaim},
		{"download", telemetry.SpanCollectionDownload},
		{"verify", telemetry.SpanCollectionVerify},
		{"publish", telemetry.SpanCollectionEvidence},
		{"release", telemetry.SpanCollectionRelease},
		{"cancel", telemetry.SpanCollectionDiscover},
	} {
		t.Run(test.stage, func(t *testing.T) {
			exporter := nativeSpanExporter(t)
			failure := errors.New("PRIVATE_TOKEN https://user:secret@contoso.test raw payload")
			store := &telemetryEvidenceStore{fail: test.stage, err: failure}
			reference := TraceReference{Identity: nativeRun().Identity, Key: "PRIVATE_KEY", Source: "usage"}
			source := traceServiceFuncs{
				discover: func(_ context.Context, _ Run, visit func(TraceReference) error) error {
					if test.stage == "cancel" {
						return context.Canceled
					}
					return visit(reference)
				},
				download: func(context.Context, TraceReference) (TraceBundle, error) {
					if test.stage == "download" {
						return TraceBundle{}, failure
					}
					bundle := TraceBundle{Reference: reference, Files: map[string][]byte{}, AcquiredBytes: 0}
					if test.stage == "verify" {
						bundle.Reference.Attempt++
					}
					return bundle, nil
				},
			}
			collector := Collector{Provider: &trackedAttemptProvider{}, Traces: source, Store: store}
			err := collector.CollectAttempt(t.Context(), nativeRun().Identity)
			switch test.stage {
			case "release":
				if err != nil {
					t.Fatal("cleanup telemetry changed successful publication")
				}
			case "verify":
				if !errors.Is(err, ErrIdentity) {
					t.Fatal("verification error was lost")
				}
			case "cancel":
				if !errors.Is(err, context.Canceled) {
					t.Fatal("cancellation was lost")
				}
			default:
				if !errors.Is(err, failure) {
					t.Fatal("original operational error was replaced")
				}
			}
			found := false
			for _, span := range exporter.GetSpans() {
				if span.Name == test.span {
					found = true
					if span.Status.Code != codes.Error {
						t.Fatalf("failed stage not marked as an error: %+v", span)
					}
				}
				if span.Name == telemetry.SpanCollectionAttempt && test.stage != "release" && span.Status.Code != codes.Error {
					t.Fatal("failure did not propagate to attempt span")
				}
			}
			if !found {
				t.Fatalf("missing failure stage %s", test.span)
			}
			encoded, err := json.Marshal(exporter.GetSpans())
			if err != nil {
				t.Fatal(err)
			}
			for _, forbidden := range []string{"PRIVATE", "secret@", "raw payload"} {
				if strings.Contains(string(encoded), forbidden) {
					t.Fatal("failure telemetry exposed provider details")
				}
			}
		})
	}
}
