package cli

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"slices"
	"strings"
	"sync"
	"time"
)

var dashboardWorkflowTarget = regexp.MustCompile(`^(?:\.github/workflows/)?[A-Za-z0-9][A-Za-z0-9_.-]*(?:\.md)?$`)
var dashboardSourceTarget = regexp.MustCompile(`^https://github\.com/[A-Za-z0-9][A-Za-z0-9-]*/[A-Za-z0-9._-]+(?:/[A-Za-z0-9._-]+)*$`)

var dashboardEnrollmentPattern = regexp.MustCompile(`^[A-Za-z0-9_.*-]+/[A-Za-z0-9_.*-]+$`)
var dashboardPinnedPackage = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9-]*/[A-Za-z0-9._-]+(?:/[A-Za-z0-9._-]+)*@[a-f0-9]{40}$`)

func dashboardInstallArgs(args []string) bool {
	source := ""
	if len(args) == 2 && args[0] == "add" {
		source = args[1]
	}
	return len(source) <= 200 && !strings.Contains(source, "..") && dashboardPinnedPackage.MatchString(source)
}

// dashboardOnboardingWorkflow is the only standalone workflow the dashboard
// onboarding may publish or run; other workflows use the CLI directly.
const dashboardOnboardingWorkflow = "daily-repo-status"

// dashboardPublishArgs reports whether args add the onboarding workflow and
// publish it to the control repository's default branch.
func dashboardPublishArgs(args []string) bool {
	return slices.Equal(args, []string{"add", dashboardOnboardingWorkflow, "--publish"})
}

// dashboardRunArgs reports whether args dispatch one review-mode run of the
// onboarding workflow for one exact repository in the selected scope.
func dashboardRunArgs(args, repositories []string) bool {
	return len(args) == 4 && args[0] == "run" && args[1] == dashboardOnboardingWorkflow &&
		args[2] == "--target" && repositoryPattern.MatchString(args[3]) && !strings.Contains(args[3], "..") &&
		nativeRepositoryOperationsAllowed(args[3]) && slices.Contains(repositories, strings.ToLower(args[3]))
}

func nativeRepositoryOperationsAllowed(repository string) bool {
	return !strings.EqualFold(repository, "github/gh-aw")
}

// dashboardEnrollmentArgs reports whether args stage local review-mode
// enrollment. The pattern is new by definition, so scope does not apply.
func dashboardEnrollmentArgs(args []string) bool {
	return len(args) == 3 && args[0] == "repos" && args[1] == "add" && len(args[2]) <= 200 &&
		!strings.Contains(args[2], "..") && dashboardEnrollmentPattern.MatchString(args[2])
}

func dashboardSetupArgs(args []string) bool {
	return len(args) == 3 && args[0] == "setup" && args[1] == "--repository" && len(args[2]) <= 200 &&
		!strings.Contains(args[2], "..") && dashboardEnrollmentPattern.MatchString(args[2])
}

func dashboardRuntimeArgs(args []string) bool {
	return slices.Equal(args, []string{"setup", "runtime"})
}

func dashboardInitArgs(args []string) bool {
	return slices.Equal(args, []string{"init"})
}

// dashboardCampaignArgs reports whether args control one declared campaign.
// The native command validates the campaign against the local policy.
func dashboardCampaignArgs(args []string) bool {
	if len(args) == 4 && args[0] == "campaigns" && args[1] == "mode" && (args[2] == "live" || args[2] == "preview") {
		return len(args[3]) <= 100 && slugPattern.MatchString(args[3])
	}
	return len(args) == 3 && args[0] == "campaigns" && (args[1] == "enable" || args[1] == "disable") &&
		len(args[2]) <= 100 && slugPattern.MatchString(args[2])
}

func dashboardActionArgs(args, repositories []string) error {
	if dashboardCampaignArgs(args) || dashboardInstallArgs(args) || dashboardPublishArgs(args) || dashboardInitArgs(args) || dashboardRuntimeArgs(args) {
		return nil
	}
	if len(args) > 0 && args[0] == "run" {
		if !dashboardRunArgs(args, repositories) {
			return errors.New("dashboard review runs require daily-repo-status and one exact repository in the selected scope")
		}
		return nil
	}
	if dashboardSetupArgs(args) {
		if len(args) == 3 && !nativeRepositoryOperationsAllowed(args[2]) {
			return errors.New("github/gh-aw is excluded from CAO operations")
		}
		return nil
	}
	if dashboardEnrollmentArgs(args) {
		if !nativeRepositoryOperationsAllowed(args[2]) {
			return errors.New("github/gh-aw is excluded from CAO operations")
		}
		return nil
	}
	if len(args) == 0 || !slices.Contains([]string{"upgrade", "update", "disable", "enable"}, args[0]) {
		return errors.New("only CAO setup, repository enrollment, campaign control, and gh-aw maintenance commands are supported")
	}
	options := args[1:]
	if args[0] != "upgrade" && len(options) > 0 && !strings.HasPrefix(options[0], "--") {
		target := options[0]
		if strings.Contains(target, "..") || !dashboardWorkflowTarget.MatchString(target) &&
			(args[0] != "update" || !dashboardSourceTarget.MatchString(target)) {
			return errors.New("maintenance requires an exact workflow or GitHub update source")
		}
		options = options[1:]
	}
	repository, publish := "", false
	seen := map[string]bool{}
	for index := 0; index < len(options); index++ {
		option := options[index]
		if seen[option] {
			return errors.New("repeated maintenance option")
		}
		seen[option] = true
		switch option {
		case "--repo":
			if index+1 == len(options) {
				return errors.New("maintenance requires an exact repository")
			}
			index++
			repository = strings.ToLower(options[index])
		case "--create-pull-request":
			if args[0] == "disable" || args[0] == "enable" {
				return errors.New("enable/disable does not publish a pull request")
			}
			publish = true
		case "--pre-releases":
			if args[0] != "upgrade" {
				return errors.New("pre-releases is supported only for compiler upgrades")
			}
		default:
			return errors.New("unsupported maintenance option")
		}
	}
	if !nativeRepositoryOperationsAllowed(repository) {
		return errors.New("github/gh-aw is excluded from CAO operations")
	}
	if (args[0] != "disable" && args[0] != "enable" && !publish) || !slices.Contains(repositories, repository) || repository == "" {
		return errors.New("maintenance requires pull-request publication within the selected repository scope")
	}
	return nil
}

type dashboardActionEvent struct {
	Stream   string `json:"stream,omitempty"`
	Data     string `json:"data,omitempty"`
	Complete bool   `json:"complete,omitempty"`
	ExitCode *int   `json:"exitCode,omitempty"`
}

// Output stays line-framed so a registered credential cannot straddle RPC frames.
type dashboardActionWriter struct {
	stream     string
	buffer     []byte
	suppressed bool
	secrets    []string
	send       func(dashboardActionEvent) error
}

func (w *dashboardActionWriter) Write(data []byte) (int, error) {
	for _, value := range data {
		if value == '\n' {
			if err := w.flush(); err != nil {
				return 0, err
			}
		} else if !w.suppressed {
			w.buffer = append(w.buffer, value)
			if len(w.buffer) > 8192 {
				w.buffer = nil
				w.suppressed = true
			}
		}
	}
	return len(data), nil
}

func (w *dashboardActionWriter) flush() error {
	data := string(w.buffer)
	if w.suppressed {
		data = "[Overlong command output line suppressed.]"
	}
	for _, secret := range w.secrets {
		data = strings.ReplaceAll(data, secret, "[REDACTED]")
		// Conservatively suppress a credential prefix at EOF.
		for size := min(len(secret)-1, len(data)); size > 3; size-- {
			if strings.HasSuffix(data, secret[:size]) {
				data = data[:len(data)-size] + "[REDACTED]"
				break
			}
		}
	}
	w.buffer, w.suppressed = nil, false
	return w.send(dashboardActionEvent{Stream: w.stream, Data: data + "\n"})
}

func startDashboardActionAdapter(ctx context.Context, repositories []string, cache string, ingest chan<- struct{}, server ...string) (string, func(), error) {
	executable, err := os.Executable()
	if err != nil {
		return "", nil, err
	}
	return startDashboardActionAdapterWithExecutable(ctx, repositories, cache, executable, ingest, server...)
}

// ingest, when non-nil, receives coalesced operator requests to start an
// ingestion pass now. It must be buffered; requests never block the adapter.
func startDashboardActionAdapterWithExecutable(ctx context.Context, repositories []string, cache, executable string, ingest chan<- struct{}, catalogServer ...string) (string, func(), error) {
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return "", nil, err
	}
	capability := func() (string, error) {
		data := make([]byte, 24)
		_, err := rand.Read(data)
		return "/" + hex.EncodeToString(data), err
	}
	adapterPrefix, err := capability()
	if err != nil {
		_ = listener.Close()
		return "", nil, err
	}
	adapterCtx, cancel := context.WithCancel(ctx)
	var executions sync.Mutex
	active := map[string]context.CancelFunc{}
	canceled := map[string]bool{}
	mux := http.NewServeMux()
	controlCheckout, err := os.Getwd()
	if err != nil {
		controlCheckout = ""
	}
	controlRepository := ""
	if controlCheckout != "" && setupCheckoutRoot(ctx) == nil {
		controlRepository = dashboardCheckoutRepository(ctx)
	}
	marketplaceRuntime := func(ctx context.Context) (bool, error) {
		ctx, cancel := context.WithTimeout(ctx, 3*time.Second)
		defer cancel()
		if controlRepository == "" || !nativeRepositoryOperationsAllowed(controlRepository) ||
			setupCheckoutRoot(ctx) != nil || dashboardCheckoutRepository(ctx) != controlRepository {
			return false, errors.New("marketplace requires the original GitHub control checkout root")
		}
		return setupRuntimeComplete()
	}
	mux.HandleFunc("GET "+adapterPrefix+"/marketplace/runtime", func(w http.ResponseWriter, r *http.Request) {
		ready, err := marketplaceRuntime(r.Context())
		if err != nil {
			http.Error(w, "CAO runtime state could not be verified in the local control checkout", http.StatusServiceUnavailable)
			return
		}
		state := "missing"
		if ready {
			state = "ready"
		}
		w.Header().Set("Content-Type", "application/json")
		w.Header().Set("Cache-Control", "no-store")
		_ = json.NewEncoder(w).Encode(map[string]string{"repository": controlRepository, "state": state})
	})
	if len(catalogServer) > 0 {
		mux.HandleFunc("GET "+adapterPrefix+"/marketplace", dashboardMarketplaceHandler(catalogServer[0], policyPath))
	}
	defaultOwner := ""
	if len(repositories) > 0 {
		defaultOwner, _, _ = strings.Cut(repositories[0], "/")
	}
	mux.HandleFunc("POST "+adapterPrefix+"/repositories/search", func(w http.ResponseWriter, r *http.Request) {
		dashboardRepositorySearchScoped(w, r, defaultOwner, adapterCtx, repositories)
	})
	mux.HandleFunc("GET "+adapterPrefix+"/repositories/{owner}/{repo}/update-access", func(w http.ResponseWriter, r *http.Request) {
		repository := strings.ToLower(r.PathValue("owner") + "/" + r.PathValue("repo"))
		if !repositoryPattern.MatchString(repository) || strings.Contains(repository, "..") || len(repository) > 200 {
			http.Error(w, "invalid repository identity", http.StatusBadRequest)
			return
		}
		scope, err := dashboardUpdateRepositories(r.Context(), repositories)
		if err != nil {
			http.Error(w, "managed update scope is unavailable; fix the local CAO configuration", http.StatusServiceUnavailable)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		w.Header().Set("Cache-Control", "no-store")
		_ = json.NewEncoder(w).Encode(map[string]bool{"allowed": slices.Contains(scope, repository)})
	})
	mux.HandleFunc("POST "+adapterPrefix+"/cancel", func(w http.ResponseWriter, r *http.Request) {
		id := r.Header.Get("X-Command-ID")
		if !dashboardRunID.MatchString(id) {
			http.Error(w, "invalid command identity", http.StatusBadRequest)
			return
		}
		executions.Lock()
		canceled[id] = true
		if stop := active[id]; stop != nil {
			stop()
		}
		executions.Unlock()
		w.WriteHeader(http.StatusAccepted)
	})
	if ingest != nil {
		mux.HandleFunc("POST "+adapterPrefix+"/ingest", func(w http.ResponseWriter, _ *http.Request) {
			select {
			case ingest <- struct{}{}:
			default:
			}
			w.WriteHeader(http.StatusAccepted)
		})
	}
	updater, _ := ctx.Value(dashboardExtensionUpdaterKey{}).(*extensionUpdater)
	if updater != nil {
		updater.register(mux, adapterPrefix)
	}
	mux.HandleFunc("POST "+adapterPrefix+"/execute", func(w http.ResponseWriter, r *http.Request) {
		var args []string
		if json.NewDecoder(http.MaxBytesReader(w, r.Body, 8192)).Decode(&args) != nil {
			http.Error(w, "invalid scoped maintenance command", http.StatusForbidden)
			return
		}
		scope := repositories
		if len(args) > 0 && (args[0] == "update" || args[0] == "upgrade") {
			var err error
			scope, err = dashboardUpdateRepositories(adapterCtx, repositories)
			if err != nil {
				http.Error(w, "managed update scope is unavailable; no command was started", http.StatusForbidden)
				return
			}
		} else if len(args) > 0 && args[0] == "run" {
			var err error
			scope, err = dashboardReviewRepositories(adapterCtx, repositories)
			if err != nil {
				http.Error(w, "review-run scope is unavailable; no command was started", http.StatusForbidden)
				return
			}
		}
		if dashboardActionArgs(args, scope) != nil {
			http.Error(w, "invalid scoped maintenance command", http.StatusForbidden)
			return
		}
		id := r.Header.Get("X-Command-ID")
		if !dashboardRunID.MatchString(id) {
			http.Error(w, "invalid command identity", http.StatusBadRequest)
			return
		}
		executionCtx, stop := context.WithTimeout(adapterCtx, 15*time.Minute)
		defer stop()
		stopRequest := context.AfterFunc(r.Context(), stop)
		defer stopRequest()
		executions.Lock()
		if active[id] != nil {
			executions.Unlock()
			http.Error(w, "command already executing", http.StatusConflict)
			return
		}
		active[id] = stop
		if canceled[id] {
			stop()
		}
		executions.Unlock()
		defer func() {
			executions.Lock()
			// A completed identity is not replayable within this invocation.
			canceled[id] = true
			executions.Unlock()
		}()
		w.Header().Set("Content-Type", "application/x-ndjson")
		var output sync.Mutex
		send := func(event dashboardActionEvent) error {
			output.Lock()
			defer output.Unlock()
			if err := json.NewEncoder(w).Encode(event); err != nil {
				return err
			}
			return http.NewResponseController(w).Flush()
		}
		code := 1
		if executionCtx.Err() != nil {
			code = 130
			_ = send(dashboardActionEvent{Stream: "stderr", Data: "Command canceled before execution.\n"})
			_ = send(dashboardActionEvent{Complete: true, ExitCode: &code})
			return
		}
		isMarketplace := dashboardRuntimeArgs(args) || dashboardInstallArgs(args)
		if isMarketplace {
			ready, err := marketplaceRuntime(executionCtx)
			message := ""
			if err != nil {
				message = "CAO runtime state could not be verified in the local control checkout."
			} else if !ready && dashboardInstallArgs(args) {
				message = "Prepare the CAO runtime in the local control checkout before adding from Marketplace."
			}
			if message != "" {
				_ = send(dashboardActionEvent{Stream: "stderr", Data: message + " No command was started.\n"})
				_ = send(dashboardActionEvent{Complete: true, ExitCode: &code})
				return
			}
		}
		if err := send(dashboardActionEvent{Stream: "stdout", Data: "Executing queued command using the local GitHub CLI identity.\n"}); err != nil {
			return
		}
		program := "gh"
		childArgs := append([]string{"aw"}, args...)
		if dashboardInstallArgs(args) {
			childArgs = slices.Clone(args)
			if args[0] == "add" {
				program = executable
			}
		} else if dashboardEnrollmentArgs(args) || dashboardSetupArgs(args) || dashboardInitArgs(args) || dashboardRuntimeArgs(args) || dashboardCampaignArgs(args) ||
			dashboardPublishArgs(args) || args[0] == "run" {
			// Native CAO commands update only the dashboard's control checkout.
			program = executable
			childArgs = slices.Clone(args)
		}
		child := exec.CommandContext(executionCtx, program, childArgs...)
		if args[0] == "disable" || args[0] == "enable" {
			directory, prepareErr := prepareDashboardDisableCheckout(executionCtx, cache, args)
			if prepareErr != nil {
				_ = send(dashboardActionEvent{Stream: "stderr", Data: "Exact target checkout could not be prepared; no workflows were enabled or disabled.\n"})
				_ = send(dashboardActionEvent{Complete: true, ExitCode: &code})
				return
			}
			defer func() { _ = os.RemoveAll(directory) }()
			child.Dir = filepath.Join(directory, "repository")
		}
		configureDashboardProcess(child)
		child.Env = append(os.Environ(), "GH_HOST=github.com")
		if isMarketplace {
			child.Dir = controlCheckout
			child.Env = append(dashboardDisableEnvironment(os.Environ()), "CI=true")
		}
		// Publishing and review runs push to and dispatch in the control
		// repository, so they need the same git readiness as pull requests.
		if args[0] == "update" || args[0] == "upgrade" || dashboardPublishArgs(args) || args[0] == "run" {
			environment, readinessErr := dashboardGitEnvironment(executionCtx, child.Env)
			if readinessErr != nil {
				_ = send(dashboardActionEvent{Stream: "stderr", Data: readinessErr.Error() + "; no maintenance command was started.\n"})
				_ = send(dashboardActionEvent{Complete: true, ExitCode: &code})
				return
			}
			child.Env = environment
		}
		if args[0] == "disable" || args[0] == "enable" {
			child.Env = dashboardDisableEnvironment(os.Environ())
		}
		child.WaitDelay = 5 * time.Second
		secrets := []string{}
		for _, name := range []string{"GH_TOKEN", "GITHUB_TOKEN", "GH_ENTERPRISE_TOKEN", "GITHUB_ENTERPRISE_TOKEN"} {
			if value := os.Getenv(name); value != "" {
				secrets = append(secrets, value)
			}
		}
		stdout := &dashboardActionWriter{stream: "stdout", send: send, secrets: secrets}
		stderr := &dashboardActionWriter{stream: "stderr", send: send, secrets: secrets}
		child.Stdout, child.Stderr = stdout, stderr
		var enrollment bytes.Buffer
		configuration, _ := executionCtx.Value(dashboardConfigurationKey{}).(*dashboardConfiguration)
		monitorEnrollment := (dashboardEnrollmentArgs(args) || dashboardSetupArgs(args)) && configuration != nil && configuration.monitoringPath != ""
		if monitorEnrollment {
			child.Stdout = io.MultiWriter(stdout, &enrollment)
			if dashboardSetupArgs(args) {
				// Setup reports its resolved scope only in its JSON result.
				child.Args = append(child.Args, "--json")
			}
		}
		err := child.Run()
		if len(stdout.buffer) > 0 || stdout.suppressed {
			_ = stdout.flush()
		}
		if len(stderr.buffer) > 0 || stderr.suppressed {
			_ = stderr.flush()
		}
		if child.ProcessState != nil {
			code = child.ProcessState.ExitCode()
			if code < 0 {
				code = 130
			}
		}
		if err != nil && child.ProcessState == nil {
			_ = send(dashboardActionEvent{Stream: "stderr", Data: "Native maintenance process could not start.\n"})
		}
		if err == nil && monitorEnrollment {
			if scopeErr := approveDashboardMonitoring(configuration.monitoringPath, enrollment.Bytes()); scopeErr != nil {
				code = 1
				_ = send(dashboardActionEvent{Stream: "stderr", Data: "Local enrollment completed, but monitoring approval could not be saved: " + scopeErr.Error() + "\n"})
			} else {
				_ = send(dashboardActionEvent{Stream: "stdout", Data: "Monitoring approved repositories; the dashboard refreshes automatically.\n"})
			}
		}
		_ = send(dashboardActionEvent{Complete: true, ExitCode: &code})
	})
	var requests sync.WaitGroup
	server := &http.Server{Handler: http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requests.Add(1)
		defer requests.Done()
		mux.ServeHTTP(w, r)
	}), ReadHeaderTimeout: 5 * time.Second, BaseContext: func(net.Listener) context.Context { return adapterCtx }}
	go func() {
		if err := server.Serve(listener); err != nil && !errors.Is(err, http.ErrServerClosed) {
			_, _ = fmt.Fprintf(os.Stderr, "Dashboard maintenance adapter failed: %v\n", err)
			cancel()
		}
	}()
	config, err := os.CreateTemp(cache, ".operator-actions-*.json")
	if err == nil {
		settings := map[string]any{
			"adapterUrl":  "http://" + listener.Addr().String() + adapterPrefix,
			"marketplace": len(catalogServer) > 0,
		}
		if updater != nil {
			settings["extensionUpdates"] = true
		}
		if runtime.GOOS != "windows" {
			settings["operatorActions"] = map[string]any{
				"repositories": repositories,
			}
			_, managed := ctx.Value(dashboardConfigurationKey{}).(*dashboardConfiguration)
			settings["managedUpdates"] = managed
		}
		err = json.NewEncoder(config).Encode(settings)
		err = errors.Join(err, config.Close())
	}
	cleanup := func() {
		cancel()
		closeCtx, done := context.WithTimeout(context.Background(), 10*time.Second)
		defer done()
		_ = server.Shutdown(closeCtx)
		_ = server.Close()
		requests.Wait()
		if config != nil {
			_ = os.Remove(config.Name())
		}
	}
	if err != nil {
		cleanup()
		return "", nil, err
	}
	return config.Name(), cleanup, nil
}

// gh-aw disable reads local Markdown inventory and cancels using the ambient
// Git repository. Both must belong to the approved target, never this checkout.
func prepareDashboardDisableCheckout(ctx context.Context, cache string, args []string) (string, error) {
	repository := args[len(args)-1]
	directory, err := os.MkdirTemp(cache, ".disable-checkout-")
	if err != nil {
		return "", err
	}
	target := filepath.Join(directory, "repository")
	command := exec.CommandContext(ctx, "gh", "repo", "clone", repository, target, "--", "--depth=1", "--template=", "--config", "core.hooksPath=/dev/null")
	configureDashboardProcess(command)
	command.WaitDelay = 5 * time.Second
	command.Env = dashboardDisableEnvironment(os.Environ())
	if err := command.Run(); err != nil {
		_ = os.RemoveAll(directory)
		return "", err
	}
	return directory, nil
}

func dashboardDisableEnvironment(environment []string) []string {
	result := make([]string, 0, len(environment)+3)
	for _, entry := range environment {
		name, _, _ := strings.Cut(entry, "=")
		// Preserve CLI authentication/configuration, not ambient repository or
		// injected Git configuration that can redirect the approved checkout.
		if name == "GH_REPO" || name == "GH_HOST" || name == "GH_AW_WORKFLOWS_DIR" || name == "GH_PROMPT_DISABLED" || name == "GIT_TERMINAL_PROMPT" ||
			strings.HasPrefix(name, "GIT_") {
			continue
		}
		result = append(result, entry)
	}
	return append(result, "GH_HOST=github.com", "GH_PROMPT_DISABLED=1", "GIT_TERMINAL_PROMPT=0")
}

var _ io.Writer = (*dashboardActionWriter)(nil)
