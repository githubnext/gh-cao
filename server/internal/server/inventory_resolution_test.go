package server

import (
	"context"
	"errors"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/githubnext/gh-cao/server/internal/collectnative"
	"github.com/githubnext/gh-cao/server/internal/operational"
	"github.com/githubnext/gh-cao/server/internal/operational/memory"
	operationalpostgres "github.com/githubnext/gh-cao/server/internal/operational/postgres"
	"github.com/githubnext/gh-cao/server/internal/testutil"
)

func TestInventoryBuildCacheCoordinatesReplicasAndImmutableIdentities(t *testing.T) {
	now := time.Now()
	store, err := memory.New(memory.Config{Clock: func() time.Time { return now }})
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = store.Close() }()
	services := store.OperationalServices()
	revision := strings.Repeat("a", 40)
	started, release := make(chan struct{}), make(chan struct{})
	var calls atomic.Int64
	build := func(ctx context.Context) (collectnative.InventorySnapshot, error) {
		calls.Add(1)
		close(started)
		select {
		case <-ctx.Done():
			return collectnative.InventorySnapshot{}, ctx.Err()
		case <-release:
			return BuildInventory(ctx, policyInventorySource{}, "octo/ops", revision)
		}
	}
	done := make(chan error, 1)
	go func() {
		_, err := resolveInventoryBuild(t.Context(), services, "api:app7", "octo/ops", revision, build)
		done <- err
	}()
	<-started
	_, busy := resolveInventoryBuild(t.Context(), services, "api:app7", "octo/ops", revision, build)
	close(release)
	if err := <-done; err != nil {
		t.Fatal(err)
	}
	if !errors.Is(busy, errInventoryBuildBusy) || calls.Load() != 1 {
		t.Fatalf("replica duplicated acquisition: %v, builds=%d", busy, calls.Load())
	}
	build = func(ctx context.Context) (collectnative.InventorySnapshot, error) {
		calls.Add(1)
		return BuildInventory(ctx, policyInventorySource{}, "octo/ops", revision)
	}
	if _, err := resolveInventoryBuild(t.Context(), services, "api:app7", "octo/ops", revision, build); err != nil || calls.Load() != 1 {
		t.Fatalf("replica did not reuse cached inventory: %v, builds=%d", err, calls.Load())
	}
	for _, identity := range []struct{ authority, repository, revision string }{
		{"other-api:app7", "octo/ops", revision},
		{"api:app8", "octo/ops", revision},
		{"api:app7", "octo/other", revision},
		{"api:app7", "octo/ops", strings.Repeat("b", 40)},
	} {
		before := calls.Load()
		_, err := resolveInventoryBuild(t.Context(), services, identity.authority, identity.repository, identity.revision,
			func(ctx context.Context) (collectnative.InventorySnapshot, error) {
				calls.Add(1)
				return BuildInventory(ctx, policyInventorySource{}, identity.repository, identity.revision)
			})
		if err != nil || calls.Load() != before+1 {
			t.Fatalf("different authority/source reused cache: %+v, %v", identity, err)
		}
	}
	now = now.Add(25 * time.Hour)
	before := calls.Load()
	if _, err := resolveInventoryBuild(t.Context(), services, "api:app7", "octo/ops", revision, build); err != nil || calls.Load() != before+1 {
		t.Fatalf("expired cache was reused: %v", err)
	}
}

func TestInventoryBuildCacheFailsClosedAndDoesNotCacheFailures(t *testing.T) {
	store, err := memory.New(memory.Config{})
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = store.Close() }()
	services := store.OperationalServices()
	revision := strings.Repeat("a", 40)
	failure := errors.New("acquisition failed")
	calls := 0
	failedBuild := func(context.Context) (collectnative.InventorySnapshot, error) {
		calls++
		return collectnative.InventorySnapshot{}, failure
	}
	for range 2 {
		if _, err := resolveInventoryBuild(t.Context(), services, "api:7", "octo/ops", revision, failedBuild); !errors.Is(err, failure) {
			t.Fatalf("build failure hidden: %v", err)
		}
	}
	if calls != 2 {
		t.Fatal("failure cached or failed build lease not released")
	}
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	if _, err := resolveInventoryBuild(ctx, services, "api:7", "octo/ops", revision, failedBuild); !errors.Is(err, context.Canceled) {
		t.Fatalf("cancellation ignored: %v", err)
	}
	for _, mode := range []string{"read", "write", "corrupt", "wrong-source", "lease", "unlock"} {
		t.Run(mode, func(t *testing.T) {
			selected := services
			selected.Cache = inventoryErrorCache{Cache: selected.Cache, mode: mode, failure: failure}
			selected.Leases = inventoryErrorLease{LeaseStore: selected.Leases, mode: mode, failure: failure}
			build := func(ctx context.Context) (collectnative.InventorySnapshot, error) {
				repository := "octo/ops"
				if mode == "wrong-source" {
					repository = "octo/other"
				}
				return BuildInventory(ctx, policyInventorySource{}, repository, revision)
			}
			if _, err := resolveInventoryBuild(t.Context(), selected, mode, "octo/ops", revision, build); err == nil {
				t.Fatal("invalid cache/source or operational failure accepted")
			}
		})
	}
}

// Redis skips over-budget disposable-cache writes without an error. The memory
// and PostgreSQL adapters report operational.ErrCapacity, which must not fail an
// already validated build; every other cache write failure still propagates.
func TestInventoryBuildServesUncachedWhenCacheRejectsSnapshot(t *testing.T) {
	revision := strings.Repeat("a", 40)
	adapters := map[string]func(*testing.T) operational.OperationalServices{
		"memory": func(t *testing.T) operational.OperationalServices {
			store, err := memory.New(memory.Config{MaxCacheValueBytes: 8})
			if err != nil {
				t.Fatal(err)
			}
			t.Cleanup(func() { _ = store.Close() })
			return store.OperationalServices()
		},
		"postgres": func(t *testing.T) operational.OperationalServices {
			_, dsn, namespace := testutil.OperationalPostgres(t)
			store, err := operationalpostgres.New(t.Context(), dsn, namespace+"-capacity",
				operationalpostgres.Config{MaxCacheValueBytes: 8})
			if err != nil {
				t.Fatal(err)
			}
			t.Cleanup(func() { _ = store.Close() })
			return store.OperationalServices()
		},
	}
	for name, factory := range adapters {
		t.Run(name, func(t *testing.T) {
			services := factory(t)
			calls := 0
			build := func(ctx context.Context) (collectnative.InventorySnapshot, error) {
				calls++
				return BuildInventory(ctx, policyInventorySource{}, "octo/ops", revision)
			}
			for range 2 {
				snapshot, err := resolveInventoryBuild(t.Context(), services, "api:7", "octo/ops", revision, build)
				if err != nil || snapshot.ControlRepository() != "octo/ops" {
					t.Fatalf("validated build was not served uncached: %v", err)
				}
			}
			if calls != 2 {
				t.Fatalf("rejected snapshot must not be reported as cached: builds=%d", calls)
			}
		})
	}
}

func TestInventoryBuildRechecksCacheAfterAcquiringLease(t *testing.T) {
	store, err := memory.New(memory.Config{})
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = store.Close() }()
	services := store.OperationalServices()
	revision := strings.Repeat("a", 40)
	first, err := resolveInventoryBuild(t.Context(), services, "api:7", "octo/ops", revision,
		func(ctx context.Context) (collectnative.InventorySnapshot, error) {
			return BuildInventory(ctx, policyInventorySource{}, "octo/ops", revision)
		})
	if err != nil {
		t.Fatal(err)
	}
	cache := &inventoryRacingCache{Cache: services.Cache}
	services.Cache = cache
	second, err := resolveInventoryBuild(t.Context(), services, "api:7", "octo/ops", revision,
		func(context.Context) (collectnative.InventorySnapshot, error) {
			t.Fatal("builder ran despite cache publication before lease acquisition")
			return collectnative.InventorySnapshot{}, nil
		})
	if err != nil || second.Digest != first.Digest || cache.reads != 2 {
		t.Fatalf("miss/lease cache race: %v, reads=%d", err, cache.reads)
	}
}

type inventoryRacingCache struct {
	operational.Cache
	reads int
}

func (c *inventoryRacingCache) CachedInventoryBuild(ctx context.Context, key string) ([]byte, error) {
	c.reads++
	if c.reads == 1 {
		return nil, nil
	}
	return c.Cache.CachedInventoryBuild(ctx, key)
}

type inventoryErrorCache struct {
	operational.Cache
	mode    string
	failure error
}

func (c inventoryErrorCache) CachedInventoryBuild(ctx context.Context, key string) ([]byte, error) {
	if c.mode == "read" {
		return nil, c.failure
	}
	if c.mode == "corrupt" {
		return []byte(`{"version":1}`), nil
	}
	return c.Cache.CachedInventoryBuild(ctx, key)
}

func (c inventoryErrorCache) CacheInventoryBuild(ctx context.Context, key string, data []byte, ttl time.Duration) error {
	if c.mode == "write" {
		return c.failure
	}
	return c.Cache.CacheInventoryBuild(ctx, key, data, ttl)
}

type inventoryErrorLease struct {
	operational.LeaseStore
	mode    string
	failure error
}

func (l inventoryErrorLease) TryLock(ctx context.Context, name, owner string, ttl time.Duration) (bool, error) {
	if l.mode == "lease" {
		return false, l.failure
	}
	return l.LeaseStore.TryLock(ctx, name, owner, ttl)
}

func (l inventoryErrorLease) Unlock(ctx context.Context, name, owner string) error {
	if err := l.LeaseStore.Unlock(ctx, name, owner); err != nil {
		return err
	}
	if l.mode == "unlock" {
		return l.failure
	}
	return nil
}

type policyInventorySource struct{}

func (policyInventorySource) ValidateCommit(context.Context, string) error { return nil }
func (policyInventorySource) ListFiles(context.Context, string, string) ([]string, error) {
	return nil, nil
}
func (policyInventorySource) ReadFile(context.Context, string, string) ([]byte, error) {
	return []byte(`{"version":1,"control-plane":{"campaigns":{}}}`), nil
}
