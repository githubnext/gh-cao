package cli

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/spf13/cobra"

	"github.com/githubnext/gh-cao/internal/ghcli"
)

const (
	dashboardMaximumDuration = 48 * time.Hour
	dashboardMaximumWindow   = 7 * 24 * time.Hour
	dashboardStorageVersion  = "usage-v2"
)

func dashboardStorageDir(root string) string {
	return filepath.Join(root, dashboardStorageVersion)
}

type dashboardOptions struct {
	uiManaged        bool
	monitoringPath   string
	repositories     []string
	cache            string
	logs             string
	listen           string
	server           string
	site             string
	postgresURL      string
	containerEngine  string
	postgresEngine   *dashboardEngine
	window           time.Duration
	duration         time.Duration
	refresh          time.Duration
	count            int
	json             bool
	exitOnStdinClose bool
	// sessionArchive opts the local server into the private DuckDB/Parquet
	// session archive under the explicitly approved content policy.
	sessionArchive       bool
	noSessionArchive     bool
	sessionArchivePolicy string
	duckDB               string
	// localRepository is the lowercase github.com repository of the working
	// checkout, when known; only that target may reuse .github/aw/logs.
	localRepository string
	// onCollecting, when set, runs synchronously once a pass has published its
	// "collecting" status so the serving process can show it before the pass ends.
	onCollecting func()
	onPublished  func() error
	onRunBundles func() error
	// onSessionArchiveRuns receives each published repository evidence slice
	// so completed runs can be offered to the local session archive.
	onSessionArchiveRuns func(source dashboardRepositoryEvidence, runs []map[string]any)
	timings              *dashboardCollectionTimings
	progress             *dashboardProgress
}

func dashboardCommand(version string, gh ghExecutor, logs dashboardLogsCollector) *cobra.Command {
	options := &dashboardOptions{}
	cmd := &cobra.Command{
		Use: "dashboard", Short: "Serve a local dashboard of recent repository activity",
		Args: cobra.NoArgs,
		Long: `Mine recent gh-aw activity and serve the existing Go dashboard on loopback.

No CAO configuration, repository enrollment, Actions installation, Node.js,
or source checkout is required by release binaries. Unless --postgres-url or
CAO_POSTGRES_URL is supplied, a local PostgreSQL container is pulled, started
and provisioned automatically using Docker or Podman (Docker is tried first).
Pass --container-engine docker|podman (or set CAO_CONTAINER_ENGINE) to use only
that engine. Data stays in the ignored local dashboard cache.
Missing or unusable container engines produce OS-specific package-manager
and startup guidance for Windows 11+, macOS, and Linux; these checks do not
install dependencies. A separate PostgreSQL installation is not required
when using Docker or Podman.
Authenticate GitHub CLI ` + minimumGitHubCLIVersion + `+ before starting. Before collection, the dashboard
checks gh-aw against the gh-aw-version pin in .github/workflows/cao.json (or
this build's minimum, ` + minimumGHAWVersion + `, when no policy exists; older pins are raised to
it) and 'gh aw logs --format jsonl' support, installing that gh-aw if needed. Existing
gh-aw artifact caches are reused. The evidence window defaults to seven days;
the server lifetime defaults to 48 hours. Bounded background passes resume
historical discovery while reserving GitHub API quota for other work.
Ctrl-C stops the server; the private local snapshot is retained for reuse.
Collection never changes policy, workflows, or remote repository state.
Without --repo, choose repositories in the dashboard. Nothing is collected
until you approve a repository, and the dashboard remembers your selection.
Use --repo to collect exact repositories immediately.

When DuckDB v2.0.0 or newer is on PATH and an approved, versioned closed content
policy exists (--session-archive-policy, or ` + dashboardSessionArchiveDefaultPolicy + `),
agentic session logs (aw_session.jsonl) from cached gh-aw run artifacts are also
captured into a private Parquet archive for explicit --repo sessions. --no-session-archive disables it;
--session-archive fails if a prerequisite is missing. Archive files stay under
the dashboard cache; read them through the loopback session-archive API.`,
	}
	dashboardCollectionFlags(cmd, options)
	cmd.Flags().Lookup("repo").Usage = fmt.Sprintf("Exact OWNER/REPO (up to %d; omit to choose in the dashboard)", dashboardMonitoringLimit)
	cmd.Flags().StringVar(&options.listen, "listen", "127.0.0.1:0", "Numeric loopback listener; port 0 selects an available port")
	cmd.Flags().DurationVar(&options.duration, "duration", dashboardMaximumDuration, "Server lifetime (positive, at most 48h)")
	cmd.Flags().DurationVar(&options.refresh, "refresh", 5*time.Minute, "Idle time per monitoring rotation (at least 1m; minimum 2s per pass)")
	cmd.Flags().BoolVar(&options.json, "json", false, "Emit a JSON readiness message on stdout; diagnostics stay on stderr")
	cmd.Flags().BoolVar(&options.exitOnStdinClose, "exit-on-stdin-close", false, "Stop when the parent closes stdin")
	cmd.Flags().BoolVar(&options.sessionArchive, "session-archive", false, "Require the private DuckDB/Parquet session archive (default: enabled when DuckDB and a policy are found)")
	cmd.Flags().BoolVar(&options.noSessionArchive, "no-session-archive", false, "Disable the session archive even when DuckDB and a policy are found")
	cmd.Flags().StringVar(&options.sessionArchivePolicy, "session-archive-policy", "", "Approved closed session archive content policy JSON (default "+dashboardSessionArchiveDefaultPolicy+")")
	cmd.Flags().StringVar(&options.duckDB, "duckdb", "", "DuckDB "+dashboardDuckDBVersion+"+ CLI for the session archive (default: duckdb on PATH)")
	cmd.RunE = func(cmd *cobra.Command, _ []string) error {
		if options.duration <= 0 || options.duration > dashboardMaximumDuration {
			return errors.New("--duration must be positive and at most 48h")
		}
		if options.refresh < time.Minute {
			return errors.New("--refresh must be at least 1m")
		}
		if err := validateDashboardListen(options.listen); err != nil {
			return err
		}
		if err := resolveDashboardStorageOptions(cmd, options); err != nil {
			return err
		}
		options.uiManaged = len(options.repositories) == 0
		if options.uiManaged {
			if options.sessionArchive || options.sessionArchivePolicy != "" || options.duckDB != "" {
				return errors.New("session archive options require explicit --repo")
			}
			options.noSessionArchive = true
		}
		if err := validateDashboardSessionArchiveOptions(*options); err != nil {
			return err
		}
		repositories, cache, err := resolveDashboardOptions(cmd, options, gh)
		if err != nil {
			return err
		}
		if err := preflightDashboardPostgres(cmd.Context(), options); err != nil {
			return err
		}
		if err := resolveDashboardSessionArchiveOptions(options, cmd.ErrOrStderr()); err != nil {
			return err
		}
		if err := ensureDashboardLogs(cmd.Context(), gh); err != nil {
			return err
		}
		err = serveDashboard(cmd, version, repositories, cache, *options, gh, logs)
		var restart *dashboardRestart
		if errors.As(err, &restart) {
			_, _ = fmt.Fprintln(cmd.ErrOrStderr(), "gh cao was updated; restarting the local dashboard...")
			if err := execDashboardRestart(restart); err != nil {
				return fmt.Errorf("gh cao was updated, but the dashboard could not restart; run gh cao dashboard again: %w", err)
			}
		}
		return err
	}
	cmd.AddCommand(dashboardCollectCommand(gh, logs))
	return cmd
}

func dashboardCollectionFlags(cmd *cobra.Command, options *dashboardOptions) {
	cmd.Flags().StringArrayVarP(&options.repositories, "repo", "R", nil, fmt.Sprintf("Exact OWNER/REPO (up to %d; defaults to current repository)", dashboardMonitoringLimit))
	cmd.Flags().StringVar(&options.cache, "cache-dir", "", "Private cache directory (default .github/cao/dashboard/<repository-scope>)")
	cmd.Flags().DurationVar(&options.window, "window", dashboardMaximumWindow, "Recent evidence window (positive, at most 168h)")
	cmd.Flags().IntVar(&options.count, "count", 200, "Per-repository limit for recent runs and per-pass artifact acquisition (1-1000)")
	cmd.Flags().StringVar(&options.logs, "logs-dir", "", "Existing gh-aw artifact cache to read from without modifying (single repository only)")
	cmd.Flags().StringVar(&options.server, "server-executable", "", "Explicit existing cao-dashboard binary for source development")
	cmd.Flags().StringVar(&options.site, "site", "", "Explicit built dashboard site for source development")
	cmd.Flags().StringVar(&options.postgresURL, "postgres-url", "", "PostgreSQL connection URL (or CAO_POSTGRES_URL)")
	cmd.Flags().StringVar(&options.containerEngine, "container-engine", "", "Container engine for managed PostgreSQL: docker or podman (or CAO_CONTAINER_ENGINE; otherwise auto-detect)")
	_ = cmd.RegisterFlagCompletionFunc("container-engine", func(*cobra.Command, []string, string) ([]string, cobra.ShellCompDirective) {
		return []string{"docker", "podman"}, cobra.ShellCompDirectiveNoFileComp
	})
	cmd.MarkFlagsRequiredTogether("server-executable", "site")
}

func resolveDashboardStorageOptions(cmd *cobra.Command, options *dashboardOptions) error {
	if cmd.Flags().Changed("postgres-url") && strings.TrimSpace(options.postgresURL) == "" {
		return errors.New("--postgres-url must name a PostgreSQL connection when specified")
	}
	if options.postgresURL == "" {
		options.postgresURL = os.Getenv("CAO_POSTGRES_URL")
	}
	if options.postgresURL != "" && strings.TrimSpace(options.postgresURL) == "" {
		return errors.New("CAO_POSTGRES_URL must name a PostgreSQL connection when set")
	}
	engine, err := resolveDashboardContainerEngine(options.containerEngine, cmd.Flags().Changed("container-engine"))
	options.containerEngine = engine
	return err
}

func resolveDashboardOptions(cmd *cobra.Command, options *dashboardOptions, gh ghExecutor) ([]string, string, error) {
	if options.window <= 0 || options.window > dashboardMaximumWindow {
		return nil, "", errors.New("--window must be positive and at most 168h")
	}
	if options.count < 1 || options.count > 1000 {
		return nil, "", errors.New("--count must be between 1 and 1000")
	}
	repositories := slices.Clone(options.repositories)
	if len(repositories) > dashboardMonitoringLimit {
		return nil, "", fmt.Errorf("dashboard supports at most %d explicitly selected repositories", dashboardMonitoringLimit)
	}
	for _, repository := range repositories {
		if !repositoryPattern.MatchString(repository) || strings.Contains(repository, "..") {
			return nil, "", errors.New("--repo requires an exact OWNER/REPO on github.com")
		}
	}
	if len(repositories) == 0 && !options.uiManaged {
		current, err := currentDashboardRepository(cmd.Context(), gh)
		if err != nil {
			return nil, "", err
		}
		repositories = []string{current}
		options.localRepository = strings.ToLower(current)
	} else if len(repositories) == 1 && options.logs == "" && dashboardLocalLogsPresent() {
		// Explicit --repo may target any remote repository; reuse the local
		// artifact cache only when it belongs to that same repository.
		if current, err := currentDashboardRepository(cmd.Context(), gh); err == nil {
			options.localRepository = strings.ToLower(current)
		}
	}
	for index := range repositories {
		// Explicit host prevents an ambient GH_HOST from silently changing scope.
		repositories[index] = strings.ToLower(repositories[index])
	}
	slices.Sort(repositories)
	repositories = slices.Compact(repositories)
	if options.logs != "" && len(repositories) != 1 {
		return nil, "", errors.New("--logs-dir requires exactly one repository")
	}
	cache := options.cache
	if cache == "" {
		root, err := os.Getwd()
		if err != nil {
			return nil, "", err
		}
		digest := sha256.Sum256([]byte("github.com\x00" + strings.Join(repositories, "\x00")))
		cache = filepath.Join(root, ".github", "cao", "dashboard", hex.EncodeToString(digest[:12]))
		if options.uiManaged {
			cache = filepath.Join(root, ".github", "cao", "dashboard", "ui-managed")
		}
	}
	cacheRoot, err := filepath.Abs(cache)
	if err != nil {
		return nil, "", err
	}
	if cwd, cwdErr := os.Getwd(); cwdErr == nil {
		if rel, relErr := filepath.Rel(cwd, cacheRoot); relErr == nil && rel == "." {
			return nil, "", errors.New("--cache-dir must be a dedicated directory, not the working directory")
		}
	}
	if options.logs != "" {
		logsAbs, logsErr := filepath.Abs(options.logs)
		if logsErr != nil {
			return nil, "", logsErr
		}
		if dashboardPathsOverlap(cacheRoot, logsAbs) {
			return nil, "", errors.New("--logs-dir must not overlap with the dashboard cache directory")
		}
	} else if len(repositories) == 1 && options.localRepository == repositories[0] && dashboardLocalLogsPresent() {
		logsAbs, logsErr := filepath.Abs(dashboardLocalLogs)
		if logsErr != nil {
			return nil, "", logsErr
		}
		if dashboardPathsOverlap(cacheRoot, logsAbs) {
			return nil, "", errors.New("read-only logs directory must not overlap with the dashboard cache directory")
		}
	}
	if options.uiManaged {
		options.monitoringPath = dashboardMonitoringPath(cacheRoot)
		repositories, err = readDashboardMonitoring(options.monitoringPath)
		if err != nil {
			return nil, "", err
		}
	}
	return repositories, dashboardStorageDir(cacheRoot), nil
}

func dashboardCanonicalPath(target string) string {
	cleaned := filepath.Clean(target)
	if resolved, err := filepath.EvalSymlinks(cleaned); err == nil {
		return filepath.Clean(resolved)
	}
	// Resolve the deepest existing ancestor so non-existent leaf dirs still detect symlink overlap.
	var tail []string
	cur := cleaned
	for {
		parent := filepath.Dir(cur)
		if parent == cur {
			return cleaned
		}
		tail = append(tail, filepath.Base(cur))
		cur = parent
		if resolved, err := filepath.EvalSymlinks(cur); err == nil {
			parts := make([]string, 0, len(tail)+1)
			parts = append(parts, resolved)
			for i := len(tail) - 1; i >= 0; i-- {
				parts = append(parts, tail[i])
			}
			return filepath.Clean(filepath.Join(parts...))
		}
	}
}

func dashboardPathsOverlap(a, b string) bool {
	if a == "" || b == "" {
		return false
	}
	ca, cb := dashboardCanonicalPath(a), dashboardCanonicalPath(b)
	if ca == cb {
		return true
	}
	isWithin := func(parent, child string) bool {
		rel, err := filepath.Rel(parent, child)
		return err == nil && rel != ".." && !strings.HasPrefix(filepath.ToSlash(rel), "../")
	}
	return isWithin(ca, cb) || isWithin(cb, ca)
}

const dashboardLocalLogs = ".github/aw/logs"

func dashboardLocalLogsPresent() bool {
	info, err := os.Stat(dashboardLocalLogs)
	return err == nil && info.IsDir()
}

func currentDashboardRepository(ctx context.Context, gh ghExecutor) (string, error) {
	stdout, _, err := gh(ctx, "repo", "view", "--json", "nameWithOwner,url")
	if err != nil {
		return "", errors.New("cannot resolve the current GitHub repository; pass --repo OWNER/REPO")
	}
	var identity struct {
		Name string `json:"nameWithOwner"`
		URL  string `json:"url"`
	}
	if json.Unmarshal([]byte(stdout), &identity) != nil || !repositoryPattern.MatchString(identity.Name) ||
		identity.URL != "https://github.com/"+identity.Name {
		return "", errors.New("current repository must resolve to an exact github.com repository")
	}
	return identity.Name, nil
}

func boundedDashboardGH(ctx context.Context, args ...string) (string, string, error) {
	// gh-aw can print successful help and versions on stderr. Keep diagnostics
	// withheld for all repository reads; only local capability probes need them.
	if slices.Equal(args, []string{"aw", "logs", "--help"}) || slices.Equal(args, []string{"aw", "version"}) ||
		slices.Equal(args, []string{"--version"}) {
		return ghcli.Exec(ctx, args...)
	}
	value, err := ghcli.ExecBounded(ctx, 32<<20, args...)
	return value, "", err
}
