package server

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/githubnext/gh-cao/server/internal/livestatus"
	"github.com/githubnext/gh-cao/server/internal/model"
)

// liveRunStatusSourceName is the experimental, non-canonical runtime source
// of webhook-observed run status. It is never persisted as dashboard evidence.
const liveRunStatusSourceName = "live-run-status"

// registerLiveRunStatus adds the live-status listener after the collector so
// collector admission, deduplication and responses are unchanged. Enrollment
// is read from the collector's local scope authority, never from GitHub.
func (a *App) registerLiveRunStatus(reconciler Reconciler) error {
	collector, ok := reconciler.(*Collector)
	if !ok || collector == nil {
		return errors.New("live run status requires the native collector profile for enrollment scope")
	}
	tracker, err := livestatus.New(livestatus.Config{
		State: a.services.State, Leases: a.services.Leases,
		Scope: collector.enrollment.InstallationFor, Notify: a.hub.Notify,
	})
	if err != nil {
		return err
	}
	if _, err := a.Webhooks().Register(livestatus.ListenerName, tracker); err != nil {
		return fmt.Errorf("register live run status: %w", err)
	}
	a.liveRuns = tracker
	return nil
}

func (a *App) liveRunStatusSource(ctx context.Context, allowed bool) (model.Source, error) {
	if !allowed || a.liveRuns == nil {
		return unavailableSource(liveRunStatusSourceName), nil
	}
	view, err := a.liveRuns.Snapshot(ctx)
	if err != nil {
		// Unreadable operational state is unavailable, not an empty live view.
		serverLog.PrintfContext(ctx, "live run status snapshot unavailable")
		return unavailableSource(liveRunStatusSourceName), nil //nolint:nilerr // reported as unavailable source metadata
	}
	now := time.Now().UTC()
	rows := make([]model.Row, 0, len(view.Runs))
	for _, run := range view.Runs {
		row := model.Row{
			"repository": run.Repository, "workflow-path": run.WorkflowPath, "run-id": run.RunID,
			"attempt": int64(run.Attempt), "status": run.Status, "observed-at": run.ObservedAt,
			"stale": view.Stale(run, now),
		}
		for field, value := range map[string]string{
			"workflow": run.Workflow, "conclusion": run.Conclusion, "event": run.Event,
			"head-branch": run.HeadBranch, "url": run.URL, "run-started-at": run.RunStartedAt,
			"updated-at": run.UpdatedAt,
		} {
			if value != "" {
				row[field] = value
			}
		}
		rows = append(rows, row)
	}
	freshness := "fresh"
	if view.Degraded != "" {
		freshness = "degraded"
	}
	metadata := model.Metadata{
		"source-id": liveRunStatusSourceName, "source-kind": "runtime", "evidence-class": "live-webhook",
		"as-of": now.Format(time.RFC3339Nano), "retrieved-at": now.Format(time.RFC3339Nano),
		"availability": "available", "freshness": freshness,
		// Webhook coverage cannot prove that every run or transition was
		// delivered, so live status is never complete audit evidence.
		"completeness": "partial",
	}
	if view.CoverageSince != "" {
		metadata["coverage-since"] = view.CoverageSince
	}
	if view.Degraded != "" {
		metadata["last-unapplied-at"] = view.Degraded
	}
	return model.Source{Source: liveRunStatusSourceName, Rows: rows, Metadata: metadata}, nil
}
