package collect

import (
	"context"
	"errors"
	"strings"
	"time"

	"github.com/githubnext/gh-cao/server/internal/collectnative"
	"github.com/githubnext/gh-cao/server/internal/githubquota"
	"github.com/githubnext/gh-cao/server/internal/logger"
	"github.com/githubnext/gh-cao/server/internal/mining"
)

var lifecycleLog = logger.New("cao:collect:lifecycle")

const (
	defaultLifecycleRefreshInterval = 24 * time.Hour
	defaultLifecycleRefreshBatch    = 25
)

type NativeLifecycleStore interface {
	LifecycleRefreshDue(context.Context, collectnative.EnrollmentScope, time.Time) (bool, error)
	LifecycleRefreshTargets(context.Context, collectnative.EnrollmentScope, time.Time, int) ([]string, bool, error)
	RecordOutcome(context.Context, collectnative.EnrollmentScope, mining.Outcome) error
}

type NativeLifecycleReader interface {
	ReadOutcome(context.Context, int64, mining.Target) (mining.Outcome, githubquota.ResponseQuota, error)
	WorkflowRunQuotaRefresher
}

type NativeLifecycleService struct {
	Store           NativeLifecycleStore
	Client          NativeLifecycleReader
	Quota           RunQuotaService
	QuotaApp        string
	RefreshInterval time.Duration
	BatchSize       int
}

func (s NativeLifecycleService) interval() time.Duration {
	if s.RefreshInterval <= 0 {
		return defaultLifecycleRefreshInterval
	}
	return s.RefreshInterval
}

func (s NativeLifecycleService) batchSize() int {
	if s.BatchSize <= 0 {
		return defaultLifecycleRefreshBatch
	}
	return s.BatchSize
}

func (s NativeLifecycleService) validate() error {
	if s.Store == nil || s.Client == nil || s.Quota == nil || strings.TrimSpace(s.QuotaApp) == "" ||
		s.interval() < time.Hour || s.batchSize() < 1 || s.batchSize() > 100 {
		return collectnative.ErrUnsupported
	}
	return nil
}

func (s NativeLifecycleService) Due(
	ctx context.Context,
	scope collectnative.EnrollmentScope,
	now time.Time,
) (bool, error) {
	if err := s.validate(); err != nil {
		return false, err
	}
	return s.Store.LifecycleRefreshDue(ctx, scope, now.UTC().Add(-s.interval()))
}

func (s NativeLifecycleService) Refresh(
	ctx context.Context,
	scope collectnative.EnrollmentScope,
	force bool,
) (bool, error) {
	if err := s.validate(); err != nil {
		return false, err
	}
	before := lifecycleRefreshCutoff(time.Now(), s.interval(), force)
	targets, more, err := s.Store.LifecycleRefreshTargets(ctx, scope, before, s.batchSize())
	if err != nil {
		return false, err
	}
	for refreshed, raw := range targets {
		target, err := lifecycleTarget(raw, scope)
		if err != nil {
			lifecycleLog.Printf("lifecycle refresh rejected: reason=target_identity refreshed=%d", refreshed)
			return false, err
		}
		reservation, err := reserveCollectionQuota(ctx, s.Quota, s.QuotaApp, scope.InstallationID, s.Client)
		if err != nil {
			return false, err
		}
		outcome, response, readErr := s.Client.ReadOutcome(ctx, scope.InstallationID, target)
		if quotaErr := reconcileCollectionQuota(ctx, s.Quota, reservation.Bucket, reservation, response); quotaErr != nil {
			return false, quotaErr
		}
		if readErr != nil {
			return false, readErr
		}
		if err := requireAuthoritativeOutcome(outcome); err != nil {
			lifecycleLog.Printf("lifecycle refresh rejected: reason=non_authoritative_source refreshed=%d", refreshed)
			return false, err
		}
		if err := s.Store.RecordOutcome(ctx, scope, outcome); err != nil {
			return false, err
		}
	}
	lifecycleLog.Printf("lifecycle refresh completed: refreshed=%d more=%t forced=%t", len(targets), more, force)
	return more, nil
}

// lifecycleRefreshCutoff returns the staleness boundary before which targets
// are re-read; a forced refresh has no boundary and re-reads every target.
func lifecycleRefreshCutoff(now time.Time, interval time.Duration, force bool) time.Time {
	if force {
		return time.Time{}
	}
	return now.UTC().Add(-interval)
}

// lifecycleTarget parses a stored target and requires it to belong to the
// enrollment scope being refreshed.
func lifecycleTarget(raw string, scope collectnative.EnrollmentScope) (mining.Target, error) {
	target, err := mining.ParseTarget(raw)
	if err != nil || target.Repository != scope.Repository {
		return mining.Target{}, collectnative.ErrIdentity
	}
	return target, nil
}

// requireAuthoritativeOutcome rejects an outcome that was not read directly
// from the GitHub API.
func requireAuthoritativeOutcome(outcome mining.Outcome) error {
	if outcome.Source != "github-api" {
		return errors.New("lifecycle refresh requires authoritative GitHub API evidence")
	}
	return nil
}
