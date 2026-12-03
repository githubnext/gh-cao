package cli

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"runtime"
	"strings"
	"testing"
	"time"
)

func dashboardExportTestCollection(t *testing.T, cache string) map[string]any {
	t.Helper()
	report, err := benchmarkDashboardCollection(t.Context(), []string{"octo/api"}, cache,
		dashboardOptions{window: dashboardMaximumWindow, count: 2, postgresURL: "postgres://private-credential@localhost/db"},
		dashboardTestGH(t, time.Now().UTC().Add(-time.Second)), dashboardTestLogs(t),
		func() error {
			_, err := readDashboardArtifactBatch(t.Context(), cache)
			return err
		})
	if err != nil {
		t.Fatal(err)
	}
	return report
}

func TestDashboardCollectExportsPortableSnapshotAndRefresh(t *testing.T) {
	parent := t.TempDir()
	cache := filepath.Join(parent, "cache")
	report := dashboardExportTestCollection(t, cache)
	// None of the private cache contents, even if manifested, are export inputs.
	const secret = "private-cache-sentinel"
	for _, name := range []string{"postgres/data", "logs/raw.log", "collection-progress.json", ".dashboard-checkpoints/private.json"} {
		path := filepath.Join(cache, name)
		if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(secret), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	manifest, err := readDashboardSnapshotManifest(t.Context(), cache)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := writeDashboardImmutablePayload(t.Context(), cache, "private/", ".json", []byte(secret), manifest); err != nil {
		t.Fatal(err)
	}
	content, err := json.Marshal(manifest)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(cache, "payload-hashes.json"), content, 0o600); err != nil {
		t.Fatal(err)
	}
	first := filepath.Join(parent, "first")
	if err := finalizeDashboardCollection(t.Context(), cache, first, report, nil); err != nil {
		t.Fatal(err)
	}
	if report["snapshot_directory"] != first || report["status"] != "completed" || report["completeness"] != "partial" {
		t.Fatalf("snapshot report lost partial coverage: %+v", report)
	}
	firstBatch := assertDashboardExportSnapshot(t, cache, first)
	if len(firstBatch["runs"]) != 1 {
		t.Fatalf("production collection lost its Run: %+v", firstBatch["runs"])
	}
	metadata, err := readDashboardStatus(t.Context(), first, []string{"octo/api"})
	if err != nil || metadata["completeness"] != "partial" {
		t.Fatalf("export lost scope and partial coverage: %+v %v", metadata, err)
	}
	report = dashboardExportTestCollection(t, cache)
	second := filepath.Join(parent, "second")
	if err := finalizeDashboardCollection(t.Context(), cache, second, report, nil); err != nil {
		t.Fatal(err)
	}
	assertDashboardExportSnapshot(t, cache, second)
	unchanged, err := readDashboardArtifactBatch(t.Context(), first)
	if err != nil || !reflect.DeepEqual(firstBatch, unchanged) {
		t.Fatalf("refresh altered the published snapshot: %v", err)
	}
}

func assertDashboardExportSnapshot(t *testing.T, cache, directory string) map[string][]map[string]any {
	t.Helper()
	want, err := readDashboardArtifactBatch(t.Context(), cache)
	if err != nil {
		t.Fatal(err)
	}
	got, err := readDashboardArtifactBatch(t.Context(), directory)
	if err != nil || !reflect.DeepEqual(want, got) {
		t.Fatalf("production snapshot reader disagrees with export: %v", err)
	}
	manifest, err := readDashboardSnapshotManifest(t.Context(), directory)
	if err != nil {
		t.Fatal(err)
	}
	files := 0
	err = filepath.WalkDir(directory, func(path string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		info, err := entry.Info()
		if err != nil {
			return err
		}
		mode := fs.FileMode(0o600)
		if entry.IsDir() {
			mode = 0o700
		}
		if runtime.GOOS != "windows" && info.Mode().Perm() != mode {
			t.Errorf("export permissions %s: %v", path, info.Mode())
		}
		if entry.IsDir() {
			return nil
		}
		files++
		name, err := filepath.Rel(directory, path)
		if err != nil {
			return err
		}
		name = filepath.ToSlash(name)
		if name == "payload-hashes.json" {
			return nil
		}
		if name != "inventory-sources.json" && name != "run-bundles.json" && !dashboardCanonicalShard(name) {
			t.Errorf("private file exported: %s", name)
		}
		content, err := readDashboardVerifiedPayload(t.Context(), directory, name, manifest[name])
		if err != nil {
			return err
		}
		for _, secret := range []string{"private-cache-sentinel", "private-credential", "postgres://"} {
			if bytes.Contains(content, []byte(secret)) {
				t.Errorf("private cache content exported in %s", name)
			}
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if files != len(manifest)+1 {
		t.Fatalf("export manifest does not describe precisely the payloads: %d files, %d hashes", files, len(manifest))
	}
	return got
}

func dashboardExportTestCache(t *testing.T) string {
	t.Helper()
	cache := t.TempDir()
	now := time.Now().UTC()
	batch := dashboardShardTestBatch(1, now)
	bundles, err := dashboardRunBundles(batch, now)
	if err != nil {
		t.Fatal(err)
	}
	if err := writeDashboardSnapshotWithBundles(t.Context(), cache, batch, true, bundles); err != nil {
		t.Fatal(err)
	}
	return cache
}

func TestDashboardExportOptionalBundles(t *testing.T) {
	cache, directory := dashboardExportTestCache(t), filepath.Join(t.TempDir(), "snapshot")
	if err := exportDashboardSnapshot(t.Context(), cache, directory); err != nil {
		t.Fatal(err)
	}
	assertDashboardExportSnapshot(t, cache, directory)
	if _, err := os.Stat(filepath.Join(directory, "run-bundles.json")); err != nil {
		t.Fatal(err)
	}
}

func TestDashboardExportRejectsDamagedPayloadsAtomically(t *testing.T) {
	for _, kind := range []string{"inventory-sources.json", "gh-aw-logs-runs/", "gh-aw-logs-records/", "run-bundles.json", "payload-hashes.json"} {
		for _, damage := range []string{"missing", "tampered", "symlink"} {
			t.Run(kind+"/"+damage, func(t *testing.T) {
				cache := dashboardExportTestCache(t)
				manifest, err := readDashboardSnapshotManifest(t.Context(), cache)
				if err != nil {
					t.Fatal(err)
				}
				name := kind
				if strings.HasSuffix(kind, "/") {
					for candidate := range manifest {
						if strings.HasPrefix(candidate, kind) {
							name = candidate
							break
						}
					}
				}
				path := filepath.Join(cache, name)
				original, err := os.ReadFile(path)
				if err != nil {
					t.Fatal(err)
				}
				if err := os.Remove(path); err != nil {
					t.Fatal(err)
				}
				switch damage {
				case "tampered":
					if err := os.WriteFile(path, []byte("{}"), 0o600); err != nil {
						t.Fatal(err)
					}
				case "symlink":
					outside := filepath.Join(t.TempDir(), "payload")
					if err := os.WriteFile(outside, original, 0o600); err != nil {
						t.Fatal(err)
					}
					if err := os.Symlink(outside, path); err != nil {
						t.Fatal(err)
					}
				}
				parent := t.TempDir()
				directory := filepath.Join(parent, "snapshot")
				report := map[string]any{"status": "completed", "completeness": "partial"}
				if err := finalizeDashboardCollection(t.Context(), cache, directory, report, nil); err == nil {
					t.Fatal("damaged payload was exported")
				}
				assertDashboardExportFailed(t, parent, report)
				if _, err := os.Stat(filepath.Join(cache, "collection.lock")); !errors.Is(err, os.ErrNotExist) {
					t.Fatalf("export left its lock: %v", err)
				}
			})
		}
	}
}

func assertDashboardExportFailed(t *testing.T, parent string, report map[string]any) {
	t.Helper()
	if report["status"] != "failed" || report["snapshot_directory"] != nil {
		t.Fatalf("failed export reported success: %+v", report)
	}
	entries, err := os.ReadDir(parent)
	if err != nil || len(entries) != 0 {
		t.Fatalf("failed export left partial output: %v %v", entries, err)
	}
	// A failed report must still be serializable by the command's JSON path.
	if _, err := json.Marshal(report); err != nil {
		t.Fatal(err)
	}
}

func TestDashboardExportDoesNotPublishFailedOrCanceledCollection(t *testing.T) {
	for _, failure := range []string{"collection", "ingestion", "canceled", "timeout", "locked"} {
		t.Run(failure, func(t *testing.T) {
			cache, parent := dashboardExportTestCache(t), t.TempDir()
			ctx := t.Context()
			var cause error
			switch failure {
			case "collection", "ingestion":
				cause = errors.New(failure + " failed")
			case "canceled":
				canceled, cancel := context.WithCancel(ctx)
				cancel()
				ctx = canceled
			case "timeout":
				expired, cancel := context.WithDeadline(ctx, time.Now().Add(-time.Second))
				defer cancel()
				ctx = expired
			case "locked":
				if err := os.Mkdir(filepath.Join(cache, "collection.lock"), 0o700); err != nil {
					t.Fatal(err)
				}
			}
			report := map[string]any{"status": "completed"}
			err := finalizeDashboardCollection(ctx, cache, filepath.Join(parent, "snapshot"), report, cause)
			if err == nil || cause != nil && !errors.Is(err, cause) || ctx.Err() != nil && !errors.Is(err, ctx.Err()) {
				t.Fatalf("failure was hidden: %v", err)
			}
			assertDashboardExportFailed(t, parent, report)
			if failure == "locked" {
				if _, err := os.Stat(filepath.Join(cache, "collection.lock")); err != nil {
					t.Fatal("export removed another collector's lock")
				}
			}
		})
	}
}

func TestDashboardExportRejectsMissingManifestEntries(t *testing.T) {
	for _, kind := range []string{"inventory-sources.json", "gh-aw-logs-runs/", "gh-aw-logs-records/"} {
		t.Run(kind, func(t *testing.T) {
			cache, parent := dashboardExportTestCache(t), t.TempDir()
			manifest, err := readDashboardSnapshotManifest(t.Context(), cache)
			if err != nil {
				t.Fatal(err)
			}
			for name := range manifest {
				if strings.HasPrefix(name, kind) {
					delete(manifest, name)
				}
			}
			content, err := json.Marshal(manifest)
			if err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(filepath.Join(cache, "payload-hashes.json"), content, 0o600); err != nil {
				t.Fatal(err)
			}
			report := map[string]any{"status": "completed"}
			if err := finalizeDashboardCollection(t.Context(), cache, filepath.Join(parent, "snapshot"), report, nil); err == nil {
				t.Fatal("incomplete manifest was exported")
			}
			assertDashboardExportFailed(t, parent, report)
		})
	}
}

type dashboardExportCancelContext struct {
	context.Context
	check func()
}

func (ctx dashboardExportCancelContext) Err() error {
	ctx.check()
	return ctx.Context.Err()
}

func TestDashboardExportCancellationRemovesStagedPayloads(t *testing.T) {
	cache, parent := dashboardExportTestCache(t), t.TempDir()
	base, cancel := context.WithCancel(t.Context())
	defer cancel()
	staged := false
	ctx := dashboardExportCancelContext{Context: base, check: func() {
		entries, err := os.ReadDir(parent)
		if err != nil {
			t.Fatal(err)
		}
		for _, entry := range entries {
			if strings.HasPrefix(entry.Name(), ".dashboard-export-") {
				payloads, err := os.ReadDir(filepath.Join(parent, entry.Name()))
				if err != nil {
					t.Fatal(err)
				}
				if len(payloads) > 0 {
					staged = true
					cancel()
				}
			}
		}
	}}
	report := map[string]any{"status": "completed"}
	if err := finalizeDashboardCollection(ctx, cache, filepath.Join(parent, "snapshot"), report, nil); !errors.Is(err, context.Canceled) {
		t.Fatalf("mid-export cancellation was hidden: %v", err)
	}
	if !staged {
		t.Fatal("test did not cancel a partially staged export")
	}
	assertDashboardExportFailed(t, parent, report)
	if _, err := os.Stat(filepath.Join(cache, "collection.lock")); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("canceled export left its lock: %v", err)
	}
}

func TestDashboardCollectRejectsInvalidSnapshotBeforeWork(t *testing.T) {
	parent := t.TempDir()
	cache := filepath.Join(parent, "cache")
	if err := os.Mkdir(cache, 0o700); err != nil {
		t.Fatal(err)
	}
	alias := filepath.Join(parent, "alias")
	if err := os.Symlink(cache, alias); err != nil {
		t.Fatal(err)
	}
	for _, directory := range []string{"", "relative", cache, parent, filepath.Join(cache, "snapshot"), filepath.Join(alias, "snapshot"), filepath.Join(parent, "missing", "snapshot")} {
		t.Run(directory, func(t *testing.T) {
			cmd := dashboardCommand("test", func(context.Context, ...string) (string, string, error) {
				t.Fatal("invalid snapshot flag contacted GitHub")
				return "", "", nil
			}, nil)
			cmd.SetArgs([]string{"collect", "--json", "--cache-dir", cache, "--snapshot-dir", directory})
			output := &bytes.Buffer{}
			cmd.SetOut(output)
			cmd.SetErr(&bytes.Buffer{})
			if err := cmd.ExecuteContext(t.Context()); err == nil {
				t.Fatal("invalid snapshot flag was accepted")
			}
			if output.Len() != 0 {
				t.Fatalf("validation emitted a successful JSON report: %s", output)
			}
		})
	}
}

func TestDashboardExportProductionServerIngest(t *testing.T) {
	binary, admin := os.Getenv("CAO_DASHBOARD_TEST_SERVER"), os.Getenv("CAO_DASHBOARD_TEST_POSTGRES_URL")
	if binary == "" || admin == "" {
		t.Skip("set CAO_DASHBOARD_TEST_SERVER and CAO_DASHBOARD_TEST_POSTGRES_URL for the real server/PostgreSQL export contract")
	}
	site, err := filepath.Abs(filepath.Join("..", "..", "dashboard", "site"))
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(t.Context(), 2*time.Minute)
	defer cancel()
	postgresURL := provisionDashboardServingPostgres(t, ctx, binary, admin)
	parent := t.TempDir()
	t.Chdir(parent)
	cache, first := filepath.Join(parent, "cache"), filepath.Join(parent, "first")
	report := dashboardExportTestCollection(t, cache)
	if err := finalizeDashboardCollection(ctx, cache, first, report, nil); err != nil {
		t.Fatal(err)
	}
	// This is an independently built production server, not the CLI's reader.
	ingest := func(directory string) {
		t.Helper()
		command := exec.CommandContext(ctx, binary, "ingest", "--source", directory,
			"--namespace", dashboardPostgresNamespace([]string{"octo/api"}),
			"--database-queries", filepath.Join(site, "src/data/queries/database.json"))
		command.Env = append(dashboardServerEnvironment(), "CAO_POSTGRES_URL="+postgresURL)
		output, err := command.CombinedOutput()
		if err != nil {
			t.Fatalf("production server rejected exported snapshot: %v\n%s", err, output)
		}
		var result struct {
			Revision int64          `json:"revision"`
			Counts   map[string]int `json:"counts"`
		}
		if err := json.Unmarshal(output, &result); err != nil || result.Revision < 1 || result.Counts["$runs"] != 1 {
			t.Fatalf("production server did not ingest canonical Run: %s (%v)", output, err)
		}
	}
	ingest(first)
	for _, failed := range []bool{false, true} {
		directory := filepath.Join(parent, "refreshed")
		gh := dashboardTestGH(t, time.Now().UTC().Add(-time.Second))
		if failed {
			directory = filepath.Join(parent, "failed")
			base := gh
			gh = func(ctx context.Context, args ...string) (string, string, error) {
				if len(args) > 1 && args[0] == "workflow" && args[1] == "list" {
					return "", "", errors.New("acquisition failed after setup")
				}
				return base(ctx, args...)
			}
		}
		command := dashboardCollectCommand(gh, dashboardTestLogs(t))
		command.SetArgs([]string{"--repo", "octo/api", "--cache-dir", cache,
			"--server-executable", binary, "--site", site, "--postgres-url", postgresURL,
			"--snapshot-dir", directory, "--json", "--count", "2"})
		var output, diagnostics bytes.Buffer
		command.SetOut(&output)
		command.SetErr(&diagnostics)
		err := command.ExecuteContext(ctx)
		if (err != nil) != failed {
			t.Fatalf("collect command failure=%t: %v\n%s\n%s", failed, err, &output, &diagnostics)
		}
		var result struct {
			Status    string `json:"status"`
			Directory string `json:"snapshot_directory"`
		}
		if err := json.Unmarshal(output.Bytes(), &result); err != nil {
			t.Fatalf("collect command did not emit valid JSON: %v\n%s", err, &output)
		}
		if failed {
			if result.Status != "failed" || result.Directory != "" {
				t.Fatalf("failed collection advertised a snapshot: %+v", result)
			}
			if _, err := os.Stat(directory); !errors.Is(err, os.ErrNotExist) {
				t.Fatalf("failed collection published snapshot: %v", err)
			}
		} else {
			if result.Status != "completed" || result.Directory != directory {
				t.Fatalf("successful collection omitted export: %+v", result)
			}
			assertDashboardExportSnapshot(t, cache, directory)
			ingest(directory)
		}
	}
}
