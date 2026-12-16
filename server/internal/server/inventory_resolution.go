package server

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/githubnext/gh-cao/server/internal/collectnative"
	"github.com/githubnext/gh-cao/server/internal/logger"
	"github.com/githubnext/gh-cao/server/internal/operational"
)

var inventoryResolutionLog = logger.New("cao:server:inventory-resolution")

var errInventoryBuildBusy = errors.New("reviewed inventory build is already in progress; retry initialization")

// resolveInventoryBuild caches immutable observability input, never authority.
// The lease covers the bounded build; contention fails for retry rather than
// spending quota on a second build or serving an older revision.
func resolveInventoryBuild(ctx context.Context, services operational.OperationalServices, authority, repository, revision string,
	build func(context.Context) (collectnative.InventorySnapshot, error),
) (snapshot collectnative.InventorySnapshot, err error) {
	repository = strings.ToLower(strings.TrimSpace(repository))
	revision = strings.ToLower(strings.TrimSpace(revision))
	provenance := collectnative.InventoryProvenance{SourceRepository: repository, SourceSHA: revision, PolicySHA: revision}
	if err := provenance.Validate(); err != nil {
		return snapshot, err
	}
	if services.Cache == nil || services.Leases == nil {
		return snapshot, errors.New("inventory resolution requires shared operational cache and leases")
	}
	sum := sha256.Sum256(fmt.Appendf(nil, "inventory-build:v1\x00%s\x00%s\x00%s", authority, repository, revision))
	key := hex.EncodeToString(sum[:])
	read := func() (collectnative.InventorySnapshot, bool, error) {
		content, err := services.Cache.CachedInventoryBuild(ctx, key)
		if err != nil || content == nil {
			return collectnative.InventorySnapshot{}, false, err
		}
		digest := sha256.Sum256(content)
		cached, err := collectnative.NewInventorySnapshot(content, hex.EncodeToString(digest[:]), provenance)
		if err == nil {
			err = cached.Validate()
		}
		if err == nil && cached.ControlRepository() != repository {
			err = errors.New("cached inventory belongs to a different control repository")
		}
		return cached, err == nil, err
	}
	if cached, ok, err := read(); err != nil || ok {
		return cached, err
	}
	ctx, cancel := context.WithTimeout(ctx, 90*time.Second)
	defer cancel()
	owner := rand.Text()
	acquired, err := services.Leases.TryLock(ctx, "inventory-build:"+key, owner, 2*time.Minute)
	if err != nil {
		return snapshot, err
	}
	if !acquired {
		return snapshot, errInventoryBuildBusy
	}
	defer func() {
		cleanup, cancel := context.WithTimeout(context.WithoutCancel(ctx), 5*time.Second)
		defer cancel()
		err = errors.Join(err, services.Leases.Unlock(cleanup, "inventory-build:"+key, owner))
	}()
	if cached, ok, err := read(); err != nil || ok {
		return cached, err
	}
	snapshot, err = build(ctx)
	if err != nil {
		return snapshot, err
	}
	if err := snapshot.Validate(); err != nil {
		return collectnative.InventorySnapshot{}, err
	}
	if snapshot.Provenance != provenance || snapshot.ControlRepository() != repository {
		return collectnative.InventorySnapshot{}, errors.New("inventory build returned a different reviewed source")
	}
	if err := ctx.Err(); err != nil {
		return collectnative.InventorySnapshot{}, err
	}
	// The cache is disposable and Redis skips over-budget writes without an
	// error, so an explicit capacity rejection from the memory or PostgreSQL
	// adapter must not fail an already validated build. Other errors propagate.
	err = services.Cache.CacheInventoryBuild(ctx, key, snapshot.Bytes(), 24*time.Hour)
	if errors.Is(err, operational.ErrCapacity) {
		inventoryResolutionLog.PrintfContext(ctx, "cache admission skipped reason=capacity")
		err = nil
	}
	return snapshot, err
}
