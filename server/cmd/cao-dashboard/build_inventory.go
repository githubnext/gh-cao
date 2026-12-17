package main

import (
	"encoding/json"
	"errors"
	"os"
	"strings"

	"github.com/spf13/cobra"

	debuglogger "github.com/githubnext/gh-cao/server/internal/logger"
	"github.com/githubnext/gh-cao/server/internal/server"
)

var buildInventoryLog = debuglogger.New("cao:dashboard:build-inventory")

// writeInventoryFile creates path exclusively with owner-only permissions. A
// partially written file is removed, but a pre-existing file is never touched.
func writeInventoryFile(path string, content []byte) error {
	file, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o600) // #nosec G304 -- Explicit operator-selected output; exclusive creation never overwrites an existing file.
	if err != nil {
		buildInventoryLog.Printf("inventory output rejected: reason=create_failed")
		return err
	}
	_, writeErr := file.Write(content)
	closeErr := file.Close()
	if err := errors.Join(writeErr, closeErr); err != nil {
		_ = os.Remove(path)
		buildInventoryLog.Printf("inventory output rejected: reason=write_failed")
		return err
	}
	buildInventoryLog.Printf("inventory output written: bytes=%d", len(content))
	return nil
}

// requireBuildInventoryFlags rejects a blank --repository, --revision or
// --output before any Git or filesystem work starts. It returns the names of
// the blank flags, which are safe to log, and a single error naming all three
// requirements.
func requireBuildInventoryFlags(repository, revision, output string) ([]string, error) {
	var missing []string
	for _, flag := range []struct{ name, value string }{
		{"repository", repository}, {"revision", revision}, {"output", output},
	} {
		if strings.TrimSpace(flag.value) == "" {
			missing = append(missing, flag.name)
		}
	}
	if len(missing) > 0 {
		buildInventoryLog.Printf("inventory build rejected: reason=missing_flags missing=%s", strings.Join(missing, ","))
		return missing, errors.New("--repository, --revision and --output are required")
	}
	return nil, nil
}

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
		if _, err := requireBuildInventoryFlags(*repository, *revision, *output); err != nil {
			return err
		}
		snapshot, err := server.BuildInventoryFromGit(cmd.Context(), *checkout, *repository, *revision)
		if err != nil {
			return err
		}
		if err := writeInventoryFile(*output, snapshot.Bytes()); err != nil {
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
