package cli

import (
	"encoding/json"
	"errors"
	"io"
	"os"
	"strings"

	"github.com/spf13/cobra"

	"github.com/githubnext/gh-cao/internal/valueprocedure"
)

// Native gh-aw-value import maps one `gh aw value` schema-1 report onto the
// existing Operational Value evidence packet through the shared
// valueprocedure mapping used by native collection. It never measures,
// acquires or approves a measure: the caller attests review with
// --reviewed-measure, and unavailable evidence is omitted or labelled instead
// of becoming zero.

func nativeValueImport(cmd *cobra.Command, args []string) error {
	if len(args) != 2 || len(args[0]) > 200 || !repositoryPattern.MatchString(args[0]) || !slugPattern.MatchString(args[1]) {
		return errors.New("value import requires OWNER/REPO and an exact lowercase workflow slug")
	}
	content, err := nativeValueReadInput(nativeString(cmd, "report"))
	if err != nil {
		return errors.New(strings.ReplaceAll(err.Error(), "--input", "--report"))
	}
	envelope, err := nativeValueImportEnvelope(content, args[0], args[1], nativeBool(cmd, "reviewed-measure"))
	if err != nil {
		return err
	}
	encoded, err := json.Marshal(envelope)
	if err != nil {
		return errors.New("unable to encode imported value evidence")
	}
	encoded = append(encoded, '\n')
	if len(encoded) > nativeValueMaxInput {
		return errors.New("imported value evidence exceeds the 8 MiB publication budget")
	}
	output := nativeString(cmd, "output")
	if output == "" || output == "-" {
		_, err = io.Writer(cmd.OutOrStdout()).Write(encoded)
		return err
	}
	return os.WriteFile(output, encoded, 0o600)
}

// nativeValueImportEnvelope converts one native report into a publishable
// schema-v2 operational_value_evidence envelope for the exact workflow.
func nativeValueImportEnvelope(content []byte, repository, workflow string, reviewed bool) (map[string]any, error) {
	report, err := valueprocedure.DecodeReport(content)
	if err != nil {
		return nil, errors.New("--" + err.Error())
	}
	if report.MeasurementStatus == "configured" && strings.TrimSpace(report.Measurement.ID) != "" && !reviewed &&
		strings.EqualFold(report.Measurement.Repository, repository) && report.Measurement.Workflow == workflow {
		return nil, errors.New("--reviewed-measure is required: attest that a human reviewed this exact native measure; generated measure proposals are not approved")
	}
	return valueprocedure.Envelope(report, repository, workflow)
}
