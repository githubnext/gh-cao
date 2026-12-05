package telemetry

import (
	"context"
	"errors"

	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/codes"
	"go.opentelemetry.io/otel/trace"
)

// FinishCollectionSpan records only bounded outcomes, never operational errors
// whose messages may contain credentials, source bodies or provider URLs.
func FinishCollectionSpan(span trace.Span, err error) {
	outcome := "success"
	if err != nil {
		outcome = "failed"
		if errors.Is(err, context.Canceled) {
			outcome = "canceled"
		} else if errors.Is(err, context.DeadlineExceeded) {
			outcome = "timeout"
		}
		span.SetStatus(codes.Error, "collection operation failed")
	} else {
		span.SetStatus(codes.Ok, "")
	}
	span.SetAttributes(attribute.String("cao_dashboard.collection.outcome", outcome))
	span.End()
}
