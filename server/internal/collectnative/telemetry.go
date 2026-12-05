package collectnative

import (
	"context"

	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/trace"

	"github.com/githubnext/gh-cao/server/internal/telemetry"
)

func startNativeSpan(ctx context.Context, name string, identity Identity) (context.Context, trace.Span) {
	ctx, span := telemetry.Tracer().Start(ctx, name)
	if identity.Validate() == nil {
		span.SetAttributes(
			attribute.String("cao_dashboard.collection.repository", identity.Repository),
			attribute.Int64("cao_dashboard.collection.installation", identity.InstallationID),
			attribute.Int64("cao_dashboard.collection.run_id", identity.RunID),
			attribute.Int("cao_dashboard.collection.attempt", identity.Attempt),
		)
	}
	return ctx, span
}

func (c Collector) claimRun(ctx context.Context, identity Identity, epoch int64) (claim Claim, err error) {
	ctx, span := startNativeSpan(ctx, telemetry.SpanCollectionClaim, identity)
	defer func() { telemetry.FinishCollectionSpan(span, err) }()
	if epoch > 0 {
		return c.Store.(ScopedStore).ClaimAtEpoch(ctx, identity, epoch, c.claimTTL())
	}
	return c.Store.Claim(ctx, identity, c.claimTTL())
}
