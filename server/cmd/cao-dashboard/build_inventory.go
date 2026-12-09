package main

import (
	"encoding/json"
	"errors"
	"os"
	"strings"

	"github.com/spf13/cobra"

	"github.com/githubnext/gh-cao/server/internal/server"
)

func newBuildInventoryCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "build-inventory",
		Short: "build a source-bound native inventory from a reviewed control-repository commit",
		Args:  cobra.NoArgs,
	}
	checkout := cmd.Flags().String("checkout", ".", "local Git checkout containing the exact source commit")
	repository := cmd.Flags().String("repository", "", "canonical owner/repository for the control repository (required)")
	revision := cmd.Flags().String("revision", "", "full immutable control-repository commit SHA (required)")
	output := cmd.Flags().String("output", "", "new inventory JSON file to create (required)")
	cmd.RunE = func(cmd *cobra.Command, _ []string) error {
		if strings.TrimSpace(*repository) == "" || strings.TrimSpace(*revision) == "" || strings.TrimSpace(*output) == "" {
			return errors.New("--repository, --revision and --output are required")
		}
		snapshot, err := server.BuildInventoryFromGit(cmd.Context(), *checkout, *repository, *revision)
		if err != nil {
			return err
		}
		file, err := os.OpenFile(*output, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o600)
		if err != nil {
			return err
		}
		if _, err := file.Write(snapshot.Bytes()); err != nil {
			_ = file.Close()
			_ = os.Remove(*output)
			return err
		}
		if err := file.Close(); err != nil {
			_ = os.Remove(*output)
			return err
		}
		return json.NewEncoder(cmd.OutOrStdout()).Encode(map[string]string{
			"sourceRepository": snapshot.Provenance.SourceRepository,
			"sourceSHA":        snapshot.Provenance.SourceSHA,
			"inventoryDigest":  snapshot.Digest,
		})
	}
	return cmd
}
