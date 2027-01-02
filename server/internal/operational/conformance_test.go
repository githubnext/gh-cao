package operational_test

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"math"
	"math/bits"
	"os"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/githubnext/gh-cao/server/internal/operational"
	"github.com/githubnext/gh-cao/server/internal/operational/memory"
	"github.com/githubnext/gh-cao/server/internal/operational/postgres"
	"github.com/githubnext/gh-cao/server/internal/redisx"
)

func TestAdapters(t *testing.T) {
	factories := map[string]func(*testing.T) operational.Store{
		"memory": func(t *testing.T) operational.Store {
			t.Helper()
			store, err := memory.New(memory.Config{})
			if err != nil {
				t.Fatal(err)
			}
			t.Cleanup(func() { _ = store.Close() })
			return store
		},
		"postgres": func(t *testing.T) operational.Store {
			t.Helper()
			url := os.Getenv("POSTGRES_URL")
			if url == "" {
				t.Skip("POSTGRES_URL is required for real PostgreSQL conformance")
			}
			var nonce [16]byte
			if _, err := rand.Read(nonce[:]); err != nil {
				t.Fatal(err)
			}
			store, err := postgres.New(t.Context(), url, "operational-conformance-"+hex.EncodeToString(nonce[:]), postgres.Config{})
			if err != nil {
				t.Fatal(err)
			}
			t.Cleanup(func() {
				ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
				defer cancel()
				if err := store.DeleteNamespace(ctx); err != nil {
					t.Error(err)
				}
				_ = store.Close()
			})
			return store
		},
		"redis": func(t *testing.T) operational.Store {
			t.Helper()
			url := os.Getenv("REDIS_URL")
			if url == "" {
				t.Skip("REDIS_URL is required for real Redis conformance")
			}
			client, err := redisx.New(url)
			if err != nil {
				t.Fatal(err)
			}
			var nonce [16]byte
			if _, err := rand.Read(nonce[:]); err != nil {
				t.Fatal(err)
			}
			store := redisx.NewStore(client, "operational-conformance-"+hex.EncodeToString(nonce[:]))
			if err := store.InitializeDisposableCaches(t.Context()); err != nil {
				t.Fatal(err)
			}
			t.Cleanup(func() { _ = store.Close() })
			return store
		},
	}
	for name, factory := range factories {
		t.Run(name, func(t *testing.T) { conformance(t, factory(t)) })
	}
}

// second returns the error from a two-value call.
func second[T any](_ T, err error) error { return err }

func second3(_ []string, _ string, err error) error { return err }

func conformance(t *testing.T, store operational.Store) {
	t.Helper()
	ctx := t.Context()
	services := store.OperationalServices()
	if err := operational.ValidateOperationalServices(store.Capabilities(), services, operational.Requirements{
		SingleProcess: true, AllowVolatile: true, OAuth: true, Collection: true,
	}); err != nil {
		t.Fatal(err)
	}
	t.Run("ingestion-health-events-reject-invalid-input", func(t *testing.T) {
		metrics := services.IngestionMetrics
		valid := time.Date(2026, 9, 29, 1, 0, 0, 0, time.UTC)
		if err := metrics.RecordIngestionHealthEvent(ctx, "success", "", valid); err != nil {
			t.Fatal(err)
		}
		rejected := map[string]error{
			"zero time":            metrics.RecordIngestionHealthEvent(ctx, "success", "", time.Time{}),
			"zero failure time":    metrics.RecordIngestionHealthEvent(ctx, "failure", "collection", time.Time{}),
			"unknown event":        metrics.RecordIngestionHealthEvent(ctx, "other", "", valid),
			"unknown failure code": metrics.RecordIngestionHealthEvent(ctx, "failure", "token=secret", valid),
			"failure without code": metrics.RecordIngestionHealthEvent(ctx, "failure", "", valid),
			"success with code":    metrics.RecordIngestionHealthEvent(ctx, "success", "collection", valid),
			"webhook with code":    metrics.RecordIngestionHealthEvent(ctx, "webhook", "collection", valid),
			"unknown counter":      metrics.IncrementIngestionCounter(ctx, "unknown"),
			"empty counter":        metrics.IncrementIngestionCounter(ctx, ""),
		}
		for label, err := range rejected {
			if err == nil {
				t.Errorf("%s was accepted", label)
			}
		}
		_, events, err := metrics.IngestionHealth(ctx)
		if err != nil || events["lastSuccessAt"] != "2026-09-29T01:00:00Z" {
			t.Fatalf("rejected events changed health state: %v, %v", events, err)
		}
		if _, ok := events["lastFailureAt"]; ok {
			t.Fatalf("rejected failure was recorded: %v", events)
		}
	})
	t.Run("session-cas-and-logout", func(t *testing.T) {
		sessions := services.Sessions
		if err := sessions.PutSession(ctx, "session", "encrypted-original", time.Hour, ""); err != nil {
			t.Fatal(err)
		}
		saved, err := sessions.CompareSession(ctx, "session", "encrypted-original", "encrypted-refresh", time.Hour, "")
		if err != nil || !saved {
			t.Fatalf("refresh: %t, %v", saved, err)
		}
		if _, err := services.SessionInvalidator.InvalidateSession(ctx, "session", "encrypted-original", ""); !errors.Is(err, operational.ErrConflict) {
			t.Fatalf("stale logout: %v", err)
		}
		value, err := services.SessionInvalidator.InvalidateSession(ctx, "session", "encrypted-refresh", "")
		if err != nil || value != "encrypted-refresh" {
			t.Fatalf("stage: %q, %v", value, err)
		}
		saved, err = sessions.CompareSession(ctx, "session", "encrypted-refresh", "resurrected", time.Hour, "")
		if err != nil || saved {
			t.Fatalf("resurrected: %t, %v", saved, err)
		}
		if err := services.Revocations.QueueRevocation(ctx, "session", "newer-encrypted", ""); err != nil {
			t.Fatal(err)
		}
		if err := services.Revocations.CompleteRevocation(ctx, "session", value, ""); err != nil {
			t.Fatal(err)
		}
		record, err := services.Revocations.PendingRevocation(ctx, "")
		if err != nil || record.Value != "newer-encrypted" {
			t.Fatalf("stale completion: %#v, %v", record, err)
		}
		if err := services.Revocations.CompleteRevocation(ctx, "session", record.Value, ""); err != nil {
			t.Fatal(err)
		}
	})
	t.Run("session-and-revocation-reject-invalid-input", func(t *testing.T) {
		sessions, invalidator, revocations := services.Sessions, services.SessionInvalidator, services.Revocations
		invalid := map[string]string{
			"empty": "", "blank": " ", "NUL": "a\x00b", "oversized": strings.Repeat("n", 1025),
		}
		for label, id := range invalid {
			rejected := map[string]error{
				"PutSession":         sessions.PutSession(ctx, id, "sealed", time.Hour, ""),
				"SessionRecord":      second(sessions.SessionRecord(ctx, id)),
				"CompareSession":     second(sessions.CompareSession(ctx, id, "sealed", "next", time.Hour, "")),
				"DeleteSession":      sessions.DeleteSession(ctx, id),
				"InvalidateSession":  second(invalidator.InvalidateSession(ctx, id, "", "")),
				"QueueRevocation":    revocations.QueueRevocation(ctx, id, "sealed", ""),
				"CompleteRevocation": revocations.CompleteRevocation(ctx, id, "sealed", ""),
			}
			for method, err := range rejected {
				if err == nil {
					t.Errorf("%s accepted %s identity", method, label)
				}
			}
		}
		for label, namespace := range map[string]string{"NUL": "a\x00", "oversized": strings.Repeat("n", 1025)} {
			rejected := map[string]error{
				"PutSession":         sessions.PutSession(ctx, "namespace-session", "sealed", time.Hour, namespace),
				"CompareSession":     second(sessions.CompareSession(ctx, "namespace-session", "sealed", "next", time.Hour, namespace)),
				"InvalidateSession":  second(invalidator.InvalidateSession(ctx, "namespace-session", "", namespace)),
				"QueueRevocation":    revocations.QueueRevocation(ctx, "namespace-session", "sealed", namespace),
				"PendingRevocation":  second(revocations.PendingRevocation(ctx, namespace)),
				"CompleteRevocation": revocations.CompleteRevocation(ctx, "namespace-session", "sealed", namespace),
			}
			for method, err := range rejected {
				if err == nil {
					t.Errorf("%s accepted %s namespace", method, label)
				}
			}
		}
		rejected := map[string]error{
			"PutSession empty value":      sessions.PutSession(ctx, "invalid-value", "", time.Hour, ""),
			"PutSession zero TTL":         sessions.PutSession(ctx, "invalid-value", "sealed", 0, ""),
			"PutSession sub-millisecond":  sessions.PutSession(ctx, "invalid-value", "sealed", time.Microsecond, ""),
			"CompareSession empty value":  second(sessions.CompareSession(ctx, "invalid-value", "sealed", "", time.Hour, "")),
			"CompareSession zero TTL":     second(sessions.CompareSession(ctx, "invalid-value", "sealed", "next", 0, "")),
			"QueueRevocation empty value": revocations.QueueRevocation(ctx, "invalid-value", "", ""),
		}
		for label, err := range rejected {
			if err == nil {
				t.Errorf("%s was accepted", label)
			}
		}
		if value, err := sessions.SessionRecord(ctx, "invalid-value"); err != nil || value != "" {
			t.Fatalf("rejected input created a session: %q, %v", value, err)
		}
		if record, err := revocations.PendingRevocation(ctx, ""); err != nil || record != (operational.Revocation{}) {
			t.Fatalf("rejected input staged a revocation: %#v, %v", record, err)
		}
	})
	t.Run("atomic-delivery-capacity", func(t *testing.T) {
		queue := services.Queue
		if err := queue.EnsureQueue(ctx, "admission", "workers"); err != nil {
			t.Fatal(err)
		}
		request := operational.DeliveryRequest{
			Delivery: "same-delivery", DeliveryTTL: time.Hour,
			EnqueueRequest: operational.EnqueueRequest{
				Queue: "admission", Delayed: "delayed-admission", Capacity: 1,
				Fields: operational.TaskFields{Repository: "octo/repo", Task: "{}"},
			},
		}
		var admitted atomic.Int64
		var wg sync.WaitGroup
		for range 32 {
			wg.Go(func() {
				result, err := services.Admission.AdmitDelivery(ctx, request)
				if err != nil {
					t.Error(err)
					return
				}
				if result == operational.DeliveryEnqueued {
					admitted.Add(1)
				}
			})
		}
		wg.Wait()
		if admitted.Load() != 1 {
			t.Fatalf("admissions = %d", admitted.Load())
		}
		request.Delivery = "retryable-delivery"
		if _, err := services.Admission.AdmitDelivery(ctx, request); !errors.Is(err, operational.ErrCapacity) {
			t.Fatalf("capacity: %v", err)
		}
		messages, err := queue.ReadTasks(ctx, operational.QueueRead{Queue: "admission", Group: "workers", Consumer: "one", Count: 1})
		if err != nil || len(messages) != 1 {
			t.Fatalf("read: %#v, %v", messages, err)
		}
		if err := queue.CompleteTask(ctx, "admission", "workers", messages[0].ID); err != nil {
			t.Fatal(err)
		}
		result, err := services.Admission.AdmitDelivery(ctx, request)
		if err != nil || result != operational.DeliveryEnqueued {
			t.Fatalf("capacity consumed delivery: %d, %v", result, err)
		}
	})
	t.Run("delay-and-ownership", func(t *testing.T) {
		queue := services.Queue
		if err := queue.EnsureQueue(ctx, "retry", "workers"); err != nil {
			t.Fatal(err)
		}
		enqueued, err := queue.EnqueueTask(ctx, operational.EnqueueRequest{Queue: "retry", Capacity: 5, Fields: operational.TaskFields{Repository: "octo/retry", Task: "{}"}})
		if err != nil || !enqueued {
			t.Fatalf("enqueue: %t, %v", enqueued, err)
		}
		read := operational.QueueRead{Queue: "retry", Group: "workers", Consumer: "one", Count: 1}
		messages, err := queue.ReadTasks(ctx, read)
		if err != nil || len(messages) != 1 {
			t.Fatalf("read: %#v, %v", messages, err)
		}
		now := time.Now()
		if err := queue.ReplaceTask(ctx, operational.Replacement{
			Source: "retry", Group: "workers", ID: messages[0].ID, Destination: "retry",
			Delayed: "delayed-retry", Due: now.Add(time.Hour), Fields: messages[0].Fields,
		}); err != nil {
			t.Fatal(err)
		}
		depth, err := queue.DelayedDepth(ctx, "delayed-retry")
		if err != nil || depth != 1 {
			t.Fatalf("delayed: %d, %v", depth, err)
		}
		promoted, err := queue.PromoteTasks(ctx, "delayed-retry", "retry", now, 1)
		if err != nil || promoted != 0 {
			t.Fatalf("early promotion: %d, %v", promoted, err)
		}
		promoted, err = queue.PromoteTasks(ctx, "delayed-retry", "retry", now.Add(2*time.Hour), 1)
		if err != nil || promoted != 1 {
			t.Fatalf("promotion: %d, %v", promoted, err)
		}
		lock := services.Leases
		acquired, err := lock.TryLock(ctx, "owned", "one", time.Hour)
		if err != nil || !acquired {
			t.Fatalf("lock: %t, %v", acquired, err)
		}
		if renewed, err := lock.RenewLock(ctx, "owned", "wrong", time.Hour); err != nil || renewed {
			t.Fatalf("stale renew: %t, %v", renewed, err)
		}
		if err := lock.Unlock(ctx, "owned", "wrong"); err != nil {
			t.Fatal(err)
		}
		if held, err := lock.LockHeld(ctx, "owned"); err != nil || !held {
			t.Fatalf("stale release: %t, %v", held, err)
		}
	})
	t.Run("quota-and-cancellation", func(t *testing.T) {
		quota := services.GitHubQuota
		now := time.Now().UTC()
		bucket := "github-app-1:installation-1:core"
		admission, _, _, err := quota.ReserveGitHubQuota(ctx, bucket, "unknown", 1, 10, time.Minute)
		if err != nil || admission != operational.GitHubQuotaUnknown {
			t.Fatalf("unknown quota: %d, %v", admission, err)
		}
		_, _, _, err = quota.ObserveGitHubQuota(ctx, bucket, operational.GitHubQuotaObservation{
			Limit: 5000, Remaining: 4000, ObservedAt: now, ResetAt: now.Add(time.Hour),
		}, "")
		if err != nil {
			t.Fatal(err)
		}
		admission, _, _, err = quota.ReserveGitHubQuota(ctx, bucket, "reserved", 1, 10, time.Minute)
		if err != nil || admission != operational.GitHubQuotaAdmitted {
			t.Fatalf("reservation: %d, %v", admission, err)
		}
		canceled, cancel := context.WithCancel(ctx)
		cancel()
		if err := services.Health.Ping(canceled); !errors.Is(err, context.Canceled) {
			t.Fatalf("canceled operation: %v", err)
		}
	})
	t.Run("noop-quota-mutations-retain-no-state", func(t *testing.T) {
		quota, health := services.GitHubQuota, services.Health
		before, err := health.Health(ctx)
		if err != nil {
			t.Fatal(err)
		}
		released, state, err := quota.ReleaseGitHubQuota(ctx, "github-app-1:noop-release:core", "missing")
		if err != nil || released || state.Known {
			t.Fatalf("release unknown bucket: %t, %+v, %v", released, state, err)
		}
		state, err = quota.UnparkGitHubQuota(ctx, "github-app-1:noop-unpark:core")
		if err != nil || state.Known || !state.ParkedUntil.IsZero() {
			t.Fatalf("unpark unknown bucket: %+v, %v", state, err)
		}
		after, err := health.Health(ctx)
		if err != nil || after.Entries != before.Entries {
			t.Fatalf("no-op quota mutations retained state: entries %d -> %d, %v", before.Entries, after.Entries, err)
		}
	})
	t.Run("quota-rejects-non-positive-epoch-times", func(t *testing.T) {
		quota := services.GitHubQuota
		bucket := "github-app-1:epoch-times:core"
		now := time.Now().UTC()
		epoch := time.UnixMilli(0).UTC()
		before := time.UnixMilli(-1).UTC()
		for name, observation := range map[string]operational.GitHubQuotaObservation{
			"epoch reset":        {Limit: 5000, Remaining: 4000, ResetAt: epoch},
			"pre-epoch reset":    {Limit: 5000, Remaining: 4000, ResetAt: before},
			"pre-epoch observed": {Limit: 5000, Remaining: 4000, ResetAt: now.Add(time.Hour), ObservedAt: before},
		} {
			if _, _, _, err := quota.ObserveGitHubQuota(ctx, bucket, observation, ""); err == nil {
				t.Fatalf("%s observation error = %v, want rejection", name, err)
			}
		}
		for name, until := range map[string]time.Time{"epoch": epoch, "pre-epoch": before} {
			if _, _, err := quota.ParkGitHubQuota(ctx, bucket, until, "backoff"); err == nil {
				t.Fatalf("%s parking error = %v, want rejection", name, err)
			}
		}
		state, err := quota.GitHubQuotaSnapshot(ctx, bucket)
		if err != nil || state.Known || !state.ParkedUntil.IsZero() || !state.ResetAt.IsZero() {
			t.Fatalf("rejected quota writes changed state: %+v, %v", state, err)
		}
	})
	t.Run("request-limiter-rejects-invalid-arguments", func(t *testing.T) {
		limiter := services.RequestLimiter
		const name = "limiter-invalid-arguments"
		limit := func(_ operational.RateLimitResult, err error) error { return err }
		rejected := map[string]error{
			"empty name":      limit(limiter.TakeRateLimitTokens(ctx, "", 3, time.Hour, 1)),
			"blank name":      limit(limiter.TakeRateLimitTokens(ctx, " ", 3, time.Hour, 1)),
			"NUL name":        limit(limiter.TakeRateLimitTokens(ctx, "a\x00b", 3, time.Hour, 1)),
			"oversized name":  limit(limiter.TakeRateLimitTokens(ctx, strings.Repeat("n", 1025), 3, time.Hour, 1)),
			"zero capacity":   limit(limiter.TakeRateLimitTokens(ctx, name, 0, time.Hour, 1)),
			"zero cost":       limit(limiter.TakeRateLimitTokens(ctx, name, 3, time.Hour, 0)),
			"cost > capacity": limit(limiter.TakeRateLimitTokens(ctx, name, 3, time.Hour, 4)),
			"sub-ms period":   limit(limiter.TakeRateLimitTokens(ctx, name, 3, time.Microsecond, 1)),
			"huge period":     limit(limiter.TakeRateLimitTokens(ctx, name, 3, time.Duration(math.MaxInt64), 1)),
			"single empty":    limit(limiter.TakeRateLimitToken(ctx, "", 3, time.Hour)),
		}
		if bits.UintSize == 64 {
			rejected["oversized capacity"] = limit(limiter.TakeRateLimitTokens(ctx, name, int(1<<40+1), time.Hour, 1))
		}
		for label, err := range rejected {
			if err == nil {
				t.Errorf("%s was accepted", label)
			}
		}
		result, err := limiter.TakeRateLimitTokens(ctx, name, 3, time.Hour, 1)
		if err != nil || !result.Allowed || result.Remaining != 2 {
			t.Fatalf("rejected requests changed bucket state: %+v, %v", result, err)
		}
	})
	t.Run("in-flight-blocking-read-cancellation", func(t *testing.T) {
		queue := services.Queue
		if err := queue.EnsureQueue(ctx, "cancel-blocking-read", "workers"); err != nil {
			t.Fatal(err)
		}
		readCtx, cancel := context.WithCancel(ctx)
		defer cancel()
		done := make(chan error, 1)
		go func() {
			_, err := queue.ReadTasks(readCtx, operational.QueueRead{
				Queue: "cancel-blocking-read", Group: "workers", Consumer: "one",
				Count: 1, Block: 10 * time.Second,
			})
			done <- err
		}()
		time.Sleep(50 * time.Millisecond)
		cancel()
		select {
		case err := <-done:
			if !errors.Is(err, context.Canceled) {
				t.Fatalf("in-flight cancellation: %v", err)
			}
		case <-time.After(time.Second):
			t.Fatal("blocking read ignored cancellation")
		}
		if err := services.Health.Ping(ctx); err != nil {
			t.Fatalf("cancellation poisoned subsequent operations: %v", err)
		}
	})
	t.Run("query-cache-digest-is-case-insensitive", func(t *testing.T) {
		cache := services.Cache
		sum := sha256.Sum256([]byte("case-insensitive-query"))
		lower := hex.EncodeToString(sum[:])
		upper := strings.ToUpper(lower)
		stored, _, err := cache.CacheQueryResult(ctx, upper, []byte("first"), 1<<10, 1<<20)
		if err != nil || !stored {
			t.Fatalf("store upper-case digest: %t, %v", stored, err)
		}
		for _, key := range []string{lower, upper} {
			if value, _, err := cache.CachedQueryResult(ctx, key, 1<<10, 1<<20); err != nil || string(value) != "first" {
				t.Fatalf("read %q: %q, %v", key, value, err)
			}
		}
		if _, stats, err := cache.CacheQueryResult(ctx, lower, []byte("second"), 1<<10, 1<<20); err != nil || stats.Entries != 1 {
			t.Fatalf("replacement duplicated the identity: %+v, %v", stats, err)
		}
		if _, _, err := cache.CachedQueryResult(ctx, "not-a-digest", 1<<10, 1<<20); err == nil {
			t.Fatal("malformed digest was accepted")
		}
	})
	t.Run("focused-cache-limits-state-and-metadata", func(t *testing.T) {
		cache := services.Cache
		if err := cache.CacheInventoryBuild(ctx, "reviewed-source", []byte("inventory"), time.Hour); err != nil {
			t.Fatal(err)
		}
		if value, err := cache.CachedInventoryBuild(ctx, "reviewed-source"); err != nil || string(value) != "inventory" {
			t.Fatalf("inventory build cache: %q, %v", value, err)
		}
		if value, err := cache.CachedInventoryBuild(ctx, "other-source"); err != nil || value != nil {
			t.Fatalf("inventory cache crossed source identities: %q, %v", value, err)
		}
		if err := cache.CacheInventoryBuild(ctx, "reviewed-source", []byte("inventory"), 0); err == nil {
			t.Fatal("inventory cache accepted a non-expiring entry")
		}
		if err := cache.CacheMarketplaceRegistry(ctx, "registry", "generation", []byte("cached"), time.Hour); err != nil {
			t.Fatal(err)
		}
		if value, err := cache.CachedMarketplaceRegistry(ctx, "registry", "generation"); err != nil || string(value) != "cached" {
			t.Fatalf("cache: %q, %v", value, err)
		}
		limit, err := services.RequestLimiter.TakeRateLimitTokens(ctx, "requests", 3, time.Hour, 2)
		if err != nil || !limit.Allowed || limit.Remaining != 1 {
			t.Fatalf("request limit: %+v, %v", limit, err)
		}
		limit, err = services.RequestLimiter.TakeRateLimitTokens(ctx, "requests", 3, time.Hour, 2)
		if err != nil || limit.Allowed {
			t.Fatalf("exhausted request limit: %+v, %v", limit, err)
		}
		if err := services.State.SetOperationalState(ctx, "checkpoint", []byte("saved")); err != nil {
			t.Fatal(err)
		}
		if value, err := services.State.OperationalState(ctx, "checkpoint"); err != nil || string(value) != "saved" {
			t.Fatalf("state: %q, %v", value, err)
		}
		if _, err := services.Collection.AddMembers(ctx, "enrollment", "octo/repo"); err != nil {
			t.Fatal(err)
		}
		if present, err := services.Collection.HasMember(ctx, "enrollment", "octo/repo"); err != nil || !present {
			t.Fatalf("metadata: %t, %v", present, err)
		}
		reset := time.Now().Add(time.Hour).Unix()
		if err := services.RateLimits.ObserveRateLimit(ctx, "legacy-budget", "installation", 30, reset); err != nil {
			t.Fatal(err)
		}
		result, err := services.RateLimits.ReserveRateLimit(ctx, "legacy-budget", "installation", 10, 5, time.Now().Unix())
		if err != nil || result != 0 {
			t.Fatalf("rate-limit state: %d, %v", result, err)
		}
		if value, err := services.Collection.ReadAttribute(ctx, "legacy-budget", "installation"); err != nil || value == "" {
			t.Fatalf("rate-limit metadata: %q, %v", value, err)
		}
		if err := services.IngestionMetrics.IncrementIngestionCounter(ctx, "webhookReceived"); err != nil {
			t.Fatal(err)
		}
		if counters, _, err := services.IngestionMetrics.IngestionHealth(ctx); err != nil || counters["webhookReceived"] != 1 {
			t.Fatalf("metrics: %v, %v", counters, err)
		}
		for _, name := range []string{"adxExported", "adxFailure", "adxGap"} {
			if err := services.IngestionMetrics.IncrementIngestionCounter(ctx, name); err != nil {
				t.Fatal(err)
			}
			if counters, _, err := services.IngestionMetrics.IngestionHealth(ctx); err != nil || counters[name] != 1 {
				t.Fatalf("ADX metrics: %v, %v", counters, err)
			}
		}
		if err := services.Backend.Maintain(ctx); err != nil {
			t.Fatal(err)
		}
		if health, err := services.Health.Health(ctx); err != nil || !health.Ready {
			t.Fatalf("health: %+v, %v", health, err)
		}
	})
	t.Run("legacy-budget-rejects-noncanonical-values", func(t *testing.T) {
		const unknown = 3
		for field, value := range map[string]string{
			"plus-sign":   "+5|0|0",
			"whitespace":  " 5|0|0",
			"extra-field": "5|0|0|0",
			"missing":     "5|0",
			"empty-part":  "5||0",
		} {
			if err := services.Collection.WriteAttribute(ctx, "legacy-noncanonical", field, value); err != nil {
				t.Fatal(err)
			}
			result, err := services.RateLimits.ReserveRateLimit(ctx, "legacy-noncanonical", field, 0, 1, time.Now().Unix())
			if err != nil || result != unknown {
				t.Fatalf("%s: reserve %q = %d, %v", field, value, result, err)
			}
		}
		if err := services.Collection.WriteAttribute(ctx, "legacy-noncanonical", "canonical", "5|0|0"); err != nil {
			t.Fatal(err)
		}
		if result, err := services.RateLimits.ReserveRateLimit(ctx, "legacy-noncanonical", "canonical", 0, 1, time.Now().Unix()); err != nil || result != 0 {
			t.Fatalf("canonical reserve = %d, %v", result, err)
		}
	})
	t.Run("legacy-budget-rejects-invalid-arguments", func(t *testing.T) {
		const name, field = "legacy-invalid-arguments", "installation"
		limits := services.RateLimits
		if err := services.Collection.WriteAttribute(ctx, name, field, "5|0|0"); err != nil {
			t.Fatal(err)
		}
		now := time.Now().Unix()
		rejected := map[string]error{
			"reserve negative floor": second(limits.ReserveRateLimit(ctx, name, field, -1, 1, now)),
			"reserve zero cost":      second(limits.ReserveRateLimit(ctx, name, field, 0, 0, now)),
			"reserve negative cost":  second(limits.ReserveRateLimit(ctx, name, field, 0, -1, now)),
			"reserve zero now":       second(limits.ReserveRateLimit(ctx, name, field, 0, 1, 0)),
			"reserve negative now":   second(limits.ReserveRateLimit(ctx, name, field, 0, 1, -1)),
			"reserve empty name":     second(limits.ReserveRateLimit(ctx, "", field, 0, 1, now)),
			"reserve empty field":    second(limits.ReserveRateLimit(ctx, name, " ", 0, 1, now)),
			"observe negative":       limits.ObserveRateLimit(ctx, name, field, -1, now),
			"observe negative reset": limits.ObserveRateLimit(ctx, name, field, 1, -1),
			"observe empty name":     limits.ObserveRateLimit(ctx, "", field, 1, now),
			"observe empty field":    limits.ObserveRateLimit(ctx, name, "", 1, now),
			"park negative":          limits.ParkRateLimit(ctx, name, field, -1),
			"park empty name":        limits.ParkRateLimit(ctx, " ", field, now),
			"park empty field":       limits.ParkRateLimit(ctx, name, "", now),
		}
		if bits.UintSize == 64 {
			const oversized = int(1<<40 + 1)
			rejected["reserve oversized cost"] = second(limits.ReserveRateLimit(ctx, name, field, 0, oversized, now))
			rejected["observe oversized"] = limits.ObserveRateLimit(ctx, name, field, oversized, now)
		}
		for label, err := range rejected {
			if err == nil {
				t.Errorf("%s was accepted", label)
			}
		}
		if value, err := services.Collection.ReadAttribute(ctx, name, field); err != nil || value != "5|0|0" {
			t.Fatalf("rejected rate-limit writes changed state: %q, %v", value, err)
		}
	})
	t.Run("transfer-owners-validation-and-duplicates", func(t *testing.T) {
		collection := services.Collection
		if err := collection.WriteAttribute(ctx, "transfer-owners", "octo/a", "1"); err != nil {
			t.Fatal(err)
		}
		if _, err := collection.AddMembers(ctx, "transfer:1:repos", "octo/a"); err != nil {
			t.Fatal(err)
		}
		for name, call := range map[string]func() (int, error){
			"zero installation": func() (int, error) {
				return collection.TransferOwners(ctx, "transfer-owners", "transfer:", ":repos", 0, []string{"octo/a"})
			},
			"negative installation": func() (int, error) {
				return collection.TransferOwners(ctx, "transfer-owners", "transfer:", ":repos", -3, []string{"octo/a"})
			},
			"blank repository": func() (int, error) {
				return collection.TransferOwners(ctx, "transfer-owners", "transfer:", ":repos", 2, []string{"octo/a", " "})
			},
			"blank owners name": func() (int, error) {
				return collection.TransferOwners(ctx, " ", "transfer:", ":repos", 2, []string{"octo/a"})
			},
		} {
			if transferred, err := call(); err == nil || transferred != 0 {
				t.Fatalf("%s: transferred %d, error %v; want rejection", name, transferred, err)
			}
			if owner, err := collection.ReadAttribute(ctx, "transfer-owners", "octo/a"); err != nil || owner != "1" {
				t.Fatalf("%s changed ownership: %q, %v", name, owner, err)
			}
			if present, err := collection.HasMember(ctx, "transfer:1:repos", "octo/a"); err != nil || !present {
				t.Fatalf("%s changed membership: %t, %v", name, present, err)
			}
		}
		transferred, err := collection.TransferOwners(ctx, "transfer-owners", "transfer:", ":repos", 2, []string{"octo/a", "octo/a"})
		if err != nil || transferred != 1 {
			t.Fatalf("duplicate repository transfer: %d, %v", transferred, err)
		}
		if owner, err := collection.ReadAttribute(ctx, "transfer-owners", "octo/a"); err != nil || owner != "2" {
			t.Fatalf("owner: %q, %v", owner, err)
		}
		if present, err := collection.HasMember(ctx, "transfer:1:repos", "octo/a"); err != nil || present {
			t.Fatalf("old membership: %t, %v", present, err)
		}
	})
	t.Run("collection-metadata-rejects-invalid-arguments", func(t *testing.T) {
		collection := services.Collection
		if added, err := collection.AddMembers(ctx, "invalid-set", "kept"); err != nil || added != 1 {
			t.Fatalf("seed member: %d, %v", added, err)
		}
		if err := collection.WriteAttribute(ctx, "invalid-attrs", "kept", "value"); err != nil {
			t.Fatal(err)
		}
		oversized := strings.Repeat("n", 1025)
		rejected := map[string]error{
			"add blank set":       second(collection.AddMembers(ctx, " ", "member")),
			"add blank member":    second(collection.AddMembers(ctx, "invalid-set", "added", " ")),
			"add oversized":       second(collection.AddMembers(ctx, "invalid-set", oversized)),
			"remove blank member": collection.RemoveMembers(ctx, "invalid-set", "kept", " "),
			"has blank member":    second(collection.HasMember(ctx, "invalid-set", " ")),
			"count blank set":     second(collection.MemberCount(ctx, " ")),
			"scan blank set":      second3(collection.ScanMembers(ctx, " ", "", 10)),
			"scan zero count":     second3(collection.ScanMembers(ctx, "invalid-set", "", 0)),
			"scan negative count": second3(collection.ScanMembers(ctx, "invalid-set", "", -1)),
			"scan text cursor":    second3(collection.ScanMembers(ctx, "invalid-set", "next", 10)),
			"scan signed cursor":  second3(collection.ScanMembers(ctx, "invalid-set", "-1", 10)),
			"write blank field":   collection.WriteAttribute(ctx, "invalid-attrs", " ", "value"),
			"read blank field":    second(collection.ReadAttribute(ctx, "invalid-attrs", " ")),
			"delete blank field":  collection.DeleteAttribute(ctx, "invalid-attrs", " "),
		}
		for name, err := range rejected {
			if err == nil {
				t.Errorf("%s was accepted", name)
			}
		}
		if count, err := collection.MemberCount(ctx, "invalid-set"); err != nil || count != 1 {
			t.Fatalf("rejected input changed membership: %d, %v", count, err)
		}
		if present, err := collection.HasMember(ctx, "invalid-set", "added"); err != nil || present {
			t.Fatalf("partial add retained a member: %t, %v", present, err)
		}
		if present, err := collection.HasMember(ctx, "invalid-set", "kept"); err != nil || !present {
			t.Fatalf("rejected remove changed membership: %t, %v", present, err)
		}
		if value, err := collection.ReadAttribute(ctx, "invalid-attrs", "kept"); err != nil || value != "value" {
			t.Fatalf("rejected input changed attribute: %q, %v", value, err)
		}
	})
	t.Run("coordination-rejects-invalid-names-and-ttls", func(t *testing.T) {
		leases, state, deliveries := services.Leases, services.State, services.Deliveries
		lock := func(ok bool, err error) error { return err }
		for label, name := range map[string]string{
			"empty": "", "blank": " ", "NUL": "a\x00b", "oversized": strings.Repeat("n", 1025),
		} {
			rejected := map[string]error{
				"TryLock":                    lock(leases.TryLock(ctx, name, "owner", time.Hour)),
				"RenewLock":                  lock(leases.RenewLock(ctx, name, "owner", time.Hour)),
				"Unlock":                     leases.Unlock(ctx, name, "owner"),
				"LockHeld":                   lock(leases.LockHeld(ctx, name)),
				"SetOperationalState":        state.SetOperationalState(ctx, name, []byte("value")),
				"OperationalState":           second(state.OperationalState(ctx, name)),
				"RememberDelivery":           second(deliveries.RememberDelivery(ctx, name, time.Hour)),
				"ForgetDelivery":             deliveries.ForgetDelivery(ctx, name),
				"ReserveDelivery":            second(deliveries.ReserveDelivery(ctx, name, time.Hour)),
				"ReleaseDeliveryReservation": deliveries.ReleaseDeliveryReservation(ctx, name),
			}
			for method, err := range rejected {
				if err == nil {
					t.Errorf("%s accepted %s name", method, label)
				}
			}
		}
		if err := lock(leases.TryLock(ctx, "invalid-owner", "", time.Hour)); err == nil {
			t.Error("TryLock accepted an empty owner")
		}
		if err := leases.Unlock(ctx, "invalid-owner", ""); err == nil {
			t.Error("Unlock accepted an empty owner")
		}
		if acquired, err := leases.TryLock(ctx, "ttl-lock", "owner", time.Hour); err != nil || !acquired {
			t.Fatalf("lock: %t, %v", acquired, err)
		}
		for label, ttl := range map[string]time.Duration{
			"zero": 0, "negative": -time.Second, "sub-millisecond": time.Microsecond,
		} {
			rejected := map[string]error{
				"TryLock":          lock(leases.TryLock(ctx, "ttl-new", "owner", ttl)),
				"RenewLock":        lock(leases.RenewLock(ctx, "ttl-lock", "owner", ttl)),
				"RememberDelivery": second(deliveries.RememberDelivery(ctx, "ttl-delivery", ttl)),
				"ReserveDelivery":  second(deliveries.ReserveDelivery(ctx, "ttl-reservation", ttl)),
			}
			for method, err := range rejected {
				if err == nil {
					t.Errorf("%s accepted %s TTL", method, label)
				}
			}
		}
		if held, err := leases.LockHeld(ctx, "ttl-lock"); err != nil || !held {
			t.Fatalf("rejected renewals released the lock: %t, %v", held, err)
		}
		if err := leases.Unlock(ctx, "ttl-lock", "owner"); err != nil {
			t.Fatal(err)
		}
		if held, err := leases.LockHeld(ctx, "ttl-new"); err != nil || held {
			t.Fatalf("rejected acquisition retained a lock: %t, %v", held, err)
		}
		if reserved, err := deliveries.ReserveDelivery(ctx, "ttl-reservation", time.Hour); err != nil || reserved != operational.DeliveryReserved {
			t.Fatalf("rejected reservations retained state: %d, %v", reserved, err)
		}
		if err := deliveries.ReleaseDeliveryReservation(ctx, "ttl-reservation"); err != nil {
			t.Fatal(err)
		}
		if fresh, err := deliveries.RememberDelivery(ctx, "ttl-delivery", time.Hour); err != nil || !fresh {
			t.Fatalf("rejected commits retained state: %t, %v", fresh, err)
		}
		if err := deliveries.ForgetDelivery(ctx, "ttl-delivery"); err != nil {
			t.Fatal(err)
		}
	})
	t.Run("task-queue-rejects-invalid-input", func(t *testing.T) {
		queue, admission := services.Queue, services.Admission
		if err := queue.EnsureQueue(ctx, "invalid-input", "workers"); err != nil {
			t.Fatal(err)
		}
		fields := operational.TaskFields{Repository: "octo/repo", Task: "{}"}
		read := operational.QueueRead{Queue: "invalid-input", Group: "workers", Consumer: "one", Count: 1}
		due := time.Now().Add(time.Hour)
		replacement := operational.Replacement{Source: "invalid-input", Group: "workers", ID: "1-0", Destination: "invalid-input", Fields: fields}
		withRead := func(change func(*operational.QueueRead)) operational.QueueRead {
			request := read
			change(&request)
			return request
		}
		rejected := map[string]error{
			"ensure blank queue":      queue.EnsureQueue(ctx, " ", "workers"),
			"ensure blank group":      queue.EnsureQueue(ctx, "invalid-input", ""),
			"enqueue blank queue":     second(queue.EnqueueTask(ctx, operational.EnqueueRequest{Queue: "", Fields: fields})),
			"enqueue empty envelope":  second(queue.EnqueueTask(ctx, operational.EnqueueRequest{Queue: "invalid-input"})),
			"enqueue negative cap":    second(queue.EnqueueTask(ctx, operational.EnqueueRequest{Queue: "invalid-input", Capacity: -1, Fields: fields})),
			"enqueue same delayed":    second(queue.EnqueueTask(ctx, operational.EnqueueRequest{Queue: "invalid-input", Delayed: "invalid-input", Fields: fields})),
			"enqueue zero debounce":   second(queue.EnqueueTask(ctx, operational.EnqueueRequest{Queue: "invalid-input", Debounce: "debounce", Fields: fields})),
			"unique blank identity":   second(queue.EnqueueUniqueTask(ctx, "invalid-input", " ", 0, fields)),
			"unique blank queue":      second(queue.EnqueueUniqueTask(ctx, "", "identity", 0, fields)),
			"unique negative cap":     second(queue.EnqueueUniqueTask(ctx, "invalid-input", "identity", -1, fields)),
			"admit blank delivery":    second(admission.AdmitDelivery(ctx, operational.DeliveryRequest{EnqueueRequest: operational.EnqueueRequest{Queue: "invalid-input", Fields: fields}, DeliveryTTL: time.Hour})),
			"admit zero TTL":          second(admission.AdmitDelivery(ctx, operational.DeliveryRequest{EnqueueRequest: operational.EnqueueRequest{Queue: "invalid-input", Fields: fields}, Delivery: "invalid-delivery"})),
			"read zero count":         second(queue.ReadTasks(ctx, withRead(func(r *operational.QueueRead) { r.Count = 0 }))),
			"read negative block":     second(queue.ReadTasks(ctx, withRead(func(r *operational.QueueRead) { r.Block = -time.Second }))),
			"read blank consumer":     second(queue.ReadTasks(ctx, withRead(func(r *operational.QueueRead) { r.Consumer = " " }))),
			"claim zero count":        second(queue.ClaimTasks(ctx, withRead(func(r *operational.QueueRead) { r.Count = 0 }), time.Second)),
			"claim negative idle":     second(queue.ClaimTasks(ctx, read, -time.Second)),
			"complete blank id":       queue.CompleteTask(ctx, "invalid-input", "workers", ""),
			"replace empty envelope":  queue.ReplaceTask(ctx, operational.Replacement{Source: "invalid-input", Group: "workers", ID: "1-0", Destination: "invalid-input"}),
			"replace negative cap":    queue.ReplaceTask(ctx, withCapacity(replacement, -1)),
			"replace blank group":     queue.ReplaceTask(ctx, withGroup(replacement, "")),
			"replace blank delayed":   queue.ReplaceTask(ctx, operational.Replacement{Source: "invalid-input", Group: "workers", ID: "1-0", Due: due, Fields: fields}),
			"promote zero count":      second(queue.PromoteTasks(ctx, "invalid-delayed", "invalid-input", time.Now(), 0)),
			"promote same names":      second(queue.PromoteTasks(ctx, "invalid-input", "invalid-input", time.Now(), 1)),
			"promote blank delayed":   second(queue.PromoteTasks(ctx, "", "invalid-input", time.Now(), 1)),
			"delayed depth blank":     second(queue.DelayedDepth(ctx, "")),
			"stats blank queue":       second(queue.QueueStats(ctx, " ", "workers")),
			"stats blank group value": second(queue.QueueStats(ctx, "invalid-input", " ")),
		}
		for label, err := range rejected {
			if err == nil {
				t.Errorf("%s was accepted", label)
			}
		}
		stats, err := queue.QueueStats(ctx, "invalid-input", "workers")
		if err != nil || stats.Length != 0 || stats.Backlog != 0 || stats.Pending != 0 {
			t.Fatalf("rejected input changed the queue: %#v, %v", stats, err)
		}
	})
	t.Run("task-queue-reads-uninitialized-state-consistently", func(t *testing.T) {
		queue := services.Queue
		if stats, err := queue.QueueStats(ctx, "never-created", "workers"); err != nil || stats != (operational.QueueStats{}) {
			t.Fatalf("stats for a queue that was never created: %#v, %v", stats, err)
		}
		read := operational.QueueRead{Queue: "never-created", Group: "workers", Consumer: "one", Count: 1}
		if err := second(queue.ReadTasks(ctx, read)); !errors.Is(err, operational.ErrUnavailable) {
			t.Fatalf("read without a consumer group: %v", err)
		}
		if err := second(queue.ClaimTasks(ctx, read, time.Second)); !errors.Is(err, operational.ErrUnavailable) {
			t.Fatalf("claim without a consumer group: %v", err)
		}
	})
	t.Run("focused-delivery-reservations", func(t *testing.T) {
		deliveries := services.Deliveries
		reserved, err := deliveries.ReserveDelivery(ctx, "reserved-delivery", time.Hour)
		if err != nil || reserved != operational.DeliveryReserved {
			t.Fatalf("reserve: %d, %v", reserved, err)
		}
		reserved, err = deliveries.ReserveDelivery(ctx, "reserved-delivery", time.Hour)
		if err != nil || reserved != operational.DeliveryInProgress {
			t.Fatalf("concurrent reserve: %d, %v", reserved, err)
		}
		if err := deliveries.ReleaseDeliveryReservation(ctx, "reserved-delivery"); err != nil {
			t.Fatal(err)
		}
		if fresh, err := deliveries.RememberDelivery(ctx, "reserved-delivery", time.Hour); err != nil || !fresh {
			t.Fatalf("commit: %t, %v", fresh, err)
		}
		reserved, err = deliveries.ReserveDelivery(ctx, "reserved-delivery", time.Hour)
		if err != nil || reserved != operational.DeliveryAlreadyCommitted {
			t.Fatalf("committed reserve: %d, %v", reserved, err)
		}
		if err := deliveries.ForgetDelivery(ctx, "reserved-delivery"); err != nil {
			t.Fatal(err)
		}
	})
	t.Run("delivery-reservation-outlives-commit", func(t *testing.T) {
		deliveries := services.Deliveries
		const id = "reservation-outlives-commit"
		if reserved, err := deliveries.ReserveDelivery(ctx, id, time.Hour); err != nil || reserved != operational.DeliveryReserved {
			t.Fatalf("reserve: %d, %v", reserved, err)
		}
		// Only the holder's release ends the reservation; committing or
		// forgetting the durable marker must not hand it to another caller.
		if fresh, err := deliveries.RememberDelivery(ctx, id, time.Hour); err != nil || !fresh {
			t.Fatalf("commit: %t, %v", fresh, err)
		}
		if err := deliveries.ForgetDelivery(ctx, id); err != nil {
			t.Fatal(err)
		}
		if reserved, err := deliveries.ReserveDelivery(ctx, id, time.Hour); err != nil || reserved != operational.DeliveryInProgress {
			t.Fatalf("reserve after commit and forget: %d, %v", reserved, err)
		}
		if err := deliveries.ReleaseDeliveryReservation(ctx, id); err != nil {
			t.Fatal(err)
		}
		if reserved, err := deliveries.ReserveDelivery(ctx, id, time.Hour); err != nil || reserved != operational.DeliveryReserved {
			t.Fatalf("reserve after release: %d, %v", reserved, err)
		}
		if err := deliveries.ReleaseDeliveryReservation(ctx, id); err != nil {
			t.Fatal(err)
		}
	})
}

func TestCapabilitiesRejectInvalidServices(t *testing.T) {
	store, err := memory.New(memory.Config{})
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = store.Close() }()
	requirements := operational.Requirements{OAuth: true, Collection: true, SingleProcess: true, AllowVolatile: true}
	if err := operational.ValidateOperationalServices(store.Capabilities(), store.OperationalServices(), requirements); err != nil {
		t.Fatal(err)
	}
	requirements.AllowVolatile = false
	if err := operational.ValidateOperationalServices(store.Capabilities(), store.OperationalServices(), requirements); err == nil {
		t.Fatal("volatile state accepted without acknowledgement")
	}
	requirements.AllowVolatile = true
	requirements.SingleProcess = false
	if err := operational.ValidateOperationalServices(store.Capabilities(), store.OperationalServices(), requirements); err == nil {
		t.Fatal("process-only state accepted for multiple processes")
	}
	var absent *memory.Store
	if err := operational.CheckStore(absent); !errors.Is(err, operational.ErrUnavailable) {
		t.Fatalf("typed-nil store: %v", err)
	}
	services := store.OperationalServices()
	services.Sessions = absent
	requirements.SingleProcess = true
	if err := operational.ValidateOperationalServices(store.Capabilities(), services, requirements); err == nil {
		t.Fatal("typed-nil service accepted")
	}
	focused := store.OperationalServices()
	if err := operational.ValidateOperationalServices(store.Capabilities(), focused, requirements); err != nil {
		t.Fatal(err)
	}
	tests := map[string]func(*operational.OperationalServices){
		"backend":             func(s *operational.OperationalServices) { s.Backend = absent },
		"cache":               func(s *operational.OperationalServices) { s.Cache = absent },
		"request limiter":     func(s *operational.OperationalServices) { s.RequestLimiter = absent },
		"sessions":            func(s *operational.OperationalServices) { s.Sessions = absent },
		"session invalidator": func(s *operational.OperationalServices) { s.SessionInvalidator = absent },
		"revocations":         func(s *operational.OperationalServices) { s.Revocations = absent },
		"leases":              func(s *operational.OperationalServices) { s.Leases = absent },
		"state":               func(s *operational.OperationalServices) { s.State = absent },
		"deliveries":          func(s *operational.OperationalServices) { s.Deliveries = absent },
		"queue":               func(s *operational.OperationalServices) { s.Queue = absent },
		"admission":           func(s *operational.OperationalServices) { s.Admission = absent },
		"collection":          func(s *operational.OperationalServices) { s.Collection = absent },
		"github quota":        func(s *operational.OperationalServices) { s.GitHubQuota = absent },
		"rate limits":         func(s *operational.OperationalServices) { s.RateLimits = absent },
		"health":              func(s *operational.OperationalServices) { s.Health = absent },
		"ingestion metrics":   func(s *operational.OperationalServices) { s.IngestionMetrics = absent },
	}
	for name, omit := range tests {
		t.Run(name, func(t *testing.T) {
			incomplete := focused
			omit(&incomplete)
			if err := operational.ValidateOperationalServices(store.Capabilities(), incomplete, requirements); err == nil {
				t.Fatal("missing advertised service accepted")
			}
		})
	}
}

func withCapacity(r operational.Replacement, capacity int64) operational.Replacement {
	r.Capacity = capacity
	return r
}

func withGroup(r operational.Replacement, group string) operational.Replacement {
	r.Group = group
	return r
}
