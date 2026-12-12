package main

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"os"

	"github.com/spf13/cobra"

	"github.com/githubnext/gh-cao/server/internal/adxingest"
	"github.com/githubnext/gh-cao/server/internal/adxtrace"
	"github.com/githubnext/gh-cao/server/internal/logger"
)

var adxLog = logger.New("cao:dashboard:adx")

// traceSettings resolves trace configuration and the destination namespace
// from the environment, requiring tracing and a destination to be configured.
func traceSettings(get func(string) string) (adxtrace.Config, string, error) {
	config, err := adxtrace.FromEnv(get)
	if err != nil {
		adxLog.Printf("trace configuration rejected: reason=invalid_config")
		return config, "", err
	}
	if !config.Enabled || get("CAO_ADX_ENDPOINT") == "" || get("CAO_ADX_DATABASE") == "" {
		adxLog.Printf("trace configuration incomplete: enabled=%t", config.Enabled)
		return config, "", errors.New("trace configuration and destination identity are required")
	}
	return config, adxtrace.Namespace(get("CAO_ADX_ENDPOINT"), get("CAO_ADX_DATABASE")), nil
}

func newADXCommand() *cobra.Command {
	command := &cobra.Command{Use: "adx", Short: "Optional ADX destination setup"}
	command.AddCommand(&cobra.Command{
		Use: "schema", Short: "Print operator-applied ADX snapshot and unified trace KQL",
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			_, err := cmd.OutOrStdout().Write([]byte(adxingest.Schema() + "\n" + adxtrace.Schema()))
			return err
		},
	})
	command.AddCommand(newTracesCommand())
	return command
}

const traceWithdrawalNotice = "Withdrawal persisted; the running trace worker will invalidate destination readiness. Physical purge and external copies require the operator erasure process.\n"

// runTraceStatus prints the private spool status as JSON.
func runTraceStatus(ctx context.Context, out io.Writer, get func(string) string) error {
	config, namespace, err := traceSettings(get)
	if err != nil {
		return err
	}
	status, err := adxtrace.Inspect(ctx, config, namespace)
	if err != nil {
		return err
	}
	return json.NewEncoder(out).Encode(status)
}

// runTraceWithdraw persists a repository withdrawal and prints the operator
// notice only after the spool accepted it.
func runTraceWithdraw(ctx context.Context, out io.Writer, get func(string) string, repository string) error {
	config, namespace, err := traceSettings(get)
	if err != nil {
		return err
	}
	if err := adxtrace.Withdraw(ctx, config, namespace, repository); err != nil {
		adxLog.Printf("trace withdrawal failed")
		return err
	}
	adxLog.Printf("trace withdrawal persisted")
	_, err = io.WriteString(out, traceWithdrawalNotice)
	return err
}

// runTraceDataset exports the approved dataset described by the private spec
// file and prints the resulting path.
func runTraceDataset(ctx context.Context, out io.Writer, get func(string) string, spec string) error {
	config, namespace, err := traceSettings(get)
	if err != nil {
		return err
	}
	path, err := adxtrace.ExportDatasetFile(ctx, config, namespace, spec)
	if err != nil {
		return err
	}
	adxLog.Printf("trace dataset exported")
	_, err = io.WriteString(out, path+"\n")
	return err
}

func newTracesCommand() *cobra.Command {
	command := &cobra.Command{Use: "traces", Short: "Inspect private trace state; no destination calls or training"}
	command.AddCommand(&cobra.Command{Use: "status", Args: cobra.NoArgs, RunE: func(cmd *cobra.Command, _ []string) error {
		return runTraceStatus(cmd.Context(), cmd.OutOrStdout(), os.Getenv)
	}})
	command.AddCommand(&cobra.Command{Use: "withdraw owner/repository", Args: cobra.ExactArgs(1), RunE: func(cmd *cobra.Command, args []string) error {
		return runTraceWithdraw(cmd.Context(), cmd.OutOrStdout(), os.Getenv, args[0])
	}})
	var spec string
	dataset := &cobra.Command{Use: "dataset", Args: cobra.NoArgs, RunE: func(cmd *cobra.Command, _ []string) error {
		return runTraceDataset(cmd.Context(), cmd.OutOrStdout(), os.Getenv, spec)
	}}
	dataset.Flags().StringVar(&spec, "spec", "", "Private approved dataset specification with labels, tool schemas and split groups")
	command.AddCommand(dataset)
	return command
}
