package cli

import (
	"context"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// withMinimumRuntime answers CAO's runtime version probes with the supported
// minimums so fakes can focus on the behavior under test.
func withMinimumRuntime(gh ghExecutor) ghExecutor {
	return func(ctx context.Context, args ...string) (string, string, error) {
		switch {
		case slices.Equal(args, []string{"--version"}):
			return "gh version " + minimumGitHubCLIVersion[1:] + " (2025-03-06)\n", "", nil
		case slices.Equal(args, []string{"aw", "version"}):
			return "gh aw version " + minimumGHAWVersion + "\n", "", nil
		}
		return gh(ctx, args...)
	}
}

// TestRuntimeMinimumsAreAligned keeps every runtime dependency minimum in one
// agreement: the installer, catalog manifest, local Postgres image and the
// separately built server checks must not drift from the CLI.
func TestRuntimeMinimumsAreAligned(t *testing.T) {
	root := filepath.Join("..", "..")
	read := func(name string) string {
		t.Helper()
		content, err := os.ReadFile(filepath.Join(root, name))
		if err != nil {
			t.Fatal(err)
		}
		return string(content)
	}
	for _, want := range []struct{ file, text string }{
		{"install-gh-cao.sh", `local required_gh="` + minimumGitHubCLIVersion + `"`},
		{"install-gh-cao.sh", `local required_gh_aw="` + minimumGHAWVersion + `"`},
		{"aw.yml", "\nmin-version: " + minimumGHAWVersion + "\n"},
		{"server/internal/sessionarchive/config.go", `const MinimumDuckDBVersion = "` + dashboardDuckDBVersion + `"`},
		{"server/internal/postgresconn/version.go", "const MinimumServerMajorVersion = 16\n"},
	} {
		if !strings.Contains(read(want.file), want.text) {
			t.Errorf("%s does not declare %q", want.file, want.text)
		}
	}
	if !strings.Contains(dashboardPostgresImage, ":16-") {
		t.Errorf("managed PostgreSQL image %s must satisfy the server's PostgreSQL 16 minimum", dashboardPostgresImage)
	}
}

func TestRuntimeRequirementHelpers(t *testing.T) {
	for requested, want := range map[string]string{"": minimumGHAWVersion, "v0.93.1": minimumGHAWVersion, "v1.4.7": minimumGHAWVersion, minimumGHAWVersion: minimumGHAWVersion, "v9.0.0": "v9.0.0"} {
		if got := requiredGHAWVersion(requested); got != want {
			t.Errorf("requiredGHAWVersion(%q) = %q, want %q", requested, got, want)
		}
	}
	for output, wantError := range map[string]string{
		"gh version 2.68.0 (2025-03-06)": "",
		"gh version 2.90.1 (2026-01-01)": "",
		"gh version 2.67.9 (2025-02-01)": "older than the required " + minimumGitHubCLIVersion,
		"not github cli":                 "unrecognized version",
	} {
		err := requireGitHubCLI(t.Context(), func(context.Context, ...string) (string, string, error) { return output, "", nil })
		if wantError == "" && err != nil || wantError != "" && (err == nil || !strings.Contains(err.Error(), wantError)) {
			t.Errorf("requireGitHubCLI(%q) = %v, want %q", output, err, wantError)
		}
	}
	if _, err := requireGHAW(t.Context(), func(context.Context, ...string) (string, string, error) {
		return "gh aw version v1.4.7", "", nil
	}); err == nil || !strings.Contains(err.Error(), "--pin "+minimumGHAWVersion) {
		t.Errorf("old gh-aw accepted or remediation missing: %v", err)
	}
}
