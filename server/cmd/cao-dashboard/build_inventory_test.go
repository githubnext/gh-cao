package main

import (
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/githubnext/gh-cao/server/internal/model"
	"github.com/githubnext/gh-cao/server/internal/server"
)

func TestReviewedInventoryFromGitBuildsDeclaredCampaignAtPinnedRevision(t *testing.T) {
	checkout := t.TempDir()
	orchestrator := "---\nname: Demo Orchestrator\n---\n"
	planner := "---\nname: Demo Planner\n---\n"
	lock := "compiled workflow"
	recordBytes, err := json.Marshal(map[string]any{
		"schemaVersion":  1,
		"package":        "githubnext/gh-cao/demo",
		"source":         "githubnext/gh-cao/demo@v1.0.0",
		"resolvedCommit": strings.Repeat("a", 40),
		"installer":      "gh-aw v1.4.8",
		"files": []any{
			inventoryPackageFile("demo.md", ".github/workflows/demo.md", orchestrator),
			inventoryPackageFile("demo-planner.md", ".github/workflows/demo-planner.md", planner),
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	files := map[string]string{
		".github/workflows/cao.json":                 `{"version":1,"control-plane":{"campaigns":{"demo":{"mode":"review","workers":{"planner":{"workflow":"demo-planner"}}}}}}`,
		".github/aw/packages/opaque-package-id.json": string(recordBytes),
		"demo/aw.yml":                       "name: Demo Campaign\ndescription: A test campaign\nmin-version: v1.4.8\n",
		"demo/README.md":                    "# Demo\n",
		".github/workflows/demo.md":         orchestrator,
		".github/workflows/demo-planner.md": planner,
		".github/workflows/demo.lock.yml":   lock,
	}
	for name, content := range files {
		fullPath := filepath.Join(checkout, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(fullPath), 0o700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(fullPath, []byte(content), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	runInventoryGitTest(t, checkout, "init")
	runInventoryGitTest(t, checkout, "config", "user.name", "Inventory test")
	runInventoryGitTest(t, checkout, "config", "user.email", "inventory-test@example.invalid")
	runInventoryGitTest(t, checkout, "add", ".")
	runInventoryGitTest(t, checkout, "commit", "-m", "source-bound inventory fixture")
	revision := strings.TrimSpace(string(runInventoryGitTest(t, checkout, "rev-parse", "HEAD")))

	badRecord := strings.Replace(string(recordBytes), fmt.Sprintf("%x", sha256.Sum256([]byte(planner))), strings.Repeat("0", 64), 1)
	recordPath := filepath.Join(checkout, ".github/aw/packages/opaque-package-id.json")
	if err := os.WriteFile(recordPath, []byte(badRecord), 0o600); err != nil {
		t.Fatal(err)
	}
	runInventoryGitTest(t, checkout, "add", ".github/aw/packages/opaque-package-id.json")
	runInventoryGitTest(t, checkout, "commit", "-m", "corrupt package ownership digest")
	badRevision := strings.TrimSpace(string(runInventoryGitTest(t, checkout, "rev-parse", "HEAD")))
	if _, err := server.BuildInventoryFromGit(t.Context(), checkout, "octo/ops", badRevision); err == nil {
		t.Fatal("workflow content that differs from the package ownership digest was accepted")
	}

	snapshot, err := server.BuildInventoryFromGit(t.Context(), checkout, "octo/ops", revision)
	if err != nil {
		t.Fatal(err)
	}
	content, digest := snapshot.Bytes(), snapshot.Digest
	if len(digest) != 64 {
		t.Fatalf("inventory digest length = %d, want 64", len(digest))
	}
	if _, err := buildNativeInventory(content, digest); err != nil {
		t.Fatal(err)
	}
	var document struct {
		Sources map[string]model.Source `json:"sources"`
	}
	if err := json.Unmarshal(content, &document); err != nil {
		t.Fatal(err)
	}
	campaign := document.Sources["campaigns"].Rows[0]
	if campaign["campaign-name"] != "Demo Campaign" || campaign["campaign-min-version"] != "v1.4.8" ||
		campaign["campaign-readme-path"] != "demo/README.md" {
		t.Fatalf("installed campaign metadata missing: %+v", campaign)
	}
	readiness := map[string]bool{}
	for _, workflow := range document.Sources["workflows"].Rows {
		readiness[workflow["workflow"].(string)] = workflow["inventory-ready"].(bool)
	}
	if !readiness[".github/workflows/demo.md"] || readiness[".github/workflows/demo-planner.md"] {
		t.Fatalf("compiled workflow readiness did not follow committed lock files: %+v", readiness)
	}
	tree := strings.TrimSpace(string(runInventoryGitTest(t, checkout, "rev-parse", revision+"^{tree}")))
	if _, err := server.BuildInventoryFromGit(t.Context(), checkout, "octo/ops", tree); err == nil {
		t.Fatal("tree object was accepted as an immutable source commit")
	}
}

func TestWriteInventoryFileCreatesOwnerOnlyFile(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("POSIX permission bits are not enforced on Windows")
	}
	path := filepath.Join(t.TempDir(), "inventory.json")
	content := []byte(`{"inventory":true}`)
	if err := writeInventoryFile(path, content); err != nil {
		t.Fatal(err)
	}
	got, err := os.ReadFile(path) // #nosec G304 -- Fixture path is within testing.T.TempDir.
	if err != nil || string(got) != string(content) {
		t.Fatalf("inventory file = %q, %v; want %q", got, err, content)
	}
	info, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	if info.Mode().Perm()&0o077 != 0 {
		t.Fatalf("inventory file mode = %v, want owner-only", info.Mode().Perm())
	}
}

func TestWriteInventoryFileNeverReplacesExistingOutput(t *testing.T) {
	path := filepath.Join(t.TempDir(), "inventory.json")
	if err := os.WriteFile(path, []byte("reviewed"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := writeInventoryFile(path, []byte("replacement")); !errors.Is(err, os.ErrExist) {
		t.Fatalf("error = %v, want os.ErrExist", err)
	}
	if got, _ := os.ReadFile(path); string(got) != "reviewed" { // #nosec G304 -- Fixture path is within testing.T.TempDir.
		t.Fatalf("existing output was modified: %q", got)
	}
}

func TestWriteInventoryFileRejectsMissingDirectory(t *testing.T) {
	path := filepath.Join(t.TempDir(), "missing", "inventory.json")
	if err := writeInventoryFile(path, []byte("{}")); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("error = %v, want os.ErrNotExist", err)
	}
}

func TestRequireBuildInventoryFlags(t *testing.T) {
	for _, tc := range []struct {
		name                         string
		repository, revision, output string
		wantMissing                  []string
	}{
		{name: "all set", repository: "octo/ops", revision: "abc", output: "out.json"},
		{name: "repository blank", repository: "  ", revision: "abc", output: "out.json", wantMissing: []string{"repository"}},
		{name: "revision blank", repository: "octo/ops", output: "out.json", wantMissing: []string{"revision"}},
		{name: "output blank", repository: "octo/ops", revision: "abc", output: "\t", wantMissing: []string{"output"}},
		{name: "all blank", wantMissing: []string{"repository", "revision", "output"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			missing, err := requireBuildInventoryFlags(tc.repository, tc.revision, tc.output)
			if (err != nil) != (len(tc.wantMissing) > 0) {
				t.Fatalf("error = %v, want failure=%t", err, len(tc.wantMissing) > 0)
			}
			if err != nil && !strings.Contains(err.Error(), "--repository, --revision and --output are required") {
				t.Fatalf("error = %q", err)
			}
			if strings.Join(missing, ",") != strings.Join(tc.wantMissing, ",") {
				t.Fatalf("missing = %v, want %v", missing, tc.wantMissing)
			}
		})
	}
}

func TestBuildInventoryCommandRejectsBlankFlagsBeforeGit(t *testing.T) {
	cmd := newBuildInventoryCommand()
	cmd.SetArgs([]string{"--checkout", filepath.Join(t.TempDir(), "absent"), "--repository", "octo/ops", "--revision", " "})
	cmd.SilenceUsage, cmd.SilenceErrors = true, true
	if err := cmd.Execute(); err == nil || !strings.Contains(err.Error(), "are required") {
		t.Fatalf("error = %v, want required-flags failure", err)
	}
}

func runInventoryGitTest(t *testing.T, directory string, args ...string) []byte {
	t.Helper()
	command := exec.CommandContext(t.Context(), "git", append([]string{"-C", directory}, args...)...) // #nosec G204 -- Test callers use fixed Git commands and test-owned paths.
	output, err := command.CombinedOutput()
	if err != nil {
		t.Fatalf("git %v: %v\n%s", args, err, output)
	}
	return output
}

func inventoryPackageFile(source, destination, content string) map[string]string {
	sum := sha256.Sum256([]byte(content))
	return map[string]string{
		"source": source, "destination": destination, "sha256": fmt.Sprintf("%x", sum),
	}
}
