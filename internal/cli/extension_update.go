package cli

import (
	"bufio"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"strconv"
	"strings"
	"sync"
	"time"
)

const (
	extensionReleaseRepository = "githubnext/gh-cao"
	extensionChannelLatest     = "latest"
	extensionChannelPrerelease = "prerelease"
	extensionReleaseCacheTTL   = 10 * time.Minute
)

var extensionReleaseTag = regexp.MustCompile(`^v(\d+)\.(\d+)\.(\d+)$`)

// errExtensionUpToDate reports that the requested channel offers nothing newer.
var errExtensionUpToDate = errors.New("the installed gh cao extension is already up to date")

// errExtensionUnsupported reports an installation that cannot be replaced in place.
var errExtensionUnsupported = errors.New("in-place gh cao updates are unavailable for this installation")

// errExtensionConflict reports a stale confirmation or an update already in progress.
var errExtensionConflict = errors.New("gh cao update conflict")

type extensionRelease struct {
	Tag         string `json:"tag_name"`
	Draft       bool   `json:"draft"`
	Prerelease  bool   `json:"prerelease"`
	URL         string `json:"html_url"`
	PublishedAt string `json:"published_at"`
}

type extensionUpdateStatus struct {
	Current         string `json:"current"`
	Channel         string `json:"channel"`
	Latest          string `json:"latest,omitempty"`
	LatestURL       string `json:"latestUrl,omitempty"`
	Prerelease      bool   `json:"prerelease,omitempty"`
	UpdateAvailable bool   `json:"updateAvailable"`
	Updatable       bool   `json:"updatable"`
	Reason          string `json:"reason,omitempty"`
	CheckError      string `json:"checkError,omitempty"`
	CheckedAt       string `json:"checkedAt"`
}

// extensionUpdater checks published gh cao releases and replaces the running
// release binary with a checksum-verified build. It never downgrades and never
// replaces development or source-checkout builds.
type extensionUpdater struct {
	version    string
	executable string
	reason     string
	list       func(context.Context) ([]extensionRelease, error)
	download   func(ctx context.Context, tag, directory string, assets ...string) error
	probe      func(ctx context.Context, binary string) (string, error)
	now        func() time.Time
	restart    chan struct{}

	mu       sync.Mutex
	releases []extensionRelease
	fetched  time.Time
	updating bool
}

type dashboardExtensionUpdaterKey struct{}

func newExtensionUpdater(version string, gh ghExecutor) *extensionUpdater {
	updater := &extensionUpdater{
		version: version,
		list: func(ctx context.Context) ([]extensionRelease, error) {
			stdout, _, err := gh(ctx, "api", "--hostname", "github.com",
				"repos/"+extensionReleaseRepository+"/releases?per_page=100")
			if err != nil {
				return nil, fmt.Errorf("list gh cao releases: %w", err)
			}
			var releases []extensionRelease
			if err := json.Unmarshal([]byte(stdout), &releases); err != nil {
				return nil, fmt.Errorf("parse gh cao releases: %w", err)
			}
			return releases, nil
		},
		download: func(ctx context.Context, tag, directory string, assets ...string) error {
			args := []string{"release", "download", tag, "--repo", "github.com/" + extensionReleaseRepository, "--dir", directory, "--clobber"}
			for _, asset := range assets {
				args = append(args, "--pattern", asset)
			}
			if _, _, err := gh(ctx, args...); err != nil {
				return fmt.Errorf("download gh cao %s: %w", tag, err)
			}
			return nil
		},
		probe: func(ctx context.Context, binary string) (string, error) {
			output, err := exec.CommandContext(ctx, binary, "--version").Output() // #nosec G204 -- staged checksum-verified release binary.
			return strings.TrimSpace(string(output)), err
		},
		now:     time.Now,
		restart: make(chan struct{}, 1),
	}
	updater.executable, updater.reason = extensionInstallTarget(version, runtime.GOOS)
	return updater
}

// extensionInstallTarget mirrors install-gh-cao.sh: only a released,
// non-symlinked binary outside a source checkout can be replaced in place.
func extensionInstallTarget(version, goos string) (string, string) {
	if goos == "windows" {
		return "", "in-place updates are not supported on Windows; rerun the installer"
	}
	if !extensionReleaseTag.MatchString(version) {
		return "", "development builds cannot be updated in place"
	}
	executable, err := os.Executable()
	if err != nil {
		return "", "the running gh cao executable could not be located"
	}
	info, err := os.Lstat(executable)
	if err != nil || info.Mode()&os.ModeSymlink != 0 || !info.Mode().IsRegular() {
		return "", "symlinked or non-regular gh cao executables cannot be updated in place"
	}
	if _, err := os.Lstat(filepath.Join(filepath.Dir(executable), ".git")); err == nil {
		return "", "source-checkout installations cannot be updated in place"
	}
	return executable, ""
}

func normalizeExtensionChannel(channel string) (string, error) {
	switch channel {
	case "", extensionChannelLatest:
		return extensionChannelLatest, nil
	case extensionChannelPrerelease:
		return extensionChannelPrerelease, nil
	}
	return "", errors.New("channel must be latest or prerelease")
}

func parseExtensionVersion(tag string) ([3]int, bool) {
	match := extensionReleaseTag.FindStringSubmatch(tag)
	if match == nil {
		return [3]int{}, false
	}
	var parsed [3]int
	for index := range parsed {
		value, err := strconv.Atoi(match[index+1])
		if err != nil {
			return [3]int{}, false
		}
		parsed[index] = value
	}
	return parsed, true
}

func compareExtensionVersions(left, right [3]int) int {
	for index := range left {
		if left[index] != right[index] {
			if left[index] < right[index] {
				return -1
			}
			return 1
		}
	}
	return 0
}

// selectExtensionRelease returns the highest published vX.Y.Z release for a
// channel. The latest channel excludes prereleases; drafts are never offered.
func selectExtensionRelease(releases []extensionRelease, channel string) (extensionRelease, bool) {
	var best extensionRelease
	var bestVersion [3]int
	found := false
	for _, release := range releases {
		if release.Draft || (release.Prerelease && channel != extensionChannelPrerelease) {
			continue
		}
		version, ok := parseExtensionVersion(release.Tag)
		if !ok {
			continue
		}
		if !found || compareExtensionVersions(version, bestVersion) > 0 {
			best, bestVersion, found = release, version, true
		}
	}
	return best, found
}

func (u *extensionUpdater) releaseList(ctx context.Context) ([]extensionRelease, error) {
	u.mu.Lock()
	if u.releases != nil && u.now().Sub(u.fetched) < extensionReleaseCacheTTL {
		releases := u.releases
		u.mu.Unlock()
		return releases, nil
	}
	u.mu.Unlock()
	releases, err := u.list(ctx)
	if err != nil {
		return nil, err
	}
	u.mu.Lock()
	u.releases, u.fetched = releases, u.now()
	u.mu.Unlock()
	return releases, nil
}

// Check reports whether the selected channel offers a newer release.
func (u *extensionUpdater) Check(ctx context.Context, channel string) (extensionUpdateStatus, error) {
	channel, err := normalizeExtensionChannel(channel)
	if err != nil {
		return extensionUpdateStatus{}, err
	}
	releases, err := u.releaseList(ctx)
	if err != nil {
		return extensionUpdateStatus{}, err
	}
	status := u.baseStatus(channel)
	release, found := selectExtensionRelease(releases, channel)
	if !found {
		return status, nil
	}
	status.Latest, status.LatestURL, status.Prerelease = release.Tag, release.URL, release.Prerelease
	current, ok := parseExtensionVersion(u.version)
	latest, _ := parseExtensionVersion(release.Tag)
	status.UpdateAvailable = ok && compareExtensionVersions(latest, current) > 0
	return status, nil
}

func (u *extensionUpdater) baseStatus(channel string) extensionUpdateStatus {
	return extensionUpdateStatus{
		Current: u.version, Channel: channel,
		Updatable: u.executable != "", Reason: u.reason,
		CheckedAt: u.now().UTC().Format(time.RFC3339),
	}
}

// Update installs the expected release for the channel and requests a restart.
// The expected tag must still be the channel's newest release so a stale page
// cannot install a different binary than the one the operator confirmed.
func (u *extensionUpdater) Update(ctx context.Context, channel, expected string) (string, error) {
	if u.executable == "" {
		return "", fmt.Errorf("%w: %s", errExtensionUnsupported, u.reason)
	}
	u.mu.Lock()
	if u.updating {
		u.mu.Unlock()
		return "", fmt.Errorf("%w: a gh cao update is already in progress", errExtensionConflict)
	}
	u.updating, u.releases = true, nil
	u.mu.Unlock()
	installed := false
	defer func() {
		u.mu.Lock()
		// A successful install stays locked until the process restarts.
		u.updating = installed
		u.mu.Unlock()
	}()
	status, err := u.Check(ctx, channel)
	if err != nil {
		return "", err
	}
	if !status.UpdateAvailable {
		return "", errExtensionUpToDate
	}
	if expected != "" && expected != status.Latest {
		return "", fmt.Errorf("%w: the %s channel now offers %s, not %s; check again before updating", errExtensionConflict, status.Channel, status.Latest, expected)
	}
	if err := u.install(ctx, status.Latest); err != nil {
		return "", err
	}
	installed = true
	return status.Latest, nil
}

func extensionReleaseAsset(goos, goarch string) string {
	asset := "gh-cao-" + goos + "-" + goarch
	if goos == "windows" {
		asset += ".exe"
	}
	return asset
}

func (u *extensionUpdater) install(ctx context.Context, tag string) error {
	asset := extensionReleaseAsset(runtime.GOOS, runtime.GOARCH)
	// Stage beside the executable so the final rename is atomic.
	staging, err := os.MkdirTemp(filepath.Dir(u.executable), ".install.")
	if err != nil {
		return fmt.Errorf("stage gh cao %s: %w", tag, err)
	}
	defer func() { _ = os.RemoveAll(staging) }()
	if err := u.download(ctx, tag, staging, asset, "checksums.txt"); err != nil {
		return err
	}
	binary := filepath.Join(staging, asset)
	expected, err := extensionAssetChecksum(filepath.Join(staging, "checksums.txt"), asset)
	if err != nil {
		return err
	}
	actual, err := fileSHA256(binary)
	if err != nil {
		return fmt.Errorf("hash gh cao %s: %w", tag, err)
	}
	if actual != expected {
		return fmt.Errorf("gh cao %s checksum mismatch for %s", tag, asset)
	}
	if err := os.Chmod(binary, 0o755); err != nil { // #nosec G302 -- installed executables must be runnable.
		return fmt.Errorf("prepare gh cao %s: %w", tag, err)
	}
	probeCtx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()
	reported, err := u.probe(probeCtx, binary)
	if err != nil || reported != "gh cao version "+tag {
		return fmt.Errorf("downloaded gh cao %s did not report the expected version", tag)
	}
	if err := os.Rename(binary, u.executable); err != nil {
		return fmt.Errorf("install gh cao %s: %w", tag, err)
	}
	return nil
}

func extensionAssetChecksum(path, asset string) (string, error) {
	file, err := os.Open(path) // #nosec G304 -- staged release checksum manifest.
	if err != nil {
		return "", fmt.Errorf("read release checksums: %w", err)
	}
	defer func() { _ = file.Close() }()
	scanner := bufio.NewScanner(io.LimitReader(file, 1<<20))
	for scanner.Scan() {
		fields := strings.Fields(scanner.Text())
		if len(fields) == 2 && strings.TrimPrefix(fields[1], "*") == asset {
			digest := strings.ToLower(fields[0])
			if decoded, err := hex.DecodeString(digest); err == nil && len(decoded) == sha256.Size {
				return digest, nil
			}
		}
	}
	return "", fmt.Errorf("release checksums do not list %s", asset)
}

func fileSHA256(path string) (string, error) {
	file, err := os.Open(path) // #nosec G304 -- staged release binary.
	if err != nil {
		return "", err
	}
	defer func() { _ = file.Close() }()
	digest := sha256.New()
	if _, err := io.Copy(digest, file); err != nil {
		return "", err
	}
	return hex.EncodeToString(digest.Sum(nil)), nil
}

// requestRestart asks the dashboard owner to restart into the new binary.
func (u *extensionUpdater) requestRestart() {
	select {
	case u.restart <- struct{}{}:
	default:
	}
}

func (u *extensionUpdater) register(mux *http.ServeMux, prefix string) {
	mux.HandleFunc("GET "+prefix+"/extension", func(w http.ResponseWriter, r *http.Request) {
		ctx, cancel := context.WithTimeout(r.Context(), 30*time.Second)
		defer cancel()
		channel, err := normalizeExtensionChannel(r.URL.Query().Get("channel"))
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		status, err := u.Check(ctx, channel)
		if err != nil {
			// Release lookup is advisory: offline or rate-limited dashboards
			// report an unknown release instead of failing the request.
			status = u.baseStatus(channel)
			status.CheckError = "published gh cao releases could not be read"
		}
		writeExtensionJSON(w, http.StatusOK, status)
	})
	mux.HandleFunc("POST "+prefix+"/extension/update", func(w http.ResponseWriter, r *http.Request) {
		var request struct {
			Channel string `json:"channel"`
			Version string `json:"version"`
		}
		if json.NewDecoder(http.MaxBytesReader(w, r.Body, 4096)).Decode(&request) != nil {
			http.Error(w, "invalid gh cao update request", http.StatusBadRequest)
			return
		}
		if _, err := normalizeExtensionChannel(request.Channel); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		ctx, cancel := context.WithTimeout(r.Context(), 5*time.Minute)
		defer cancel()
		version, err := u.Update(ctx, request.Channel, request.Version)
		switch {
		case errors.Is(err, errExtensionUnsupported):
			http.Error(w, err.Error(), http.StatusServiceUnavailable)
			return
		case errors.Is(err, errExtensionUpToDate), errors.Is(err, errExtensionConflict):
			http.Error(w, err.Error(), http.StatusConflict)
			return
		case err != nil:
			http.Error(w, err.Error(), http.StatusBadGateway)
			return
		}
		writeExtensionJSON(w, http.StatusAccepted, map[string]any{"version": version, "restarting": true})
		if flusher, ok := w.(http.Flusher); ok {
			flusher.Flush()
		}
		u.requestRestart()
	})
}

func writeExtensionJSON(w http.ResponseWriter, code int, value any) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(value)
}
