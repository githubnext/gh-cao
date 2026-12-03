package cli

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
)

func validateDashboardSnapshotDirectory(directory, cache string) (string, error) {
	if !filepath.IsAbs(directory) {
		return "", errors.New("--snapshot-dir must be a new absolute directory")
	}
	directory = filepath.Clean(directory)
	if _, err := os.Lstat(directory); !errors.Is(err, os.ErrNotExist) {
		if err != nil {
			return "", err
		}
		return "", errors.New("--snapshot-dir must not already exist")
	}
	parent, err := filepath.EvalSymlinks(filepath.Dir(directory))
	if err != nil {
		return "", fmt.Errorf("--snapshot-dir requires an existing parent directory: %w", err)
	}
	directory = filepath.Join(parent, filepath.Base(directory))
	// Resolve even a not-yet-created cache through its nearest existing parent.
	cache, err = filepath.Abs(cache)
	if err != nil {
		return "", err
	}
	existing, suffix := cache, ""
	for {
		resolved, err := filepath.EvalSymlinks(existing)
		if err == nil {
			cache = filepath.Join(resolved, suffix)
			break
		}
		if !errors.Is(err, os.ErrNotExist) || filepath.Dir(existing) == existing {
			return "", err
		}
		suffix = filepath.Join(filepath.Base(existing), suffix)
		existing = filepath.Dir(existing)
	}
	contains := func(parent, child string) bool {
		relative, err := filepath.Rel(parent, child)
		return err == nil && (relative == "." || filepath.IsLocal(relative))
	}
	if contains(cache, directory) || contains(directory, cache) {
		return "", errors.New("--snapshot-dir must not overlap the dashboard cache")
	}
	return directory, nil
}

func finalizeDashboardCollection(ctx context.Context, cache, directory string, report map[string]any, collectErr error) error {
	err := errors.Join(collectErr, ctx.Err())
	if err == nil && directory != "" {
		err = exportDashboardSnapshot(ctx, cache, directory)
		if err == nil {
			report["snapshot_directory"] = directory
		}
	}
	if err != nil {
		report["status"] = "failed"
	}
	return err
}

func exportDashboardSnapshot(ctx context.Context, cache, directory string) (err error) {
	if err := ctx.Err(); err != nil {
		return err
	}
	directory, err = validateDashboardSnapshotDirectory(directory, cache)
	if err != nil {
		return err
	}
	lock := filepath.Join(cache, "collection.lock")
	if err := os.Mkdir(lock, 0o700); err != nil {
		return fmt.Errorf("lock dashboard snapshot export: %w", err)
	}
	defer func() { err = errors.Join(err, os.Remove(lock)) }()
	manifest, err := readDashboardSnapshotManifest(ctx, cache)
	if err != nil {
		return err
	}
	if manifest["inventory-sources.json"] == "" {
		return errors.New("dashboard snapshot export requires verified inventory")
	}
	if _, _, err := readDashboardShardIndex(ctx, cache, manifest); err != nil {
		return err
	}
	parent, err := os.OpenRoot(filepath.Dir(directory))
	if err != nil {
		return err
	}
	defer func() { _ = parent.Close() }()
	staging := ".dashboard-export-" + rand.Text()
	if err := parent.Mkdir(staging, 0o700); err != nil {
		return err
	}
	defer func() { err = errors.Join(err, parent.RemoveAll(staging)) }()
	root, err := parent.OpenRoot(staging)
	if err != nil {
		return err
	}
	defer func() { _ = root.Close() }()
	write := func(name string, content []byte) error {
		if err := ctx.Err(); err != nil {
			return err
		}
		if err := root.MkdirAll(filepath.Dir(name), 0o700); err != nil {
			return err
		}
		file, err := root.OpenFile(name, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o600)
		if err != nil {
			return err
		}
		_, writeErr := file.Write(content)
		return errors.Join(writeErr, file.Sync(), file.Close())
	}
	exported := map[string]string{}
	for name, expected := range manifest {
		if name != "inventory-sources.json" && name != "run-bundles.json" && !dashboardCanonicalShard(name) {
			continue
		}
		if dashboardCanonicalShard(name) {
			if _, _, err := nativeShardName(name); err != nil {
				return err
			}
		}
		// Read committed aliases strictly: export must not repair or silently
		// substitute a missing or tampered payload from private checkpoints.
		content, err := readDashboardVerifiedPayload(ctx, cache, name, expected)
		if err != nil {
			return err
		}
		if err := write(name, content); err != nil {
			return err
		}
		digest := sha256.Sum256(content)
		exported[name] = hex.EncodeToString(digest[:])
		if _, err := readDashboardVerifiedPayload(ctx, filepath.Join(filepath.Dir(directory), staging), name, exported[name]); err != nil {
			return err
		}
	}
	content, err := json.Marshal(exported)
	if err != nil {
		return err
	}
	if err := write("payload-hashes.json", content); err != nil {
		return err
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	destination := filepath.Base(directory)
	if _, err := parent.Lstat(destination); !errors.Is(err, os.ErrNotExist) {
		if err != nil {
			return err
		}
		return errors.New("--snapshot-dir must not already exist")
	}
	return parent.Rename(staging, destination)
}
