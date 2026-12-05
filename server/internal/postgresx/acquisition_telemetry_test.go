package postgresx_test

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

	"github.com/githubnext/gh-cao/server/internal/collectnative"
	"github.com/githubnext/gh-cao/server/internal/postgresx"
	"github.com/githubnext/gh-cao/server/internal/telemetry"
	"github.com/githubnext/gh-cao/server/internal/testutil"
)

func acquisitionSpanExporter(t *testing.T) *tracetest.InMemoryExporter {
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

func TestAcquisitionActivationTelemetryRejectsUnvalidatedIdentity(t *testing.T) {
	exporter := acquisitionSpanExporter(t)
	_, err := (postgresx.Acquisition{}).Activate(t.Context(), postgresx.AcquisitionPublication{
		Identity: collectnative.Identity{Repository: "PRIVATE_TOKEN"},
		Digest:   "PRIVATE_DIGEST",
	})
	if !errors.Is(err, collectnative.ErrIdentity) {
		t.Fatal("invalid activation was not rejected")
	}
	spans := exporter.GetSpans()
	if len(spans) != 1 || spans[0].Name != telemetry.SpanCollectionActivate || spans[0].Status.Code != codes.Error {
		t.Fatalf("invalid activation was not traced: %+v", spans)
	}
	encoded, err := json.Marshal(spans)
	if err != nil || strings.Contains(string(encoded), "PRIVATE") {
		t.Fatal("invalid publication identity leaked into telemetry")
	}
}

func TestAcquisitionActivationTelemetrySeparatesReplayFromMutation(t *testing.T) {
	store := testutil.Postgres(t, t.Context(), "CAO_TEST_POSTGRES_URL")
	acquisition := store.Acquisition()
	identity := acquisitionIdentity()
	if err := acquisition.SetEnrollment(t.Context(), identity.Repository, identity.InstallationID); err != nil {
		t.Fatal(err)
	}
	claim, err := acquisition.Claim(t.Context(), identity, time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	if err := acquisition.Publish(t.Context(), claim, acquisitionEvidence(identity)); err != nil {
		t.Fatal(err)
	}
	publications, err := acquisition.Publications(t.Context(), 1)
	if err != nil || len(publications) != 1 {
		t.Fatalf("missing pending publication: %v", err)
	}
	exporter := acquisitionSpanExporter(t)
	for _, want := range []bool{true, false} {
		changed, err := acquisition.Activate(t.Context(), publications[0])
		if err != nil || changed != want {
			t.Fatalf("activation changed=%v want=%v err=%v", changed, want, err)
		}
	}
	var activated []bool
	for _, span := range exporter.GetSpans() {
		if span.Name != telemetry.SpanCollectionActivate {
			continue
		}
		if span.Status.Code != codes.Ok {
			t.Fatalf("activation span failed: %+v", span)
		}
		for _, attr := range span.Attributes {
			if string(attr.Key) == "cao_dashboard.collection.activated" {
				activated = append(activated, attr.Value.AsBool())
			}
		}
	}
	if len(activated) != 2 || !activated[0] || activated[1] {
		t.Fatalf("telemetry reported duplicate activation: %v", activated)
	}
}
