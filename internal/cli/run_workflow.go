package cli

import (
	"errors"
	"os"
	"strings"

	"github.com/spf13/cobra"
)

func runWorkflowCommand(gh ghExecutor) *cobra.Command {
	var target string
	cmd := &cobra.Command{
		Use:   "run WORKFLOW|SOURCE --target OWNER/REPO",
		Short: "Run a published standalone workflow once in review mode",
		Long: `Run a published, CAO-registered standalone workflow once in review mode.

The run uses the control repository's published default-branch revision, not
local edits. It requires the local default-branch HEAD to match the remote,
an active compiled workflow with workflow_dispatch and an explicit
safe_output_mode input, and a target inside explicit CAO scope.

The dispatch requests safe_output_mode=review, max_repos=1 and
safe_output_repo set to the control repository, so outputs are proposed for
review instead of written to the target. A run can spend AI credits. Passing
--target is the approval to dispatch; the command is refused when CI is set.

WORKFLOW is the installed name. A Markdown workflow SOURCE, such as the
pinned source passed to gh cao add, resolves to the same installed name.`,
		Example: `  gh cao run daily-repo-status --target octo/service
  gh cao run githubnext/agentics/workflows/daily-repo-status.md@<sha> --target octo/service`,
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			name := args[0]
			if !slugPattern.MatchString(name) {
				_, resolved, err := standaloneWorkflowSpec(name)
				if err != nil || !strings.Contains(name, ".md") {
					return errors.New("run requires an installed standalone workflow name or its Markdown source")
				}
				name = resolved
			}
			if !repositoryPattern.MatchString(target) {
				return errors.New("run requires --target OWNER/REPO")
			}
			if os.Getenv("CI") != "" {
				return errors.New("run is unavailable when CI is set")
			}
			var repository struct {
				Name          string `json:"nameWithOwner"`
				DefaultBranch struct {
					Name string `json:"name"`
				} `json:"defaultBranchRef"`
			}
			if err := nativeSetupJSON(cmd, gh, &repository, "repo", "view", "--json", "nameWithOwner,defaultBranchRef"); err != nil {
				return err
			}
			if !repositoryPattern.MatchString(repository.Name) || repository.DefaultBranch.Name == "" {
				return errors.New("unable to determine the control repository and its default branch")
			}
			branch, err := setupGit(cmd, "", "symbolic-ref", "--quiet", "--short", "HEAD")
			if err != nil || strings.TrimSpace(branch) != repository.DefaultBranch.Name {
				return errors.New("run requires the control checkout on its default branch")
			}
			commit, err := setupGit(cmd, "", "rev-parse", "HEAD")
			if err != nil {
				return err
			}
			publication := map[string]any{"repository": repository.Name, "commit": strings.TrimSpace(commit), "branch": repository.DefaultBranch.Name}
			result, err := offerWorkflowFirstRun(cmd, gh, &approvedWorkflowPrompt{target: target}, name, publication)
			if err != nil {
				return err
			}
			return printJSON(cmd, map[string]any{"command": "run", "workflow": name, "target": target, "mode": "review", "run": result})
		},
	}
	cmd.Flags().StringVar(&target, "target", "", "Exact in-scope OWNER/REPO for this review run")
	return cmd
}
