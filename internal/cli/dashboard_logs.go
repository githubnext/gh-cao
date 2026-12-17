package cli

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	gh "github.com/cli/go-gh/v2"
)

type dashboardLogCommand func(context.Context, []string, io.Writer) error

// dashboardGHAWVersion selects the gh-aw version the dashboard installs. A
// reviewed gh-aw-version pin in cao.json is matched exactly, like doctor and
// workflow compilation; without a policy, this build's minimum or newer is
// accepted. A pin older than the build minimum is raised to the minimum.
func dashboardGHAWVersion() (version, source string, exact bool, err error) {
	if _, statErr := os.Stat(policyPath); errors.Is(statErr, os.ErrNotExist) {
		return minimumGHAWVersion, "gh cao build minimum", false, nil
	}
	policy, err := readPolicy()
	if err != nil {
		return "", "", false, err
	}
	pin, ok := policy["gh-aw-version"].(string)
	if !ok || !nativeExactVersion.MatchString(pin) {
		return "", "", false, fmt.Errorf("%s gh-aw-version must be a v-prefixed semantic version", policyPath)
	}
	if required := requiredGHAWVersion(pin); required != pin {
		return required, policyPath + " pin " + pin + " raised to the gh cao build minimum", false, nil
	}
	return pin, policyPath + " pin", true, nil
}

func ensureDashboardLogs(ctx context.Context, gh ghExecutor) error {
	ctx, cancel := context.WithTimeout(ctx, 2*time.Minute)
	defer cancel()
	if err := requireGitHubCLI(ctx, gh); err != nil {
		return err
	}
	required, source, exact, err := dashboardGHAWVersion()
	if err != nil {
		return err
	}
	compatible := func() (string, bool) {
		version, err := nativeVersion(ctx, gh)
		if err != nil || nativeCompareVersions(version, required) < 0 || exact && version != required {
			return version, false
		}
		output, diagnostics, err := gh(ctx, "aw", "logs", "--help")
		return version, err == nil && strings.Contains(output+"\n"+diagnostics, "--format jsonl")
	}
	if _, ok := compatible(); ok {
		return nil
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	_, _ = fmt.Fprintf(os.Stderr, "Installing gh-aw %s (%s) for streaming dashboard collection...\n", required, source)
	if _, _, err := gh(ctx, "extension", "install", "github/gh-aw", "--pin", required, "--force"); err != nil {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		return errors.New("automatic gh-aw installation failed; check 'gh auth status --hostname github.com', run 'gh extension install github/gh-aw --pin " + required + " --force', then retry the dashboard")
	}
	installed, ok := compatible()
	if !ok {
		if installed != "" && exact && installed != required {
			return fmt.Errorf("installed gh-aw %s does not match the required %s", installed, required)
		}
		if installed != "" && nativeCompareVersions(installed, required) < 0 {
			return fmt.Errorf("installed gh-aw %s is older than the required %s", installed, required)
		}
		return errors.New("installed gh-aw does not support 'gh aw logs --format jsonl'")
	}
	return nil
}

func (r dashboardLogRequest) repoTarget() string {
	return "github.com/" + r.Repository
}

func (r dashboardLogRequest) executeLogs(ctx context.Context, args []string, output io.Writer) error {
	binary, err := gh.Path()
	if err != nil {
		return errors.New("dashboard collection requires GitHub CLI and the gh-aw extension")
	}
	directory, err := os.MkdirTemp("", "cao-logs-")
	if err != nil {
		return err
	}
	defer func() { _ = os.RemoveAll(directory) }()
	child := exec.CommandContext(ctx, binary, args...)
	child.Dir = directory
	// gh-aw v1.4.8 uses gh api's repository placeholders for job lookups outside a checkout.
	child.Env = append(os.Environ(), "GH_PROMPT_DISABLED=1", "GH_PAGER=cat", "GH_REPO="+r.repoTarget())
	child.Stderr = os.Stderr
	child.WaitDelay = 5 * time.Second
	configureDashboardProcess(child)
	stdout, err := child.StdoutPipe()
	if err != nil {
		return err
	}
	defer func() { _ = stdout.Close() }()
	if err := child.Start(); err != nil {
		return errors.New("installed gh-aw log command could not start")
	}
	// Drain before Wait: database backpressure must not spend WaitDelay after
	// the collector exits and truncate the remaining JSONL events.
	_, readErr := io.Copy(output, stdout)
	if readErr != nil {
		_ = child.Cancel()
	}
	err = child.Wait()
	if ctx.Err() != nil {
		return ctx.Err()
	}
	if readErr != nil {
		return errors.New("installed gh-aw JSONL output could not be read completely")
	}
	if err != nil {
		return errors.New("installed gh-aw log command failed; check gh-aw installation, authentication and API quota")
	}
	return nil
}

func dashboardObservedWorkflowIDs(workflows []dashboardWorkflow, runs []map[string]any) []string {
	agentic := map[string]bool{}
	for _, workflow := range workflows {
		if workflow.ID > 0 && strings.HasPrefix(workflow.Path, ".github/workflows/") && strings.HasSuffix(workflow.Path, ".lock.yml") {
			agentic[strconv.FormatInt(workflow.ID, 10)] = true
		}
	}
	ids := []string{}
	for _, run := range runs {
		id := nativeScalar(run["workflowDatabaseId"])
		if agentic[id] {
			ids = append(ids, id)
			delete(agentic, id)
		}
	}
	return ids
}

func installedDashboardLogs(ctx context.Context, request dashboardLogRequest) error {
	return downloadDashboardLogs(ctx, request, request.executeLogs)
}

func downloadDashboardLogs(ctx context.Context, request dashboardLogRequest, download dashboardLogCommand) error {
	if len(request.WorkflowIDs) == 0 || len(request.WorkflowIDs) > request.Count {
		return errors.New("dashboard log collection requires bounded observed remote workflow IDs")
	}
	for _, id := range request.WorkflowIDs {
		path := request.WorkflowPaths[id]
		if !strings.HasPrefix(path, ".github/workflows/") || !strings.HasSuffix(path, ".lock.yml") || strings.Contains(path, "..") {
			return errors.New("dashboard log collection requires observed remote agentic workflow paths")
		}
	}
	count := request.Count
	if request.WorkflowCounts != nil {
		count = 0
		for _, id := range request.WorkflowIDs {
			observed := request.WorkflowCounts[id]
			if observed < 1 || observed > request.Count-count {
				return errors.New("dashboard log collection requires a valid shared observed-run budget")
			}
			count += observed
		}
	}
	if err := refreshDashboardLogListings(request.Cache); err != nil {
		return err
	}
	caller := ctx
	timeout := dashboardAcquisitionTimeout
	if !request.Deadline.IsZero() {
		remaining := time.Until(request.Deadline)
		if remaining <= 0 {
			if request.Limited != nil {
				*request.Limited = true
			}
			return nil
		}
		timeout = min(timeout, remaining)
	}
	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	budget := 0
	if request.ManagedCache {
		budget = 1024
	}
	if request.CheckQuota != nil {
		if err := request.CheckQuota(ctx, 1); err != nil {
			if !errors.Is(err, errDashboardQuota) {
				return err
			}
			if request.Limited != nil {
				*request.Limited = true
			}
			return nil
		}
	}
	ceiling := request.MaxAPIUsed
	if ceiling == 0 {
		ceiling = -1000
	}
	timeoutMinutes := max(1, int(math.Ceil(timeout.Minutes())))
	args := []string{"aw", "logs"}
	for _, id := range request.WorkflowIDs {
		args = append(args, request.WorkflowPaths[id])
	}
	args = append(args, "--repo", request.repoTarget(),
		"--count", strconv.Itoa(count), "--start-date", request.StartDate, "--end-date", request.EndDate,
		"--before-run-id", strconv.FormatInt(request.BeforeRunID, 10),
		"--after-run-id", strconv.FormatInt(request.AfterRunID, 10),
		"--output", request.Directory, "--cached-jsonl", request.Cache,
		"--timeout", strconv.Itoa(timeoutMinutes), "--max-github-api-rate-limit", strconv.Itoa(ceiling),
		"--max-storage", strconv.Itoa(budget), "--artifacts", "usage",
		"--format", "jsonl", "--verbose")
	scoped := request
	scoped.Count = count
	err := streamDashboardLogs(ctx, scoped, args, download)
	if ctx.Err() == context.DeadlineExceeded && caller.Err() == nil &&
		(err == nil || errors.Is(err, context.DeadlineExceeded) || errors.Is(err, context.Canceled)) {
		_, _ = fmt.Fprintln(os.Stderr, "Dashboard collection reached its two-minute budget; available cached evidence will be published with partial coverage.")
		if request.Limited != nil {
			*request.Limited = true
		}
		return nil
	}
	if err != nil {
		return err
	}
	return ctx.Err()
}

func refreshDashboardLogListings(filename string) (err error) {
	input, err := os.Open(filename)
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	closeInput := func() error {
		if input == nil {
			return nil
		}
		file := input
		input = nil
		return file.Close()
	}
	defer func() { err = errors.Join(err, closeInput()) }()
	output, err := os.CreateTemp(filepath.Dir(filename), ".dashboard-logs-*.jsonl")
	if err != nil {
		return err
	}
	defer func() { _ = os.Remove(output.Name()) }()
	scanner := bufio.NewScanner(io.LimitReader(input, (256<<20)+1))
	scanner.Buffer(make([]byte, 64<<10), 4<<20)
	total := 0
	for scanner.Scan() {
		total += len(scanner.Bytes()) + 1
		if total > 256<<20 {
			err = errors.New("gh-aw JSONL cache exceeds the 256 MiB collection budget")
			break
		}
		if strings.TrimSpace(scanner.Text()) == "" {
			continue
		}
		var envelope struct {
			Kind string `json:"kind"`
		}
		if err = json.Unmarshal(scanner.Bytes(), &envelope); err != nil {
			err = errors.New("gh-aw cache contains malformed JSONL")
			break
		}
		// Analyses and artifacts remain reusable; open-ended discovery lists do not.
		if envelope.Kind != "workflow_runs" {
			if _, err = fmt.Fprintln(output, scanner.Text()); err != nil {
				break
			}
		}
	}
	// Close input before renaming; Windows rejects replacing an open file.
	err = errors.Join(err, scanner.Err(), closeInput(), output.Close())
	if err != nil {
		return err
	}
	return os.Rename(output.Name(), filename)
}
