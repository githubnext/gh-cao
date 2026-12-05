package server

import (
	"context"
	"io"
	"os"
	"time"

	"github.com/githubnext/gh-cao/server/internal/model"
)

const configurationPolicySourceName = "configuration-policy"

// configurationPolicySource serves the reviewed control policy bytes for the
// Settings page. It is administrator-only and read live from the configured
// policy path, so it never widens authority and is never cached or persisted.
// A missing, unreadable or oversized policy is an honest unavailable source.
func (a *App) configurationPolicySource(ctx context.Context, allowed bool) model.Source {
	if !allowed {
		return unavailableSource(configurationPolicySourceName)
	}
	path := configuredHostPolicyPath()
	// #nosec G304 -- the operator explicitly configures the reviewed policy path.
	file, err := os.Open(path)
	if err != nil {
		serverLog.PrintfContext(ctx, "configuration policy unavailable")
		return unavailableSource(configurationPolicySourceName)
	}
	defer func() { _ = file.Close() }()
	data, err := io.ReadAll(io.LimitReader(file, maxHostPolicyBytes+1))
	if err != nil || len(data) > maxHostPolicyBytes {
		serverLog.PrintfContext(ctx, "configuration policy unreadable")
		return unavailableSource(configurationPolicySourceName)
	}
	now := time.Now().UTC().Format(time.RFC3339Nano)
	return model.Source{
		Source: configurationPolicySourceName,
		Rows:   []model.Row{{"path": ".github/workflows/cao.json", "raw": string(data)}},
		Metadata: model.Metadata{
			"source-id": configurationPolicySourceName, "source-kind": "runtime",
			"as-of": now, "retrieved-at": now, "availability": "available",
			"completeness": "complete", "freshness": "fresh",
		},
	}
}
