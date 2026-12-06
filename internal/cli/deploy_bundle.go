package cli

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/spf13/cobra"

	"github.com/githubnext/gh-cao/internal/topology"
)

func addDeployBundleCommands(command *cobra.Command) {
	init := &cobra.Command{
		Use: "init", Short: "Write an example feature configuration without overwriting files", Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			destination, _ := cmd.Flags().GetString("out")
			deployment, _ := cmd.Flags().GetString("deployment")
			if err := topology.InitExample(destination, deployment); err != nil {
				return err
			}
			_, err := fmt.Fprintf(cmd.OutOrStdout(), "Wrote example requirements to %s; replace example identities before use.\n", destination)
			return err
		},
	}
	init.Flags().String("out", "requirements.yaml", "New YAML requirements file")
	init.Flags().String("deployment", "azure-container-apps", "Example: single-vm, minimal-azure, azure-container-apps, or full-azure")
	generate := &cobra.Command{
		Use: "generate", Short: "Resolve requirements and write a new deployment folder", Args: cobra.NoArgs,
		Long: `Resolve requirements and write a new review-only deployment folder.

Container Apps profiles (azure-container-apps, full-azure) run
'aspire publish' on the CAO Go AppHost and require the Aspire CLI 17.0.0 and
Microsoft's Bicep CLI on PATH. Compact profiles (single-vm, minimal-azure)
require only the Bicep CLI. Generation never deploys resources.`,
		RunE: func(cmd *cobra.Command, _ []string) error {
			source, _ := cmd.Flags().GetString("config")
			destination, _ := cmd.Flags().GetString("out")
			if destination == "" {
				return fmt.Errorf("deploy generate requires --out")
			}

			content, err := topology.ReadRequirements(source)
			if err != nil {
				return err
			}
			directory, err := filepath.Abs(destination)
			if err != nil {
				return err
			}
			appHost, _ := cmd.Flags().GetString("apphost")
			if appHost == "" && requiresAppHost(content) {
				if appHost, err = defaultAppHost(cmd.Context()); err != nil {
					return err
				}
			}
			result, err := topology.Generate(cmd.Context(), content, directory,
				topology.AspireCLI{AppHost: appHost, Diagnostics: cmd.ErrOrStderr()},
				topology.BicepCLI{Diagnostics: cmd.ErrOrStderr()})
			if err != nil {
				return err
			}
			return deployBundleReport(cmd, "Generated", directory, result)
		},
	}
	generate.Flags().String("config", "requirements.yaml", "Reviewed YAML feature choices and non-secret parameters")
	generate.Flags().String("out", "", "New private deployment folder (must not exist)")
	generate.Flags().String("apphost", "", "Aspire Go AppHost for Container Apps (default: server/aspire/apphost.go in the current directory or Git checkout)")
	check := &cobra.Command{
		Use: "check DIRECTORY", Short: "Check architecture rules, TOSCA dependencies and bundle drift", Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			directory, err := filepath.Abs(args[0])
			if err != nil {
				return err
			}
			result, err := topology.Check(cmd.Context(), directory)
			if err != nil {
				return err
			}
			return deployBundleReport(cmd, "Checked", directory, result)
		},
	}
	command.AddCommand(init, generate, check)
}

func deployCommand() *cobra.Command {
	command := &cobra.Command{
		Use:   "deploy",
		Short: "Generate and check review-only CAO deployment bundles",
		Long: `Resolve deployment dependencies from generated TOSCA requirements.

init, generate and check prepare offline, review-only deployment bundles from
YAML feature choices and emit a TOSCA 1.3 deployment template. Templates,
examples and runbooks are embedded in Go. Compact generation requires
Microsoft's official Bicep CLI on PATH; Container Apps generation also runs
'aspire publish' on the CAO Go AppHost with the Aspire CLI 17.0.0. Checking is
offline. These commands never deploy resources or change GitHub Apps.`,
		Args: cobra.NoArgs,
		RunE: func(*cobra.Command, []string) error {
			return fmt.Errorf("deploy requires init, generate, or check")
		},
	}
	addDeployBundleCommands(command)
	return command
}

func deployBundleReport(cmd *cobra.Command, verb, directory string, result topology.Topology) error {
	report, err := topology.ReadRuleReport(directory)
	if err != nil {
		return err
	}
	_, err = fmt.Fprintf(cmd.OutOrStdout(), "%s %s %s topology (%d components): %s\nArchitecture rules: %d errors, %d warnings; see RULES.md.\nExternal prerequisites require independent evidence; no deployment or App changes performed.\n", verb, result.Backend, result.Features.Deployment, len(result.Nodes), directory, report.Errors, report.Warnings)
	return err
}

const defaultAppHostPath = "server/aspire/apphost.go"

func requiresAppHost(content []byte) bool {
	input, err := topology.Parse(content)
	return err == nil && input.Features.Deployment == "azure-container-apps"
}

// defaultAppHost finds the AppHost in the current directory, then at the Git
// checkout root.
func defaultAppHost(ctx context.Context) (string, error) {
	candidates := []string{}
	if directory, err := os.Getwd(); err == nil {
		candidates = append(candidates, filepath.Join(directory, filepath.FromSlash(defaultAppHostPath)))
	}
	if output, err := exec.CommandContext(ctx, "git", "rev-parse", "--show-toplevel").Output(); err == nil {
		if root := strings.TrimSpace(string(output)); root != "" {
			candidates = append(candidates, filepath.Join(root, filepath.FromSlash(defaultAppHostPath)))
		}
	}
	for _, candidate := range candidates {
		if info, err := os.Stat(candidate); err == nil && info.Mode().IsRegular() {
			return candidate, nil
		} else if err != nil && !errors.Is(err, os.ErrNotExist) {
			return "", err
		}
	}
	return "", fmt.Errorf("container apps generation requires the CAO Aspire AppHost; %s was not found in the current directory or Git checkout; pass --apphost pointing to server/aspire/apphost.go in a gh-cao checkout or an extracted cao-azure release asset", defaultAppHostPath)
}
