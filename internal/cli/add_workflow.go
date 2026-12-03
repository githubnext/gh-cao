package cli

import (
	"context"
	"errors"
	"fmt"
	"net/url"
	"os"
	"path"
	"path/filepath"
	"strings"

	"github.com/spf13/cobra"
)

func addCommand(gh ghExecutor) *cobra.Command {
	var force, publish bool
	var engine, reviewRun string
	cmd := &cobra.Command{
		Use:                "add WORKFLOW_OR_CAMPAIGN [OPTIONS...]",
		Short:              "Install a standalone CAO workflow or campaign",
		DisableFlagParsing: true,
		Long: `Install a standalone workflow or campaign with gh aw add.

Qualified campaign coordinates and existing local directories select campaign
installation. Campaign options are passed unchanged to gh aw add. CAO materializes
the exact installed revision and merges declared workers without widening rollout
policy. Campaign installation never commits, pushes, enables workflows, or runs work.

Standalone workflows are compiled and registered in
.github/workflows/cao.json. New entries are review-only and limited to one
repository. Existing policy settings and repository scope are preserved.

Use a catalog name such as daily-repo-status[@REF], an explicit OWNER/REPO/PATH.md[@REF],
a GitHub blob URL, or a local .md file. Catalog names resolve to
githubnext/gh-cao/.github/workflows/, not the upstream workflows/ shorthand.
The installed workflow must import shared/control.md with role: standalone
and its exact workflow identity. Prepare the shared runtime with gh cao setup runtime.

Review and publish the workflow, generated lock and policy together.
Interactive additions separately offer commit/push
and an opt-in first review run after publication. Both default to No.
Noninteractive and unchanged workflow additions never publish or run.

--publish gives the same consent as answering Yes to the commit/push prompt.
--review-run OWNER/REPO additionally approves the first review run against that
exact in-scope target. Both apply only to standalone workflows and are refused
when CI is set.`,
		Example: `  gh cao add daily-repo-status
  gh cao add daily-repo-status@v1.2.3
  gh cao add githubnext/gh-cao/.github/workflows/daily-repo-status.md@main
  gh cao add ./my-report.md --force
  gh cao add daily-repo-status --publish --review-run octo/service
  gh cao add githubnext/gh-cao/dependabot@v1.2.3
  gh cao add ./dependabot --force`,
		RunE: func(cmd *cobra.Command, args []string) error {
			for _, arg := range args {
				if arg == "--" {
					break
				}
				if arg == "--help" || arg == "-h" {
					return cmd.Help()
				}
			}
			if len(args) == 0 {
				return errors.New("add requires a workflow or campaign")
			}
			if !strings.HasPrefix(args[0], "-") {
				campaign, err := addSourceIsCampaign(args[0])
				if err != nil {
					return err
				}
				if campaign {
					for _, option := range args[1:] {
						if option == "--publish" || option == "--review-run" || strings.HasPrefix(option, "--publish=") || strings.HasPrefix(option, "--review-run=") {
							return errors.New("--publish and --review-run apply only to standalone workflows")
						}
					}
					result, err := installCampaign(cmd.Context(), gh, args[0], args[1:])
					if err != nil {
						return err
					}
					return printJSON(cmd, result)
				}
			}
			if err := cmd.Flags().Parse(args); err != nil {
				return err
			}
			args = cmd.Flags().Args()
			if err := cobra.ExactArgs(1)(cmd, args); err != nil {
				return err
			}
			spec, name, err := standaloneWorkflowSpec(args[0])
			if err != nil {
				return err
			}
			options := []string{"--dir", ".github/workflows"}
			if force {
				options = append(options, "--force")
			}
			if engine != "" {
				options = append(options, "--engine", engine)
			}
			prompt := nativeSetupGetPrompt(cmd)
			if reviewRun != "" && !publish {
				return errors.New("--review-run requires --publish")
			}
			if reviewRun != "" && !repositoryPattern.MatchString(reviewRun) {
				return errors.New("--review-run requires an exact OWNER/REPO")
			}
			if publish {
				if os.Getenv("CI") != "" {
					return errors.New("--publish is unavailable when CI is set")
				}
				prompt = &approvedWorkflowPrompt{publish: true, target: reviewRun}
			}
			if os.Getenv("CI") != "" {
				prompt = nil
			}
			var before map[string]string
			if prompt != nil {
				before, err = workflowAddSnapshot(cmd)
				if err != nil {
					return err
				}
			}
			result, err := installStandaloneWorkflow(cmd.Context(), gh, spec, name, options)
			if err != nil {
				return err
			}
			if prompt != nil {
				if err := finishWorkflowAdd(cmd, gh, prompt, name, before, result); err != nil {
					return err
				}
			}
			return printJSON(cmd, result)
		},
	}
	cmd.Flags().BoolVarP(&force, "force", "f", false, "Overwrite installed workflow files without resetting their CAO policy")
	cmd.Flags().StringVarP(&engine, "engine", "e", "", "Override the gh-aw AI engine")
	cmd.Flags().BoolVar(&publish, "publish", false, "Approve committing and pushing the workflow, lock and policy to the control repository's default branch")
	cmd.Flags().StringVar(&reviewRun, "review-run", "", "After publication, approve one review-mode run against this exact OWNER/REPO target")
	return cmd
}

func standaloneWorkflowSpec(input string) (spec, name string, err error) {
	invalid := func() (string, string, error) {
		return "", "", errors.New("add requires a catalog workflow name, an explicit .md workflow source, or a campaign coordinate or directory")
	}
	if input == "" || strings.HasPrefix(input, "-") || strings.ContainsAny(input, "*?[]\\\r\n") {
		return invalid()
	}
	spec = input
	source := input
	if strings.HasPrefix(input, "https://") {
		location, parseErr := url.Parse(input)
		if parseErr != nil || location.Host == "" || location.User != nil || location.RawQuery != "" || location.Fragment != "" {
			return invalid()
		}
		source = location.Path
	} else if index := strings.LastIndex(input, "@"); index >= 0 {
		source = input[:index]
		if index == len(input)-1 {
			return invalid()
		}
	}
	if slugPattern.MatchString(source) || strings.HasPrefix(source, catalogRepository+"/") && strings.Count(source, "/") == 2 {
		name = path.Base(source)
		if !slugPattern.MatchString(name) {
			return invalid()
		}
		if name == "repo-status" {
			name = "daily-repo-status"
		}
		spec = catalogRepository + "/.github/workflows/" + name + ".md" + strings.TrimPrefix(input, source)
	} else {
		if !strings.HasSuffix(source, ".md") {
			return invalid()
		}
		name = strings.TrimSuffix(path.Base(source), ".md")
	}
	if !slugPattern.MatchString(name) {
		return invalid()
	}
	return spec, name, nil
}

func installStandaloneWorkflow(ctx context.Context, gh ghExecutor, spec, name string, options []string) (map[string]any, error) {
	policy, err := nativeReadValidatedPolicy()
	create := errors.Is(err, os.ErrNotExist)
	if create {
		policy, _, err = newPolicy(ctx, gh)
	}
	if err != nil {
		return nil, err
	}
	workflowPath := filepath.Join(".github", "workflows", name+".md")
	for _, destination := range []string{policyPath, workflowPath, strings.TrimSuffix(workflowPath, ".md") + ".lock.yml"} {
		if _, err := repositoryPath(destination); err != nil {
			return nil, err
		}
	}
	args := append([]string{"aw", "add", spec}, options...)
	if _, stderr, err := gh(ctx, args...); err != nil {
		return nil, commandError("gh aw add failed; CAO policy was not changed", stderr, err)
	}
	if err := pinAutoUpgradeActions(); err != nil {
		return nil, err
	}
	if _, stderr, err := gh(ctx, "aw", "compile", workflowPath, "--strict", "--schedule-seed", catalogRepository, "--no-check-update"); err != nil {
		return nil, commandError("gh aw compile failed; CAO policy was not changed (inspect installed files; prepare the shared runtime with gh cao setup)", stderr, err)
	}
	if err := verifyStandaloneWorkflow(ctx, gh, workflowPath, name); err != nil {
		return nil, fmt.Errorf("workflow installation could not be registered; CAO policy was not changed (inspect installed files): %w", err)
	}
	// Re-read after installation so registration never replaces an install-time policy change.
	if !create {
		policy, err = nativeReadValidatedPolicy()
		if err != nil {
			return nil, err
		}
	}
	control, _ := policy["control-plane"].(map[string]any)
	if control == nil {
		control = map[string]any{}
		policy["control-plane"] = control
	}
	workflows, _ := control["workflows"].(map[string]any)
	if workflows == nil {
		workflows = map[string]any{}
		control["workflows"] = workflows
	}
	_, exists := workflows[name]
	if !exists {
		workflows[name] = map[string]any{"mode": "review", "max-mode": "review", "max-repositories": 1}
		if err := nativeValidatePolicy(policy); err != nil {
			return nil, fmt.Errorf("unable to register installed workflow: %w", err)
		}
		if err := writePolicy(policy, create); err != nil {
			return nil, fmt.Errorf("workflow installed but CAO policy could not be saved: %w", err)
		}
	}
	return map[string]any{"command": "add", "workflow": name, "policy": policyPath, "registration": workflows[name]}, nil
}

func verifyStandaloneWorkflow(ctx context.Context, gh ghExecutor, workflowPath, name string) error {
	content, err := os.ReadFile(workflowPath)
	if err != nil {
		return err
	}
	frontmatter, err := workflowFrontmatter(ctx, gh, string(content), workflowPath)
	if err != nil {
		return err
	}
	gate, _ := frontmatter["if"].(string)
	gate = strings.TrimSpace(gate)
	if strings.HasPrefix(gate, "${{") && strings.HasSuffix(gate, "}}") {
		gate = strings.TrimSpace(strings.TrimSuffix(strings.TrimPrefix(gate, "${{"), "}}"))
	}
	if gate != "needs.pre_activation.outputs.cao_authorized == 'true'" {
		return fmt.Errorf("%s must retain the CAO pre-activation gate", workflowPath)
	}
	imports, _ := frontmatter["imports"].([]any)
	found := false
	for _, value := range imports {
		entry, _ := value.(map[string]any)
		if entry["uses"] != "shared/control.md" {
			continue
		}
		if found {
			return fmt.Errorf("%s must not declare multiple shared/control.md imports", workflowPath)
		}
		found = true
		inputs, _ := entry["with"].(map[string]any)
		if inputs["role"] != "standalone" || inputs["workflow"] != name {
			return fmt.Errorf("%s must declare role: standalone and workflow: %s in its shared/control.md import", workflowPath, name)
		}
	}
	if found {
		lock := strings.TrimSuffix(workflowPath, ".md") + ".lock.yml"
		info, err := os.Stat(lock)
		if err != nil {
			return fmt.Errorf("installed workflow has no compiled lock: %w", err)
		}
		if !info.Mode().IsRegular() || info.Size() == 0 {
			return fmt.Errorf("installed workflow has no compiled lock: %s", lock)
		}
		return nil
	}
	return fmt.Errorf("%s is not a standalone CAO workflow: missing shared/control.md import", workflowPath)
}
