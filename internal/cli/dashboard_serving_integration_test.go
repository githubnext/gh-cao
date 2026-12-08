package cli

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"
)

func TestMain(m *testing.M) {
	if os.Getenv("CAO_TEST_SERVING_GH") == "1" {
		if slices.Equal(os.Args[1:], []string{"--version"}) {
			_, _ = fmt.Fprintln(os.Stdout, "gh version "+minimumGitHubCLIVersion[1:]+" (2025-03-06)")
			os.Exit(0)
		}
		if slices.Equal(os.Args[1:], []string{"aw", "version"}) {
			_, _ = fmt.Fprintln(os.Stdout, "gh aw version "+minimumGHAWVersion)
			os.Exit(0)
		}
		if slices.Equal(os.Args[1:], []string{"aw", "logs", "--help"}) {
			_, _ = fmt.Fprintln(os.Stdout, "--format jsonl")
			os.Exit(0)
		}
		fmt.Fprintln(os.Stderr, "GitHub acquisition intentionally unavailable in serving fixture")
		os.Exit(1)
	}
	os.Exit(runWithDashboardExecutable(m))
}

// runWithDashboardExecutable builds the native cao-dashboard once so local gh-aw
// projection exercises the same `normalize` subcommand releases bundle.
func runWithDashboardExecutable(m *testing.M) int {
	if os.Getenv("CAO_DASHBOARD_EXECUTABLE") != "" {
		return m.Run()
	}
	directory, err := os.MkdirTemp("", "cao-dashboard-test-")
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 1
	}
	defer func() { _ = os.RemoveAll(directory) }()
	executable := filepath.Join(directory, "cao-dashboard")
	if runtime.GOOS == "windows" {
		executable += ".exe"
	}
	build := exec.Command("go", "build", "-mod=readonly", "-o", executable, "./cmd/cao-dashboard")
	build.Dir = filepath.Join("..", "..", "server")
	if output, err := build.CombinedOutput(); err != nil {
		fmt.Fprintf(os.Stderr, "build cao-dashboard: %v\n%s", err, output)
		return 1
	}
	if err := os.Setenv("CAO_DASHBOARD_EXECUTABLE", executable); err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 1
	}
	return m.Run()
}

// This exercises the real native child, built site and PostgreSQL adapters;
// only GitHub acquisition is replaced with bounded synthetic evidence.
func TestDashboardServingIntegration(t *testing.T) {
	if os.Getenv("CAO_DASHBOARD_SERVING_INTEGRATION") != "1" {
		t.Skip("set CAO_DASHBOARD_SERVING_INTEGRATION=1 and CAO_DASHBOARD_TEST_SITE to an absolute built site directory")
	}
	admin := os.Getenv("CAO_DASHBOARD_TEST_POSTGRES_URL")
	managed := os.Getenv("CAO_DASHBOARD_TEST_DOCKER") == "1"
	dockerExplicit := os.Getenv("CAO_DASHBOARD_TEST_DOCKER_EXPLICIT") == "1"
	if admin == "" && !managed && !dockerExplicit {
		t.Fatal("selected integration requires CAO_DASHBOARD_TEST_POSTGRES_URL (disposable native PostgreSQL administrator URL), CAO_DASHBOARD_TEST_DOCKER=1, or CAO_DASHBOARD_TEST_DOCKER_EXPLICIT=1")
	}
	site := os.Getenv("CAO_DASHBOARD_TEST_SITE")
	if !filepath.IsAbs(site) {
		t.Fatal("selected integration requires CAO_DASHBOARD_TEST_SITE naming an absolute, real built site directory")
	}
	repository, err := filepath.Abs(filepath.Join("..", ".."))
	if err != nil {
		t.Fatal(err)
	}
	temporary := filepath.Join(repository, ".tmp")
	if err := os.MkdirAll(temporary, 0o700); err != nil {
		t.Fatal(err)
	}
	directory, err := os.MkdirTemp(temporary, ".dashboard serving integration-")
	if err != nil {
		t.Fatal(err)
	}
	directory, err = filepath.Abs(directory)
	if err != nil {
		t.Fatal(err)
	}
	// Match the physical host path Docker inspects, including macOS symlinks.
	directory, err = filepath.EvalSymlinks(directory)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := os.RemoveAll(directory); err != nil {
			t.Errorf("remove test-owned dashboard cache: %v", err)
		}
	})
	ctx, cancel := context.WithTimeout(t.Context(), 8*time.Minute)
	defer cancel()
	t.Setenv("CAO_POSTGRES_URL", "")
	binary := filepath.Join(directory, "native dashboard server")
	if runtime.GOOS == "windows" {
		binary += ".exe"
	}
	if prebuilt := os.Getenv("CAO_DASHBOARD_TEST_SERVER"); prebuilt != "" {
		content, err := os.ReadFile(prebuilt)
		if err != nil {
			t.Fatalf("read explicitly selected native server: %v", err)
		}
		if err := os.WriteFile(binary, content, 0o700); err != nil {
			t.Fatal(err)
		}
	} else {
		build := exec.CommandContext(ctx, "go", "build", "-mod=readonly", "-o", binary, "./cmd/cao-dashboard")
		build.Dir = filepath.Join(repository, "server")
		build.Env = append(os.Environ(), "GOOS="+runtime.GOOS, "GOARCH="+runtime.GOARCH)
		if output, err := build.CombinedOutput(); err != nil {
			t.Fatalf("build native cao-dashboard (Go and populated module caches required): %v\n%s", err, output)
		}
	}
	builtSite := filepath.Join(directory, "built dashboard site")
	if err := os.CopyFS(builtSite, os.DirFS(site)); err != nil {
		t.Fatalf("copy selected built site: %v", err)
	}
	if _, _, cleanup, err := dashboardServerAssets(dashboardOptions{server: binary, site: builtSite}); err != nil {
		t.Fatalf("selected integration requires complete built dashboard assets: %v", err)
	} else {
		cleanup()
	}
	if admin != "" {
		t.Run("explicit", func(t *testing.T) {
			runtimeURL := provisionDashboardServingPostgres(t, ctx, binary, admin)
			t.Run("synthetic-collection", func(t *testing.T) {
				runDashboardServingIntegration(t, ctx, binary, builtSite, filepath.Join(directory, "explicit backend"), runtimeURL, nil)
			})
			if cli := os.Getenv("CAO_DASHBOARD_TEST_CLI"); cli != "" {
				t.Run("cli-process", func(t *testing.T) {
					runDashboardServingCLIProcess(t, ctx, cli, binary, builtSite, filepath.Join(directory, "native CLI process"), runtimeURL)
				})
			} else {
				t.Log("CAO_DASHBOARD_TEST_CLI not supplied: native gh-cao process smoke unavailable; synthetic collection uses dashboardCommand")
			}
			runDashboardServingSessionArchiveIfSelected(t, ctx, binary, builtSite, filepath.Join(directory, "session archive"), runtimeURL)
		})
	}
	if managed {
		t.Run("managed", func(t *testing.T) {
			engine, err := selectDashboardEngine(ctx, "docker")
			if err != nil {
				t.Fatalf("selected managed integration requires local Docker with Linux containers: %v", err)
			}
			runDashboardServingIntegration(t, ctx, binary, builtSite, filepath.Join(directory, "managed backend"), "", &engine)
		})
	}
	if dockerExplicit {
		t.Run("docker-explicit", func(t *testing.T) {
			engine, err := selectDashboardEngine(ctx, "docker")
			if err != nil {
				t.Fatalf("selected Docker explicit integration requires local Docker with Linux containers: %v", err)
			}
			admin := startDashboardServingDockerPostgres(t, ctx, engine)
			runtimeURL := provisionDashboardServingPostgres(t, ctx, binary, admin)
			t.Run("synthetic-collection", func(t *testing.T) {
				runDashboardServingIntegration(t, ctx, binary, builtSite, filepath.Join(directory, "Docker explicit backend"), runtimeURL, nil)
			})
			if cli := os.Getenv("CAO_DASHBOARD_TEST_CLI"); cli != "" {
				t.Run("cli-process", func(t *testing.T) {
					runDashboardServingCLIProcess(t, ctx, cli, binary, builtSite, filepath.Join(directory, "Docker native CLI process"), runtimeURL)
				})
			} else {
				t.Log("CAO_DASHBOARD_TEST_CLI not supplied: native gh-cao process smoke unavailable")
			}
			runDashboardServingSessionArchiveIfSelected(t, ctx, binary, builtSite, filepath.Join(directory, "Docker session archive"), runtimeURL)
			t.Log("Docker-backed explicit PostgreSQL exercised; automatic managed-cache portability is not established")
		})
	}
}

// runDashboardServingSessionArchiveIfSelected exercises the opt-in DuckDB
// session archive end to end: CLI frames, the serving child as sole archive
// owner, stdin capture requests, real DuckDB Parquet publication and the
// authenticated archive query API.
func runDashboardServingSessionArchiveIfSelected(t *testing.T, ctx context.Context, binary, builtSite, directory, postgresURL string) {
	t.Helper()
	duckdb := os.Getenv("CAO_DASHBOARD_TEST_DUCKDB")
	if duckdb == "" {
		t.Log("CAO_DASHBOARD_TEST_DUCKDB not supplied: DuckDB session archive serving unavailable")
		return
	}
	t.Run("session-archive", func(t *testing.T) {
		if runtime.GOOS == "windows" {
			t.Fatal("the private session archive requires a POSIX host; do not select CAO_DASHBOARD_TEST_DUCKDB on Windows")
		}
		if !filepath.IsAbs(duckdb) {
			t.Fatal("CAO_DASHBOARD_TEST_DUCKDB must name an absolute DuckDB v2.0.0-or-newer executable")
		}
		runDashboardServingSessionArchive(t, ctx, binary, builtSite, directory, postgresURL, duckdb)
	})
}

func runDashboardServingSessionArchive(t *testing.T, parent context.Context, binary, builtSite, directory, postgresURL, duckdb string) {
	t.Helper()
	if err := os.Mkdir(directory, 0o700); err != nil {
		t.Fatal(err)
	}
	t.Chdir(directory)
	policy := filepath.Join(directory, "approved session policy.json")
	if err := os.WriteFile(policy, []byte(`{"version":"serving-test-approved","contentApproved":true,"rightsApproved":true,
"events":{"session.format":["version"],"session.collection":["complete"],"user.message":["content"]}}`), 0o600); err != nil {
		t.Fatal(err)
	}
	now := time.Now().UTC().Add(-time.Second)
	baseGH := dashboardTestGH(t, now)
	gh := func(ctx context.Context, args ...string) (string, string, error) {
		stdout, stderr, err := baseGH(ctx, args...)
		if err != nil || len(args) < 2 || args[0] != "run" || args[1] != "list" {
			return stdout, stderr, err
		}
		var runs []map[string]any
		if err := json.Unmarshal([]byte(stdout), &runs); err != nil {
			return "", "", err
		}
		for _, run := range runs {
			if run["databaseId"] == float64(123) {
				run["status"], run["conclusion"] = "completed", "success"
			}
		}
		content, err := json.Marshal(runs)
		return string(content), stderr, err
	}
	baseLogs := dashboardTestLogs(t)
	logs := func(ctx context.Context, request dashboardLogRequest) error {
		if err := baseLogs(ctx, request); err != nil {
			return err
		}
		usage := filepath.Join(request.Directory, "run-123", "usage")
		if err := os.MkdirAll(usage, 0o700); err != nil {
			return err
		}
		session := `{"type":"session.format","data":{"version":1}}
{"type":"session.collection","data":{"complete":true}}
{"type":"user.message","data":{"content":"approved serving archive message"}}
`
		if err := os.WriteFile(filepath.Join(usage, "aw_session.jsonl"), []byte(session), 0o600); err != nil {
			return err
		}
		return os.WriteFile(filepath.Join(usage, "aw_info.json"),
			[]byte(`{"repository":"`+request.Repository+`","run_id":123,"run_attempt":1}`), 0o600)
	}
	ctx, stop := context.WithTimeout(parent, 3*time.Minute)
	defer stop()
	output := &dashboardServingOutput{ready: make(chan string, 1)}
	cache := filepath.Join(directory, "private canonical cache")
	command := dashboardCommand("integration", gh, logs)
	command.SilenceUsage, command.SilenceErrors = true, true
	command.SetOut(output)
	command.SetErr(output)
	command.SetArgs([]string{
		"--repo", "octo/api", "--cache-dir", cache, "--server-executable", binary,
		"--site", builtSite, "--listen", "127.0.0.1:0", "--postgres-url", postgresURL,
		"--duration", "10m", "--refresh", "1m", "--count", "2",
		"--session-archive", "--session-archive-policy", policy, "--duckdb", duckdb,
	})
	done := make(chan error, 1)
	exited := make(chan struct{})
	go func() {
		done <- command.ExecuteContext(ctx)
		close(exited)
	}()
	t.Cleanup(func() {
		stop()
		select {
		case <-exited:
		case <-time.After(20 * time.Second):
			t.Error("session archive dashboard did not reap its native child after cancellation")
		}
	})
	var address string
	select {
	case address = <-output.ready:
	case err := <-done:
		t.Fatalf("session archive dashboard exited before serving: %v\n%s", err, output.diagnostics())
	case <-ctx.Done():
		t.Fatalf("session archive dashboard startup deadline: %v\n%s", ctx.Err(), output.diagnostics())
	}
	capability, err := url.Parse(address)
	if err != nil || capability.Query().Get("access_token") == "" {
		t.Fatal("session archive dashboard did not announce its local access capability")
	}
	if !strings.Contains(output.diagnostics(), "Session archive: "+filepath.Join(cache, "session-archive")) {
		t.Fatalf("ready message did not report the session archive:\n%s", output.diagnostics())
	}
	origin := capability.Scheme + "://" + capability.Host
	transport := &http.Transport{Proxy: nil}
	defer transport.CloseIdleConnections()
	client := &http.Client{Transport: transport, Timeout: 10 * time.Second}
	request := func(method, path, body, token string) (int, []byte, error) {
		request, err := http.NewRequestWithContext(ctx, method, origin+path, strings.NewReader(body))
		if err != nil {
			return 0, nil, err
		}
		if token != "" {
			request.Header.Set("Authorization", "Bearer "+token)
		}
		request.Header.Set("Content-Type", "application/json")
		response, err := client.Do(request)
		if err != nil {
			return 0, nil, err
		}
		defer func() { _ = response.Body.Close() }()
		content, err := io.ReadAll(io.LimitReader(response.Body, 4<<20))
		return response.StatusCode, content, err
	}
	token := capability.Query().Get("access_token")
	timeline := `{"kind":"timeline","repository":"octo/api","runId":"123","attempt":1}`
	if status, _, err := request(http.MethodPost, "/api/v1/session-archive/query", timeline, ""); err != nil ||
		status != http.StatusUnauthorized && status != http.StatusForbidden {
		t.Fatalf("unauthenticated archive query was not rejected: status=%d error=%v", status, err)
	}
	deadline := time.Now().Add(2 * time.Minute)
	for {
		status, content, err := request(http.MethodPost, "/api/v1/session-archive/query", timeline, token)
		var result struct {
			Generation uint64 `json:"generation"`
			Events     []struct {
				Type        string `json:"type"`
				RunID       string `json:"runId"`
				PayloadJSON string `json:"payloadJson"`
			} `json:"events"`
		}
		if err == nil && status == http.StatusOK && json.Unmarshal(content, &result) == nil && len(result.Events) == 3 {
			if result.Generation < 1 || result.Events[2].RunID != "123" ||
				!strings.Contains(result.Events[2].PayloadJSON, "approved serving archive message") {
				t.Fatalf("archive returned the wrong approved session content: %s", content)
			}
			break
		}
		select {
		case err := <-done:
			t.Fatalf("session archive dashboard exited before capture: %v\n%s", err, output.diagnostics())
		case <-ctx.Done():
			t.Fatalf("session archive capture canceled: %v", ctx.Err())
		case <-time.After(500 * time.Millisecond):
		}
		if time.Now().After(deadline) {
			_, archiveStatus, _ := request(http.MethodGet, "/api/v1/session-archive/status", "", token)
			var files []string
			_ = filepath.WalkDir(filepath.Join(cache, "session-archive"), func(path string, entry os.DirEntry, err error) error {
				if err == nil && !entry.IsDir() {
					files = append(files, strings.TrimPrefix(path, cache))
				}
				return nil
			})
			t.Fatalf("DuckDB archive never published run 123: status=%d error=%v body=%s\narchive status=%s\narchive files=%v\n%s",
				status, err, content, archiveStatus, files, output.diagnostics())
		}
	}
	status, content, err := request(http.MethodGet, "/api/v1/session-archive/status", "", token)
	if err != nil || status != http.StatusOK || !bytes.Contains(content, []byte(`"generation"`)) {
		t.Fatalf("archive status unavailable: status=%d error=%v body=%s", status, err, content)
	}
	for _, path := range []string{"session-archive", "session-archive/store"} {
		info, err := os.Stat(filepath.Join(cache, path))
		if err != nil || info.Mode().Perm() != 0o700 {
			t.Fatalf("%s is not a private archive directory: %v", path, err)
		}
	}
	stop()
	select {
	case err := <-done:
		if err != nil && !errors.Is(err, context.Canceled) && !errors.Is(err, context.DeadlineExceeded) {
			t.Fatalf("cancellation did not gracefully stop the archive dashboard: %v\n%s", err, output.diagnostics())
		}
	case <-time.After(20 * time.Second):
		t.Fatal("cancellation did not reap the archive dashboard child")
	}
}

func startDashboardServingDockerPostgres(t *testing.T, ctx context.Context, engine dashboardEngine) string {
	t.Helper()
	owner, err := dashboardPostgresSecret()
	if err != nil {
		t.Fatal(err)
	}
	password, err := dashboardPostgresSecret()
	if err != nil {
		t.Fatal(err)
	}
	name := "gh-cao-serving-explicit-" + owner[:24]
	t.Cleanup(func() {
		cleanup, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()
		found, err := engine.run(cleanup, "container", "ls", "--all", "--filter", "name=^"+name+"$", "--format", "{{.ID}}")
		if err != nil {
			t.Errorf("locate uniquely named Docker explicit fixture: %v", err)
			return
		}
		if strings.TrimSpace(string(found)) == "" {
			return
		}
		container, err := engine.inspectPostgres(cleanup, name)
		if err != nil || container.Config.Labels[dashboardPostgresLabel] != owner ||
			container.Config.Image != dashboardPostgresImage {
			t.Error("refusing Docker explicit cleanup: fixture owner or image mismatch")
			return
		}
		if _, err := engine.run(cleanup, "container", "rm", "--force", "--volumes", container.ID); err != nil {
			t.Errorf("remove uniquely owned Docker explicit fixture and anonymous volumes: %v", err)
		}
	})
	if _, err := engine.run(ctx, "image", "inspect", dashboardPostgresImage); err != nil {
		if _, err := engine.run(ctx, "pull", "--quiet", dashboardPostgresImage); err != nil {
			t.Fatalf("pull Docker explicit PostgreSQL fixture image: %v", err)
		}
	}
	// No host bind mounts or production managed-cache state: Docker owns this
	// fixture's disposable anonymous data volume on every host platform.
	if _, err := engine.run(ctx, "run", "--detach", "--name", name,
		"--label", dashboardPostgresLabel+"="+owner, "--publish", "127.0.0.1::5432",
		"--env", "POSTGRES_DB=cao_dashboard", "--env", "POSTGRES_USER=cao_bootstrap",
		"--env", "POSTGRES_PASSWORD="+password,
		dashboardPostgresImage, "postgres", "-c", "max_locks_per_transaction=512"); err != nil {
		t.Fatalf("start Docker explicit PostgreSQL fixture: %v", err)
	}
	container, err := engine.inspectPostgres(ctx, name)
	if err != nil || container.Config.Labels[dashboardPostgresLabel] != owner ||
		container.Config.Image != dashboardPostgresImage {
		t.Fatalf("Docker explicit PostgreSQL identity unavailable: %v", err)
	}
	ports := container.NetworkSettings.Ports["5432/tcp"]
	if len(ports) != 1 || ports[0].HostIP != "127.0.0.1" {
		t.Fatal("Docker explicit PostgreSQL must publish exactly one numeric-loopback port")
	}
	port := ports[0].HostPort
	if err := validateDashboardListen(net.JoinHostPort("127.0.0.1", port)); err != nil || port == "0" {
		t.Fatal("Docker explicit PostgreSQL published an invalid port")
	}
	ready, cancel := context.WithTimeout(ctx, time.Minute)
	defer cancel()
	for {
		if _, err := engine.run(ready, "exec", container.ID, "pg_isready", "-h", "127.0.0.1",
			"-U", "cao_bootstrap", "-d", "cao_dashboard"); err == nil {
			break
		}
		select {
		case <-ready.Done():
			t.Fatal("Docker explicit PostgreSQL did not become ready")
		case <-time.After(250 * time.Millisecond):
		}
	}
	address := &url.URL{Scheme: "postgres", Host: net.JoinHostPort("127.0.0.1", port),
		Path: "/cao_dashboard", User: url.UserPassword("cao_bootstrap", password), RawQuery: "sslmode=disable"}
	return address.String()
}

func runDashboardServingCLIProcess(t *testing.T, parent context.Context, cli, binary, builtSite, directory, postgresURL string) {
	t.Helper()
	if !filepath.IsAbs(cli) {
		t.Fatal("CAO_DASHBOARD_TEST_CLI must name an absolute native gh-cao executable")
	}
	if err := os.Mkdir(directory, 0o700); err != nil {
		t.Fatal(err)
	}
	policy := filepath.Join(directory, policyPath)
	dashboardConfigurationTestPolicy(t, policy, "octo/configured-first")
	ctx, cancel := context.WithTimeout(parent, 60*time.Second)
	defer cancel()
	output := &dashboardServingOutput{ready: make(chan string, 1)}
	command := exec.CommandContext(ctx, cli, "dashboard", "--repo", "octo/api",
		"--cache-dir", filepath.Join(directory, "offline canonical cache"),
		"--server-executable", binary, "--site", builtSite,
		"--listen", "127.0.0.1:0", "--duration", "30s", "--count", "2")
	command.Dir = directory
	// With no gh executable, credentials, or operator configuration, the real
	// CLI must fail preflight rather than silently serve without streaming.
	command.Env = append(dashboardServerEnvironment(), "PATH="+directory, "HOME="+directory,
		"USERPROFILE="+directory, "GH_PATH=", "CAO_POSTGRES_URL="+postgresURL)
	failed, err := command.CombinedOutput()
	if err == nil || !bytes.Contains(failed, []byte("GitHub CLI is unavailable")) {
		t.Fatalf("native gh-cao did not fail its missing-gh preflight: %v\n%s", err, failed)
	}
	if bytes.Contains(failed, []byte("access_token=")) {
		t.Fatal("native gh-cao served before its missing-gh preflight failed")
	}
	helper, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	// The native Go test executable advertises streaming support but rejects
	// all acquisition and installation, without a shell or production bypass.
	command = exec.CommandContext(ctx, cli, command.Args[1:]...)
	command.Dir = directory
	command.Env = append(dashboardServerEnvironment(), "PATH="+directory, "HOME="+directory,
		"USERPROFILE="+directory, "CAO_POSTGRES_URL="+postgresURL,
		"GH_PATH="+helper, "CAO_TEST_SERVING_GH=1")
	command.Stdout, command.Stderr = output, output
	command.WaitDelay = 10 * time.Second
	if err := command.Start(); err != nil {
		t.Fatalf("start explicitly selected native gh-cao: %v", err)
	}
	done := make(chan error, 1)
	exited := make(chan struct{})
	go func() {
		done <- command.Wait()
		close(exited)
	}()
	t.Cleanup(func() {
		cancel()
		select {
		case <-exited:
		case <-time.After(15 * time.Second):
			t.Error("native gh-cao process did not exit")
		}
	})
	var address string
	select {
	case address = <-output.ready:
	case err := <-done:
		t.Fatalf("native gh-cao exited before serving: %v\n%s", err, output.diagnostics())
	case <-ctx.Done():
		t.Fatalf("native gh-cao never announced readiness: %v\n%s", ctx.Err(), output.diagnostics())
	}
	capability, err := url.Parse(address)
	if err != nil || capability.Scheme != "http" || capability.User != nil ||
		net.ParseIP(capability.Hostname()) == nil || !net.ParseIP(capability.Hostname()).IsLoopback() ||
		capability.Query().Get("access_token") == "" {
		t.Fatal("native gh-cao did not announce a numeric-loopback dashboard capability")
	}
	origin := capability.Scheme + "://" + capability.Host
	transport := &http.Transport{Proxy: nil}
	defer transport.CloseIdleConnections()
	client := &http.Client{Transport: transport, Timeout: 3 * time.Second}
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, origin+"/", nil)
	if err != nil {
		t.Fatal(err)
	}
	request.Header.Set("Authorization", "Bearer "+capability.Query().Get("access_token"))
	response, err := client.Do(request)
	if err != nil {
		t.Fatalf("native gh-cao child did not serve its real dashboard: %v", err)
	}
	shell, err := io.ReadAll(io.LimitReader(response.Body, 4<<20))
	_ = response.Body.Close()
	if err != nil || response.StatusCode != http.StatusOK ||
		!bytes.Contains(shell, []byte(`<meta name="dashboard-data-backend" content="server-http">`)) {
		t.Fatalf("native gh-cao shell bootstrap failed: status=%d error=%v", response.StatusCode, err)
	}
	waitConfigured := func(present, absent string) {
		t.Helper()
		deadline := time.Now().Add(8 * time.Second)
		for {
			request, err := http.NewRequestWithContext(ctx, http.MethodPost, origin+"/api/v1/query",
				strings.NewReader(`{"sourceNames":["maintenance-repositories"]}`))
			if err != nil {
				t.Fatal(err)
			}
			request.Header.Set("Authorization", "Bearer "+capability.Query().Get("access_token"))
			request.Header.Set("Content-Type", "application/json")
			response, err := client.Do(request)
			if err != nil {
				t.Fatal(err)
			}
			var result struct {
				Sources map[string]struct {
					Rows []map[string]any `json:"rows"`
				} `json:"sources"`
			}
			decodeErr := json.NewDecoder(response.Body).Decode(&result)
			_ = response.Body.Close()
			found, removed, builtin := false, true, false
			for _, row := range result.Sources["maintenance-repositories"].Rows {
				found = found || row["repository"] == present
				removed = removed && row["repository"] != absent
				builtin = builtin || row["repository"] == "octo/api"
			}
			if response.StatusCode == http.StatusOK && decodeErr == nil && found && removed {
				if !builtin {
					t.Fatal("current dashboard repository disappeared when local configuration changed")
				}
				return
			}
			if time.Now().After(deadline) {
				t.Fatalf("configuration did not reload repository=%s absent=%s: status=%d %v\n%s",
					present, absent, response.StatusCode, decodeErr, output.diagnostics())
			}
			time.Sleep(100 * time.Millisecond)
		}
	}
	waitConfigured("octo/configured-first", "")
	dashboardConfigurationTestPolicy(t, policy, "octo/configured-first", "octo/configured-second")
	waitConfigured("octo/configured-second", "")
	dashboardConfigurationTestPolicy(t, policy, "octo/configured-second")
	waitConfigured("octo/configured-second", "octo/configured-first")
	if err := os.WriteFile(policy, []byte(`{"version":`), 0o600); err != nil {
		t.Fatal(err)
	}
	time.Sleep(1200 * time.Millisecond)
	waitConfigured("octo/configured-second", "octo/configured-first")
	if !strings.Contains(output.diagnostics(), "configuration reload failed") {
		t.Fatal("invalid configuration was not reported")
	}
	select {
	case err := <-done:
		if err != nil {
			t.Fatalf("native gh-cao did not exit cleanly at its bounded duration: %v\n%s", err, output.diagnostics())
		}
	case <-ctx.Done():
		t.Fatalf("native gh-cao exceeded its bounded duration: %v\n%s", ctx.Err(), output.diagnostics())
	}
	client.CloseIdleConnections()
	if response, err := client.Get(origin + "/api/readiness"); err == nil {
		_ = response.Body.Close()
		t.Fatal("native gh-cao left its dashboard child listening after exit")
	}
	t.Log("native gh-cao served real server-http assets and reaped its child; GitHub collection deliberately unavailable")
}

func provisionDashboardServingPostgres(t *testing.T, ctx context.Context, binary, admin string) string {
	t.Helper()
	address, err := url.Parse(admin)
	if err != nil || (address.Scheme != "postgres" && address.Scheme != "postgresql") || address.User == nil ||
		net.ParseIP(address.Hostname()) == nil || !net.ParseIP(address.Hostname()).IsLoopback() {
		t.Fatal("CAO_DASHBOARD_TEST_POSTGRES_URL must select an administrator of a disposable numeric-loopback PostgreSQL cluster")
	}
	if address.User.Username() != "cao_bootstrap" || address.Path != "/cao_dashboard" {
		t.Fatal("selected disposable PostgreSQL requires administrator cao_bootstrap and database cao_dashboard")
	}
	address.Scheme = "postgres"
	admin = address.String()
	password, err := dashboardPostgresSecret()
	if err != nil {
		t.Fatal(err)
	}
	command := exec.CommandContext(ctx, binary, "database", "provision-local",
		"--namespace", dashboardPostgresNamespace([]string{"octo/api"}))
	command.Env = append(dashboardServerEnvironment(), "CAO_DATABASE_ADMIN_URL="+admin,
		"CAO_LOCAL_POSTGRES_RUNTIME_PASSWORD="+password)
	if output, err := command.CombinedOutput(); err != nil {
		t.Fatalf("provision explicitly selected disposable PostgreSQL: %v\n%s", err, output)
	}
	address.User = url.UserPassword("cao_dashboard_runtime", password)
	parameters := address.Query()
	parameters.Set("search_path", "cao")
	address.RawQuery = parameters.Encode()
	return address.String()
}

func runDashboardServingIntegration(t *testing.T, ctx context.Context, binary, builtSite, directory, postgresURL string, engine *dashboardEngine) {
	t.Helper()
	if err := os.Mkdir(directory, 0o700); err != nil {
		t.Fatal(err)
	}
	// Keep the command's .gitignore update inside the uniquely owned workspace.
	t.Chdir(directory)
	cache := filepath.Join(directory, "private canonical cache")
	postgres := filepath.Join(cache, "postgres")
	if engine != nil {
		t.Cleanup(func() { cleanupDashboardServingPostgres(t, *engine, postgres) })
	}
	transport := &http.Transport{Proxy: nil}
	client := &http.Client{Transport: transport, Timeout: 5 * time.Second}
	t.Cleanup(transport.CloseIdleConnections)
	now := time.Now().UTC().Add(-time.Second)
	var previous dashboardPostgresState
	for phase := range 2 {
		output := &dashboardServingOutput{ready: make(chan string, 1)}
		session, stop := context.WithCancel(ctx)
		baseGH := dashboardTestGH(t, now)
		earlyAcquisition := make(chan struct{}, 1)
		gh := func(ctx context.Context, args ...string) (string, string, error) {
			if slices.Equal(args, []string{"aw", "logs", "--help"}) || slices.Equal(args, []string{"aw", "version"}) ||
				slices.Equal(args, []string{"--version"}) {
				return baseGH(ctx, args...)
			}
			if !output.hasAnnouncedReadiness() {
				select {
				case earlyAcquisition <- struct{}{}:
				default:
				}
				return "", "", fmt.Errorf("acquisition raced the native server's initial snapshot ingestion")
			}
			return baseGH(ctx, args...)
		}
		streamVisible := make(chan struct{})
		collectionFinished := make(chan struct{})
		logs := dashboardTestLogs(t)
		if phase == 0 {
			writeLogs := logs
			logs = func(ctx context.Context, request dashboardLogRequest) error {
				defer close(collectionFinished)
				return downloadDashboardLogs(ctx, request, func(ctx context.Context, _ []string, output io.Writer) error {
					if err := writeLogs(ctx, request); err != nil {
						return err
					}
					cached, err := readDashboardLogCache(request.Cache, request.Repository)
					if err != nil {
						return err
					}
					run := cached.Enriched["123"]
					run["workflow_path"] = ".github/workflows/agent.lock.yml"
					encoder := json.NewEncoder(output)
					if err := encoder.Encode(map[string]any{"type": "run", "run": run}); err != nil {
						return err
					}
					select {
					case <-streamVisible:
					case <-ctx.Done():
						return ctx.Err()
					}
					if err := encoder.Encode(map[string]any{"type": "summary", "data": map[string]any{"runs": []any{run}}}); err != nil {
						return err
					}
					return encoder.Encode(map[string]any{"type": "complete"})
				})
			}
		}
		command := dashboardCommand("integration", gh, logs)
		command.SilenceUsage, command.SilenceErrors = true, true
		command.SetOut(output)
		command.SetErr(output)
		args := []string{
			"--repo", "octo/api", "--cache-dir", cache, "--server-executable", binary,
			"--site", builtSite, "--container-engine", "docker", "--listen", "127.0.0.1:0",
			"--duration", "10m", "--refresh", "1m", "--count", "2",
		}
		if postgresURL != "" {
			args = append(args, "--postgres-url", postgresURL)
		}
		command.SetArgs(args)
		done := make(chan error, 1)
		exited := make(chan struct{})
		go func() {
			done <- command.ExecuteContext(session)
			close(exited)
		}()
		t.Cleanup(func() {
			stop()
			select {
			case <-exited:
			case <-time.After(20 * time.Second):
				t.Error("dashboard command did not reap its native child after cancellation")
			}
		})
		var address string
		select {
		case address = <-output.ready:
		case err := <-done:
			stop()
			t.Fatalf("dashboard phase %d exited before serving: %v\n%s", phase, err, output.diagnostics())
		case <-ctx.Done():
			stop()
			t.Fatalf("dashboard startup deadline: %v\n%s", ctx.Err(), output.diagnostics())
		}
		select {
		case <-earlyAcquisition:
			t.Fatal("collection began before the native server finished initial ingestion and announced readiness")
		default:
		}
		capability, err := url.Parse(address)
		if err != nil || capability.Scheme != "http" || capability.User != nil ||
			net.ParseIP(capability.Hostname()) == nil || !net.ParseIP(capability.Hostname()).IsLoopback() {
			t.Fatal("native dashboard did not announce a numeric loopback URL")
		}
		token := capability.Query().Get("access_token")
		if token == "" {
			t.Fatal("native dashboard did not announce its local access capability")
		}
		origin := capability.Scheme + "://" + capability.Host
		request := func(method, path, body string) (int, []byte, error) {
			request, err := http.NewRequestWithContext(session, method, origin+path, strings.NewReader(body))
			if err != nil {
				return 0, nil, err
			}
			request.Header.Set("Authorization", "Bearer "+token)
			request.Header.Set("Content-Type", "application/json")
			response, err := client.Do(request)
			if err != nil {
				return 0, nil, err
			}
			defer func() { _ = response.Body.Close() }()
			content, err := io.ReadAll(io.LimitReader(response.Body, 4<<20))
			return response.StatusCode, content, err
		}
		status, shell, err := request(http.MethodGet, "/", "")
		if err != nil || status != http.StatusOK ||
			!bytes.Contains(shell, []byte(`<meta name="dashboard-data-backend" content="server-http">`)) {
			t.Fatalf("real dashboard shell did not select server-http: status=%d error=%v", status, err)
		}
		deadline := time.Now().Add(90 * time.Second)
		for {
			lastStatus, content, err := request(http.MethodPost, "/api/v1/query",
				`{"sourceNames":["runs"],"pagination":{"runs":{"limit":5}}}`)
			var result struct {
				Revision int64 `json:"revision"`
				Sources  map[string]struct {
					Rows []map[string]any `json:"rows"`
				} `json:"sources"`
			}
			if err == nil && lastStatus == http.StatusOK && json.Unmarshal(content, &result) == nil {
				found := false
				for _, row := range result.Sources["runs"].Rows {
					found = found || (row["run"] == "123" && row["organization"] == "octo" &&
						row["repository"] == "api" && row["run-status"] == "in_progress")
				}
				if found && result.Revision > 0 {
					if phase == 0 {
						select {
						case <-collectionFinished:
							t.Fatal("collection finished before the streamed run became queryable in PostgreSQL")
						default:
						}
						close(streamVisible)
						select {
						case <-collectionFinished:
						case <-session.Done():
							t.Fatal("collection did not finish after publishing the streamed run")
						}
					}
					break
				}
			}
			select {
			case err := <-done:
				t.Fatalf("native dashboard exited during canonical query: %v\n%s", err, output.diagnostics())
			case <-session.Done():
				t.Fatalf("canonical query canceled: %v", session.Err())
			case <-time.After(250 * time.Millisecond):
			}
			if time.Now().After(deadline) {
				t.Fatalf("real declarative runs query never returned synthetic run 123: status=%d error=%v\n%s",
					lastStatus, err, output.diagnostics())
			}
		}
		status, readiness, err := request(http.MethodGet, "/api/readiness", "")
		var health struct {
			Ready bool `json:"ready"`
			Data  struct {
				Available bool `json:"available"`
			} `json:"data"`
		}
		if err != nil || status != http.StatusOK || json.Unmarshal(readiness, &health) != nil ||
			!health.Ready || !health.Data.Available {
			t.Fatalf("real PostgreSQL readiness failed: status=%d error=%v body=%s", status, err, readiness)
		}
		var state dashboardPostgresState
		if engine != nil {
			state, err = readDashboardPostgresState(filepath.Join(postgres, "state.json"))
			if err != nil || state.ContainerID == "" {
				t.Fatalf("managed PostgreSQL state was not persisted: %v", err)
			}
			container, err := engine.inspectPostgres(ctx, state.ContainerID)
			if err != nil || !container.State.Running {
				t.Fatalf("managed PostgreSQL is not a real running container: %v", err)
			}
			if _, err := validateDashboardPostgresContainer(container, state, dashboardPostgresDataLocation(runtime.GOOS, postgres)); err != nil {
				t.Fatal(err)
			}
			if phase == 1 && (state.ContainerID != previous.ContainerID || state.Owner != previous.Owner) {
				t.Fatal("restart replaced the persistent test-owned PostgreSQL container")
			}
		} else if _, err := os.Lstat(postgres); !os.IsNotExist(err) {
			t.Fatal("explicit PostgreSQL path unexpectedly created managed container state")
		}
		stop()
		select {
		case err := <-done:
			if err != nil {
				t.Fatalf("cancellation did not gracefully stop dashboard: %v\n%s", err, output.diagnostics())
			}
		case <-time.After(20 * time.Second):
			t.Fatal("cancellation did not reap the native dashboard child")
		}
		client.CloseIdleConnections()
		if phase == 0 && engine == nil {
			command := dashboardCollectCommand(baseGH, dashboardTestLogs(t))
			command.SetArgs([]string{"--repo", "octo/api", "--cache-dir", cache,
				"--server-executable", binary, "--site", builtSite, "--postgres-url", postgresURL, "--json", "--count", "2"})
			var report bytes.Buffer
			command.SetOut(&report)
			command.SetErr(&report)
			if err := command.ExecuteContext(ctx); err != nil {
				t.Fatalf("one-shot collect command failed against real PostgreSQL: %v\n%s", err, report.String())
			}
			var result struct {
				Status string             `json:"status"`
				Phases map[string]float64 `json:"phase_ms"`
				Counts map[string]int     `json:"retained_counts"`
			}
			if err := json.Unmarshal(report.Bytes(), &result); err != nil || result.Status != "completed" ||
				result.Phases["postgres"] <= 0 || result.Counts["runs"] != 1 {
				t.Fatalf("one-shot command did not exercise and measure real ingestion: %s, %v", report.String(), err)
			}
		}
		check, err := client.Get(origin + "/api/readiness")
		if err == nil {
			_ = check.Body.Close()
			t.Fatal("native dashboard listener survived command cancellation")
		}
		if phase == 0 && engine != nil {
			previous = state
			if _, err := engine.run(ctx, "stop", "--time", "10", state.ContainerID); err != nil {
				t.Fatalf("stop uniquely owned PostgreSQL before persistence/restart check: %v", err)
			}
		}
	}
}

type dashboardServingOutput struct {
	mutex     sync.Mutex
	buffer    bytes.Buffer
	ready     chan string
	announced bool
}

func (output *dashboardServingOutput) Write(value []byte) (int, error) {
	output.mutex.Lock()
	defer output.mutex.Unlock()
	n, err := output.buffer.Write(value)
	if _, rest, found := strings.Cut(output.buffer.String(), "Dashboard: "); found {
		if line, _, complete := strings.Cut(rest, "\n"); complete {
			if fields := strings.Fields(line); len(fields) > 0 {
				output.announced = true
				select {
				case output.ready <- fields[0]:
				default:
				}
			}
		}
	}
	return n, err
}

func (output *dashboardServingOutput) hasAnnouncedReadiness() bool {
	output.mutex.Lock()
	defer output.mutex.Unlock()
	return output.announced
}

func TestDashboardServingOutputCapturesProcessReadiness(t *testing.T) {
	output := &dashboardServingOutput{ready: make(chan string, 1)}
	address := "http://127.0.0.1:12345/?access_token=synthetic-test-capability#page-overview"
	// os/exec copies pipe output with io.Copy; do not promote Buffer.ReadFrom,
	// which would bypass Write's readiness notification and synchronization.
	reader := io.LimitReader(strings.NewReader("Dashboard: "+address), 1024)
	if _, err := io.Copy(output, reader); err != nil {
		t.Fatal(err)
	}
	if output.hasAnnouncedReadiness() {
		t.Fatal("incomplete pipe line marked the server ready for collection")
	}
	select {
	case <-output.ready:
		t.Fatal("incomplete pipe line announced a truncated dashboard URL")
	default:
	}
	if _, err := io.Copy(output, io.LimitReader(strings.NewReader("\n"), 1)); err != nil {
		t.Fatal(err)
	}
	if !output.hasAnnouncedReadiness() {
		t.Fatal("complete readiness line did not allow collection")
	}
	select {
	case actual := <-output.ready:
		if actual != address {
			t.Fatal("pipe copy announced the wrong dashboard URL")
		}
	default:
		t.Fatal("pipe copy bypassed dashboard readiness notification")
	}
	if strings.Contains(output.diagnostics(), "synthetic-test-capability") {
		t.Fatal("diagnostics exposed a dashboard access capability")
	}
}

func (output *dashboardServingOutput) diagnostics() string {
	output.mutex.Lock()
	defer output.mutex.Unlock()
	var redacted []string
	for _, line := range strings.Split(output.buffer.String(), "\n") {
		if strings.Contains(line, "access_token=") {
			line = "[local dashboard capability URL redacted]"
		}
		redacted = append(redacted, line)
	}
	return strings.Join(redacted, "\n")
}

func cleanupDashboardServingPostgres(t *testing.T, engine dashboardEngine, directory string) {
	t.Helper()
	state, err := readDashboardPostgresState(filepath.Join(directory, "state.json"))
	if os.IsNotExist(err) {
		return
	}
	if err != nil {
		t.Errorf("cannot safely identify test-owned PostgreSQL for cleanup: %v", err)
		return
	}
	// The deterministic name also finds a container created just before a setup
	// failure persisted its ID. Never enumerate or remove unrelated containers.
	name := dashboardPostgresName(directory)
	data := dashboardPostgresDataLocation(runtime.GOOS, directory)
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	if data.Volume {
		defer cleanupDashboardServingPostgresVolume(t, ctx, engine, data.Source, state.Owner)
	}
	found, err := engine.run(ctx, "container", "ls", "--all", "--filter", "name=^"+name+"$", "--format", "{{.ID}}")
	if err != nil {
		t.Errorf("locate uniquely named test PostgreSQL: %v", err)
		return
	}
	if strings.TrimSpace(string(found)) == "" {
		return
	}
	container, err := engine.inspectPostgres(ctx, name)
	if err != nil || container.Config.Labels[dashboardPostgresLabel] != state.Owner ||
		container.Config.Image != dashboardPostgresImage ||
		(state.ContainerID != "" && container.ID != state.ContainerID) {
		t.Error("refusing cleanup: container does not match test cache owner, image and identity")
		return
	}
	if err := validateDashboardPostgresOwnership(container, state, data); err != nil {
		t.Errorf("refusing to change permissions outside test-owned PostgreSQL data: %v", err)
		return
	}
	// Stop PostgreSQL before restoring ownership: a live server creates and
	// removes files under its data directory, which makes a recursive chown fail.
	if _, err := engine.run(ctx, "container", "rm", "--force", container.ID); err != nil {
		t.Errorf("remove uniquely owned test PostgreSQL: %v", err)
		return
	}
	if !data.Volume {
		// PostgreSQL changes its bind mount to its container UID. Restore the
		// invoking user's ownership before removing this private test workspace.
		owner := fmt.Sprintf("%d:%d", os.Getuid(), os.Getgid())
		if _, err := engine.run(ctx, "run", "--rm", "--network", "none", "--user", "0",
			"--label", dashboardPostgresLabel+"="+state.Owner,
			"--volume", data.Source+":/var/lib/postgresql/data:Z",
			"--entrypoint", "chown", dashboardPostgresImage,
			"-R", owner, "/var/lib/postgresql/data"); err != nil {
			t.Errorf("restore test-owned PostgreSQL cache ownership: %v", err)
		}
	}
}

// cleanupDashboardServingPostgresVolume removes only the uniquely named data
// volume whose owner label matches this test cache.
func cleanupDashboardServingPostgresVolume(t *testing.T, ctx context.Context, engine dashboardEngine, volume, owner string) {
	t.Helper()
	found, err := engine.run(ctx, "volume", "ls", "--quiet", "--filter", "name="+volume)
	if err != nil {
		t.Errorf("locate test-owned PostgreSQL data volume: %v", err)
		return
	}
	if !slices.Contains(strings.Fields(string(found)), volume) {
		return
	}
	labels, err := engine.run(ctx, "volume", "inspect", "--format", "{{index .Labels \""+dashboardPostgresLabel+"\"}}", volume)
	if err != nil || strings.TrimSpace(string(labels)) != owner {
		t.Errorf("refusing to remove PostgreSQL data volume not owned by this test cache: %v", err)
		return
	}
	if _, err := engine.run(ctx, "volume", "rm", volume); err != nil {
		t.Errorf("remove test-owned PostgreSQL data volume: %v", err)
	}
}
