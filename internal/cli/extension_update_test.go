package cli

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"
	"time"
)

var testExtensionReleases = []extensionRelease{
	{Tag: "v0.2.15", Draft: true},
	{Tag: "v0.2.14", Prerelease: true, URL: "https://github.com/githubnext/gh-cao/releases/tag/v0.2.14"},
	{Tag: "v0.2.10", Prerelease: true},
	{Tag: "v0.2.5", URL: "https://github.com/githubnext/gh-cao/releases/tag/v0.2.5"},
	{Tag: "v0.10.0-rc1"},
	{Tag: "v0.2.4"},
}

func TestSelectExtensionReleaseHonorsChannel(t *testing.T) {
	latest, ok := selectExtensionRelease(testExtensionReleases, extensionChannelLatest)
	if !ok || latest.Tag != "v0.2.5" {
		t.Fatalf("latest = %#v", latest)
	}
	prerelease, ok := selectExtensionRelease(testExtensionReleases, extensionChannelPrerelease)
	if !ok || prerelease.Tag != "v0.2.14" {
		t.Fatalf("prerelease = %#v", prerelease)
	}
	// Numeric, not lexical, ordering.
	numeric, _ := selectExtensionRelease([]extensionRelease{{Tag: "v0.9.0"}, {Tag: "v0.10.0"}}, extensionChannelLatest)
	if numeric.Tag != "v0.10.0" {
		t.Fatalf("numeric = %s", numeric.Tag)
	}
	if _, ok := selectExtensionRelease([]extensionRelease{{Tag: "v1.0.0", Draft: true}}, extensionChannelPrerelease); ok {
		t.Fatal("drafts must never be offered")
	}
}

func fakeExtensionUpdater(t *testing.T, version string, binary []byte, checksum string) (*extensionUpdater, string, *int) {
	t.Helper()
	executable := filepath.Join(t.TempDir(), "gh-cao")
	if err := os.WriteFile(executable, []byte("old"), 0o755); err != nil { // #nosec G306 -- test executable.
		t.Fatal(err)
	}
	lists := 0
	asset := extensionReleaseAsset(runtime.GOOS, runtime.GOARCH)
	updater := &extensionUpdater{
		version: version, executable: executable, now: time.Now, restart: make(chan struct{}, 1),
		list: func(context.Context) ([]extensionRelease, error) {
			lists++
			return testExtensionReleases, nil
		},
		download: func(_ context.Context, tag, directory string, assets ...string) error {
			if !slices.Equal(assets, []string{asset, "checksums.txt"}) {
				t.Fatalf("download %s assets = %v", tag, assets)
			}
			if err := os.WriteFile(filepath.Join(directory, asset), binary, 0o600); err != nil {
				return err
			}
			return os.WriteFile(filepath.Join(directory, "checksums.txt"), []byte(checksum+"  "+asset+"\n"), 0o600)
		},
		probe: func(_ context.Context, path string) (string, error) {
			content, err := os.ReadFile(path) // #nosec G304 -- test staged binary.
			return "gh cao version " + strings.TrimPrefix(string(content), "binary "), err
		},
	}
	return updater, executable, &lists
}

func sha256Hex(content []byte) string {
	digest := sha256.Sum256(content)
	return hex.EncodeToString(digest[:])
}

func TestExtensionUpdaterCheckCachesReleases(t *testing.T) {
	updater, _, lists := fakeExtensionUpdater(t, "v0.2.5", nil, "")
	latest, err := updater.Check(t.Context(), "")
	if err != nil || latest.Channel != "latest" || latest.Latest != "v0.2.5" || latest.UpdateAvailable || !latest.Updatable {
		t.Fatalf("latest = %#v, %v", latest, err)
	}
	prerelease, err := updater.Check(t.Context(), "prerelease")
	if err != nil || prerelease.Latest != "v0.2.14" || !prerelease.UpdateAvailable || !prerelease.Prerelease {
		t.Fatalf("prerelease = %#v, %v", prerelease, err)
	}
	if *lists != 1 {
		t.Fatalf("release list calls = %d", *lists)
	}
	if _, err := updater.Check(t.Context(), "nightly"); err == nil {
		t.Fatal("unknown channel accepted")
	}
	updater.version = "dev"
	development, err := updater.Check(t.Context(), "prerelease")
	if err != nil || development.UpdateAvailable {
		t.Fatalf("development builds must not claim an update: %#v", development)
	}
}

func TestExtensionUpdaterInstallsVerifiedRelease(t *testing.T) {
	binary := []byte("binary v0.2.14")
	updater, executable, _ := fakeExtensionUpdater(t, "v0.2.5", binary, sha256Hex(binary))
	if _, err := updater.Update(t.Context(), "latest", "v0.2.5"); !errors.Is(err, errExtensionUpToDate) {
		t.Fatalf("latest channel update err = %v", err)
	}
	if _, err := updater.Update(t.Context(), "prerelease", "v0.2.10"); !errors.Is(err, errExtensionConflict) || !strings.Contains(err.Error(), "now offers v0.2.14") {
		t.Fatalf("stale confirmation err = %v", err)
	}
	version, err := updater.Update(t.Context(), "prerelease", "v0.2.14")
	if err != nil || version != "v0.2.14" {
		t.Fatalf("update = %q, %v", version, err)
	}
	if content, _ := os.ReadFile(executable); string(content) != string(binary) { // #nosec G304 -- test executable.
		t.Fatalf("installed = %q", content)
	}
	if entries, _ := os.ReadDir(filepath.Dir(executable)); len(entries) != 1 {
		t.Fatalf("staging was not removed: %v", entries)
	}
	if _, err := updater.Update(t.Context(), "prerelease", "v0.2.14"); !errors.Is(err, errExtensionConflict) {
		t.Fatal("a second update must wait for the restart")
	}
}

func TestExtensionUpdaterRejectsUnverifiedRelease(t *testing.T) {
	binary := []byte("binary v0.2.14")
	updater, executable, _ := fakeExtensionUpdater(t, "v0.2.5", binary, sha256Hex([]byte("other")))
	if _, err := updater.Update(t.Context(), "prerelease", "v0.2.14"); err == nil || !strings.Contains(err.Error(), "checksum mismatch") {
		t.Fatalf("checksum err = %v", err)
	}
	if content, _ := os.ReadFile(executable); string(content) != "old" { // #nosec G304 -- test executable.
		t.Fatalf("checksum mismatch replaced executable: %q", content)
	}
	wrongVersion := []byte("binary v0.2.13")
	updater, executable, _ = fakeExtensionUpdater(t, "v0.2.5", wrongVersion, sha256Hex(wrongVersion))
	if _, err := updater.Update(t.Context(), "prerelease", "v0.2.14"); err == nil || !strings.Contains(err.Error(), "expected version") {
		t.Fatalf("version err = %v", err)
	}
	if content, _ := os.ReadFile(executable); string(content) != "old" { // #nosec G304 -- test executable.
		t.Fatalf("unverified release replaced executable: %q", content)
	}
	updater.executable, updater.reason = "", "development builds cannot be updated in place"
	if _, err := updater.Update(t.Context(), "prerelease", "v0.2.14"); !errors.Is(err, errExtensionUnsupported) {
		t.Fatalf("unsupported err = %v", err)
	}
}

func TestExtensionInstallTargetRejectsUnsupportedInstallations(t *testing.T) {
	if _, reason := extensionInstallTarget("dev", "linux"); reason == "" {
		t.Fatal("development build accepted")
	}
	if _, reason := extensionInstallTarget("v0.2.5", "windows"); reason == "" {
		t.Fatal("windows accepted")
	}
}

func TestExtensionUpdateAdapterRoutesRequestRestart(t *testing.T) {
	binary := []byte("binary v0.2.14")
	updater, _, _ := fakeExtensionUpdater(t, "v0.2.5", binary, sha256Hex(binary))
	mux := http.NewServeMux()
	prefix := "/" + strings.Repeat("a", 48)
	updater.register(mux, prefix)
	check := httptest.NewRecorder()
	mux.ServeHTTP(check, httptest.NewRequestWithContext(t.Context(), http.MethodGet, prefix+"/extension?channel=prerelease", nil))
	var status extensionUpdateStatus
	if check.Code != http.StatusOK || json.Unmarshal(check.Body.Bytes(), &status) != nil || status.Latest != "v0.2.14" {
		t.Fatalf("check = %d %s", check.Code, check.Body)
	}
	conflict := httptest.NewRecorder()
	mux.ServeHTTP(conflict, httptest.NewRequestWithContext(t.Context(), http.MethodPost, prefix+"/extension/update",
		strings.NewReader(`{"channel":"latest","version":"v0.2.5"}`)))
	if conflict.Code != http.StatusConflict || len(updater.restart) != 0 {
		t.Fatalf("conflict = %d restart = %d", conflict.Code, len(updater.restart))
	}
	update := httptest.NewRecorder()
	mux.ServeHTTP(update, httptest.NewRequestWithContext(t.Context(), http.MethodPost, prefix+"/extension/update",
		strings.NewReader(`{"channel":"prerelease","version":"v0.2.14"}`)))
	if update.Code != http.StatusAccepted || !strings.Contains(update.Body.String(), `"restarting":true`) || len(updater.restart) != 1 {
		t.Fatalf("update = %d %s restart = %d", update.Code, update.Body, len(updater.restart))
	}
}

func TestDashboardRestartPreservesListenerAndToken(t *testing.T) {
	args := dashboardRestartArguments("/bin/gh-cao", []string{"dashboard", "--listen", "127.0.0.1:0"}, "127.0.0.1:4567")
	if !slices.Equal(args, []string{"/bin/gh-cao", "dashboard", "--listen", "127.0.0.1:0", "--listen", "127.0.0.1:4567"}) {
		t.Fatalf("args = %v", args)
	}
	env := dashboardRestartEnvironment([]string{"HOME=/home", dashboardAccessTokenEnvironment + "=old"}, "new")
	if !slices.Equal(env, []string{"HOME=/home", dashboardAccessTokenEnvironment + "=new"}) {
		t.Fatalf("env = %v", env)
	}
	token := strings.Repeat("t", 40)
	t.Setenv(dashboardAccessTokenEnvironment, token)
	inherited, err := dashboardAccessToken()
	if err != nil || inherited != token {
		t.Fatalf("inherited = %q, %v", inherited, err)
	}
	if _, present := os.LookupEnv(dashboardAccessTokenEnvironment); present {
		t.Fatal("inherited token must be removed from the process environment")
	}
	generated, err := dashboardAccessToken()
	if err != nil || len(generated) != 64 || generated == token {
		t.Fatalf("generated = %q, %v", generated, err)
	}
}

func TestExtensionUpdateStatusReportsUnavailableReleaseList(t *testing.T) {
	updater, _, _ := fakeExtensionUpdater(t, "v0.2.5", nil, "")
	updater.list = func(context.Context) ([]extensionRelease, error) { return nil, errors.New("offline") }
	mux := http.NewServeMux()
	updater.register(mux, "/api")
	recorder := httptest.NewRecorder()
	mux.ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, "/api/extension?channel=prerelease", nil))
	var status extensionUpdateStatus
	if recorder.Code != http.StatusOK || json.Unmarshal(recorder.Body.Bytes(), &status) != nil {
		t.Fatalf("status = %d %s", recorder.Code, recorder.Body)
	}
	if status.CheckError == "" || status.Latest != "" || status.UpdateAvailable || status.Channel != "prerelease" {
		t.Fatalf("unavailable release list = %#v", status)
	}
	recorder = httptest.NewRecorder()
	mux.ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, "/api/extension?channel=nightly", nil))
	if recorder.Code != http.StatusBadRequest {
		t.Fatalf("unknown channel status = %d", recorder.Code)
	}
}
