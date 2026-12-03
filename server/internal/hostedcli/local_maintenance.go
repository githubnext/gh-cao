package hostedcli

import (
	"errors"
	"path"
	"regexp"
	"strings"
)

var maintenanceWorkflow = regexp.MustCompile(`^(?:\.github/workflows/)?[A-Za-z0-9][A-Za-z0-9_.-]*\.md$`)
var enrollmentPattern = regexp.MustCompile(`^[A-Za-z0-9_.*-]+/[A-Za-z0-9_.*-]+$`)
var campaignPattern = regexp.MustCompile(`^[a-z0-9]+(?:-[a-z0-9]+)*$`)
var pinnedPackageSource = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9-]*/[A-Za-z0-9._-]+(?:/[A-Za-z0-9._-]+)*@[a-f0-9]{40}$`)

func LocalRepositoryOperationsAllowed(repository string) bool {
	return !strings.EqualFold(repository, "github/gh-aw")
}

// onboardingWorkflow is the only standalone workflow the dashboard may publish
// or run in review mode.
const onboardingWorkflow = "daily-repo-status"

// PlanLocalMaintenance is for the private, queue-authorized native adapter.
// It deliberately does not extend PlanCommand or hosted credential grants.
func PlanLocalMaintenance(command string) (Plan, error) {
	tokens, err := Tokenize(command)
	if err != nil {
		return Plan{}, err
	}
	if hasPrefix(tokens, "gh", "cao", "setup") {
		if len(tokens) == 4 && tokens[3] == "runtime" {
			return Plan{Kind: KindLocalRuntimeSetup, Program: "gh-cao", Args: tokens[2:]}, nil
		}
		return planCAOSetup(tokens[3:])
	}
	if hasPrefix(tokens, "gh", "cao", "init") && len(tokens) == 3 {
		return Plan{Kind: KindCaoSetup, Program: "gh-cao", Args: []string{"init"}}, nil
	}
	if hasPrefix(tokens, "gh", "cao", "repos", "add") {
		return planRepositoryEnrollment(tokens[4:])
	}
	if hasPrefix(tokens, "gh", "cao", "campaigns") {
		return planCampaign(tokens[3:])
	}
	if hasPrefix(tokens, "gh", "cao", "add") && len(tokens) == 5 && tokens[4] == "--publish" {
		if tokens[3] != onboardingWorkflow {
			return Plan{}, errors.New("dashboard publishing is limited to the daily-repo-status onboarding workflow")
		}
		return Plan{Kind: KindLocalWorkflowPublish, Program: "gh-cao", Args: []string{"add", tokens[3], "--publish"}}, nil
	}
	if hasPrefix(tokens, "gh", "cao", "run") {
		args := tokens[3:]
		if len(args) != 3 || args[0] != onboardingWorkflow || args[1] != "--target" ||
			!ValidRepository(args[2]) || strings.Contains(args[2], "..") {
			return Plan{}, errors.New("dashboard review runs require daily-repo-status and --target OWNER/REPO")
		}
		return Plan{Kind: KindCaoWorkflowRun, Program: "gh-cao", Args: []string{"run", args[0], "--target", args[2]}, Repository: strings.ToLower(args[2])}, nil
	}
	if hasPrefix(tokens, "gh", "cao", "add") || hasPrefix(tokens, "gh", "aw", "add") {
		if len(tokens) != 4 || len(tokens[3]) > 200 || strings.Contains(tokens[3], "..") || !pinnedPackageSource.MatchString(tokens[3]) {
			return Plan{}, errors.New("local installation requires one GitHub package coordinate pinned to a full commit, without options")
		}
		if tokens[2] == "add" && tokens[1] == "aw" && !strings.Contains(tokens[3], ".md@") {
			return Plan{}, errors.New("local gh aw add requires an exact Markdown workflow")
		}
		plan := Plan{Kind: KindLocalPackageAdd, Program: "gh-cao", Args: tokens[2:]}
		if tokens[1] == "aw" {
			plan.Program, plan.Args = "gh-aw", tokens[1:]
		}
		return plan, nil
	}
	if hasPrefix(tokens, "gh", "aw", "upgrade") {
		return planUpgrade(tokens[3:])
	}
	if !hasPrefix(tokens, "gh", "aw", "update") && !hasPrefix(tokens, "gh", "aw", "disable") && !hasPrefix(tokens, "gh", "aw", "enable") {
		return Plan{}, ErrNotHosted
	}
	operation, args := tokens[2], tokens[3:]
	target := ""
	if len(args) > 0 && !strings.HasPrefix(args[0], "--") {
		target, args = args[0], args[1:]
		if strings.Contains(target, "..") || !maintenanceWorkflow.MatchString(target) && (operation != "update" || !validGitHubSourceURL(target)) {
			return Plan{}, errors.New("maintenance requires an exact Markdown workflow or update package source")
		}
	}
	if operation == "update" {
		values, err := publishingOptions(args,
			map[string]bool{"--create-pull-request": true, "--auto-merge": true},
			map[string]bool{"--repo": true, "--pr-message": true})
		if err != nil {
			return Plan{}, err
		}
		if !ValidRepository(values["--repo"]) || strings.Contains(values["--repo"], "..") {
			return Plan{}, errors.New("maintenance requires an exact repository")
		}
		normalized := []string{"update"}
		if target != "" {
			normalized = append(normalized, target)
		}
		return Plan{Kind: KindGhAwUpdate, Program: "gh-aw", Args: append(normalized, args...), Repository: values["--repo"]}, nil
	}
	if len(args) != 2 || args[0] != "--repo" || !ValidRepository(args[1]) || strings.Contains(args[1], "..") {
		return Plan{}, errors.New("enable/disable requires only one exact repository")
	}
	normalized := []string{operation}
	if target != "" {
		normalized = append(normalized, strings.TrimSuffix(path.Base(target), ".md"))
	}
	return Plan{Program: "gh-aw", Args: append(normalized, args...), Repository: args[1]}, nil
}

func planCAOSetup(args []string) (Plan, error) {
	if len(args) != 2 || args[0] != "--repository" || len(args[1]) > 200 ||
		strings.Contains(args[1], "..") || !enrollmentPattern.MatchString(args[1]) {
		return Plan{}, errors.New("CAO setup requires one --repository OWNER/REPO with optional * wildcards")
	}
	plan := Plan{Kind: KindCaoSetup, Program: "gh-cao", Args: []string{"setup", "--repository", args[1]}}
	if ValidRepository(args[1]) {
		plan.Repository = strings.ToLower(args[1])
	}
	return plan, nil
}

// planRepositoryEnrollment stages review-mode enrollment in the native CLI's
// local policy checkout. The new target is outside the selected maintenance
// scope by definition, so Repository is set only for exact names.
func planRepositoryEnrollment(args []string) (Plan, error) {
	if len(args) != 1 || len(args[0]) > 200 || strings.Contains(args[0], "..") || !enrollmentPattern.MatchString(args[0]) {
		return Plan{}, errors.New("repository enrollment requires one OWNER/REPO with optional * wildcards")
	}
	plan := Plan{Kind: KindCaoReposAdd, Program: "gh-cao", Args: []string{"repos", "add", args[0]}}
	if ValidRepository(args[0]) {
		plan.Repository = strings.ToLower(args[0])
	}
	return plan, nil
}

// planCampaign accepts exactly one campaign per command. Mode changes edit only
// the control checkout's local policy; enable/disable act on the control
// repository's own campaign workflows, never on targets.
func planCampaign(args []string) (Plan, error) {
	if len(args) == 3 && args[0] == "mode" && (args[1] == "live" || args[1] == "preview") &&
		len(args[2]) <= 100 && campaignPattern.MatchString(args[2]) {
		return Plan{Kind: KindCaoCampaignMode, Program: "gh-cao", Args: []string{"campaigns", "mode", args[1], args[2]}}, nil
	}
	if len(args) == 2 && (args[0] == "enable" || args[0] == "disable") &&
		len(args[1]) <= 100 && campaignPattern.MatchString(args[1]) {
		return Plan{Kind: KindCaoCampaignWorkflows, Program: "gh-cao", Args: []string{"campaigns", args[0], args[1]}}, nil
	}
	return Plan{}, errors.New("campaign commands require mode live|preview or enable|disable with one campaign")
}
