package cli

import (
	"context"
	"fmt"
	"strings"
)

// Minimum runtime dependency versions. install-gh-cao.sh, campaign manifests
// (min-version) and the server's DuckDB and PostgreSQL checks must stay aligned;
// runtime_requirements_test.go enforces that.
const (
	minimumGitHubCLIVersion = "v2.68.0"
	minimumGHAWVersion      = "v1.4.4"
)

// requireMinimumVersion fails closed when current is older than minimum.
func requireMinimumVersion(name, current, minimum, remediation string) error {
	if nativeCompareVersions(current, minimum) < 0 {
		return fmt.Errorf("%s %s is older than the required %s; %s", name, current, minimum, remediation)
	}
	return nil
}

// githubCLIVersion reads the gh version through the same executor CAO uses for
// GitHub operations so the validated binary is the one that will run.
func githubCLIVersion(ctx context.Context, gh ghExecutor) (string, error) {
	stdout, stderr, err := gh(ctx, "--version")
	if err != nil {
		return "", commandError("GitHub CLI is unavailable; install gh "+minimumGitHubCLIVersion+" or newer and ensure it is on PATH", stderr, err)
	}
	match := githubCLIVersionPattern.FindStringSubmatch(stdout)
	if len(match) != 2 {
		return "", fmt.Errorf("GitHub CLI returned an unrecognized version; ensure gh on PATH is GitHub CLI %s or newer", minimumGitHubCLIVersion)
	}
	return "v" + match[1], nil
}

func requireGitHubCLI(ctx context.Context, gh ghExecutor) error {
	version, err := githubCLIVersion(ctx, gh)
	if err != nil {
		return err
	}
	return requireMinimumVersion("GitHub CLI", version, minimumGitHubCLIVersion, "upgrade gh (https://cli.github.com) and retry")
}

// requireGHAW validates an installed gh-aw before CAO uses it; it never
// installs or upgrades the extension.
func requireGHAW(ctx context.Context, gh ghExecutor) (string, error) {
	version, err := nativeVersion(ctx, gh)
	if err != nil {
		return "", fmt.Errorf("%w; install github/gh-aw %s or newer with 'gh extension install github/gh-aw --pin %s --force'", err, minimumGHAWVersion, minimumGHAWVersion)
	}
	return version, requireMinimumVersion("gh-aw", version, minimumGHAWVersion, "run 'gh extension install github/gh-aw --pin "+minimumGHAWVersion+" --force' and retry")
}

// requiredGHAWVersion raises a manifest or policy requirement to CAO's minimum
// so an older pin can never select an unsupported gh-aw.
func requiredGHAWVersion(requested string) string {
	if strings.TrimSpace(requested) == "" || nativeCompareVersions(requested, minimumGHAWVersion) < 0 {
		return minimumGHAWVersion
	}
	return requested
}
