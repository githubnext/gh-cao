package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path"
	"regexp"
	"strings"

	"github.com/spf13/cobra"

	"github.com/githubnext/gh-cao/server/internal/collectnative"
)

var inventorySourceRevision = regexp.MustCompile(`^[a-fA-F0-9]{40}$`)
var inventoryCampaignID = regexp.MustCompile(`^[a-z0-9][a-z0-9-]{0,62}$`)
var inventoryFileSHA256 = regexp.MustCompile(`^[a-fA-F0-9]{64}$`)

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
		content, digest, err := reviewedInventoryFromGit(cmd.Context(), *checkout, *repository, *revision)
		if err != nil {
			return err
		}
		file, err := os.OpenFile(*output, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o600)
		if err != nil {
			return err
		}
		if _, err := file.Write(content); err != nil {
			_ = file.Close()
			_ = os.Remove(*output)
			return err
		}
		if err := file.Close(); err != nil {
			_ = os.Remove(*output)
			return err
		}
		return json.NewEncoder(cmd.OutOrStdout()).Encode(map[string]string{
			"sourceRepository": strings.ToLower(strings.TrimSpace(*repository)),
			"sourceSHA":        strings.ToLower(strings.TrimSpace(*revision)),
			"inventoryDigest":  digest,
		})
	}
	return cmd
}

func reviewedInventoryFromGit(ctx context.Context, checkout, repository, revision string) ([]byte, string, error) {
	revision = strings.ToLower(strings.TrimSpace(revision))
	if !inventorySourceRevision.MatchString(revision) {
		return nil, "", errors.New("an immutable full commit SHA is required")
	}
	if err := validateInventoryGitCommit(ctx, checkout, revision); err != nil {
		return nil, "", err
	}
	policyBytes, err := readInventoryGitObject(ctx, checkout, revision, ".github/workflows/cao.json")
	if err != nil {
		return nil, "", fmt.Errorf("read reviewed control policy: %w", err)
	}
	decoded, err := collectnative.DecodeUniqueJSON(policyBytes)
	if err != nil {
		return nil, "", fmt.Errorf("invalid reviewed control policy: %w", err)
	}
	document, ok := decoded.(map[string]any)
	if !ok {
		return nil, "", errors.New("reviewed control policy must be a JSON object")
	}
	control, ok := document["control-plane"].(map[string]any)
	if !ok {
		return nil, "", errors.New("reviewed control policy requires control-plane")
	}
	campaigns, ok := control["campaigns"].(map[string]any)
	if !ok {
		return nil, "", errors.New("reviewed control policy requires an explicit campaigns map")
	}
	campaignIDs := make(map[string]bool, len(campaigns))
	for id := range campaigns {
		if !inventoryCampaignID.MatchString(id) {
			return nil, "", fmt.Errorf("invalid campaign identifier %q", id)
		}
		campaignIDs[id] = true
	}
	records, err := readInstalledCampaignRecords(ctx, checkout, revision, campaignIDs)
	if err != nil {
		return nil, "", err
	}
	installed := make(map[string]collectnative.ReviewedCampaign, len(campaigns))
	for id := range campaigns {
		recordBytes, ok := records[id]
		if !ok {
			return nil, "", fmt.Errorf("campaign %q is declared but has no installed gh-aw package record", id)
		}
		campaign, err := readInstalledCampaign(ctx, checkout, revision, id, recordBytes)
		if err != nil {
			return nil, "", err
		}
		installed[id] = campaign
	}
	content, err := collectnative.BuildReviewedInventory(policyBytes, repository, revision, installed)
	if err != nil {
		return nil, "", err
	}
	sum := sha256.Sum256(content)
	return content, hex.EncodeToString(sum[:]), nil
}

func readInstalledCampaignRecords(ctx context.Context, checkout, revision string, campaignIDs map[string]bool) (map[string][]byte, error) {
	const catalogRepository = "githubnext/gh-cao"
	if len(campaignIDs) == 0 {
		return map[string][]byte{}, nil
	}
	paths, err := inventoryGitPaths(ctx, checkout, revision, ".github/aw/packages")
	if err != nil {
		return nil, fmt.Errorf("list installed gh-aw package records: %w", err)
	}
	records := make(map[string][]byte, len(campaignIDs))
	for _, recordPath := range paths {
		if path.Dir(recordPath) != ".github/aw/packages" || !strings.HasSuffix(recordPath, ".json") {
			continue
		}
		recordBytes, err := readInventoryGitObject(ctx, checkout, revision, recordPath)
		if err != nil {
			return nil, fmt.Errorf("read installed package record %q: %w", recordPath, err)
		}
		decoded, err := collectnative.DecodeUniqueJSON(recordBytes)
		if err != nil {
			return nil, fmt.Errorf("installed package record %q is invalid: %w", recordPath, err)
		}
		record, ok := decoded.(map[string]any)
		if !ok {
			return nil, fmt.Errorf("installed package record %q must be an object", recordPath)
		}
		packageName := inventoryRecordString(record, "package")
		if packageName == "" {
			continue
		}
		prefix := catalogRepository + "/"
		if !strings.HasPrefix(packageName, prefix) {
			continue
		}
		id := strings.TrimPrefix(packageName, prefix)
		if !campaignIDs[id] {
			continue
		}
		if _, exists := records[id]; exists {
			return nil, fmt.Errorf("multiple installed gh-aw package records found for campaign %q", id)
		}
		records[id] = recordBytes
	}
	return records, nil
}

func readInstalledCampaign(ctx context.Context, checkout, revision, id string, recordBytes []byte) (collectnative.ReviewedCampaign, error) {
	decoded, err := collectnative.DecodeUniqueJSON(recordBytes)
	if err != nil {
		return collectnative.ReviewedCampaign{}, fmt.Errorf("installed campaign record %q is invalid: %w", id, err)
	}
	record, ok := decoded.(map[string]any)
	if !ok {
		return collectnative.ReviewedCampaign{}, fmt.Errorf("installed campaign record %q must be an object", id)
	}
	if record["schemaVersion"] != json.Number("1") {
		return collectnative.ReviewedCampaign{}, fmt.Errorf("installed campaign record %q has an unsupported schema version", id)
	}
	packageName := inventoryRecordString(record, "package")
	if packageName != "githubnext/gh-cao/"+id {
		return collectnative.ReviewedCampaign{}, fmt.Errorf("installed campaign record %q has a mismatched package identity", id)
	}
	revisionSHA := inventoryRecordString(record, "resolvedCommit")
	files, ok := record["files"].([]any)
	if !ok {
		return collectnative.ReviewedCampaign{}, fmt.Errorf("installed campaign record %q requires a files array", id)
	}

	campaign := collectnative.ReviewedCampaign{
		Source:   inventoryRecordString(record, "source"),
		Revision: revisionSHA,
	}
	if campaign.Source == "" {
		campaign.Source = packageName
	}
	sourcePackage, _, _ := strings.Cut(campaign.Source, "@")
	if sourcePackage != packageName {
		return collectnative.ReviewedCampaign{}, fmt.Errorf("installed campaign record %q has a mismatched source coordinate", id)
	}
	workflowFiles := map[string]bool{}
	workflowSources := map[string][]byte{}
	destinations := map[string]bool{}
	for _, value := range files {
		entry, ok := value.(map[string]any)
		if !ok {
			return collectnative.ReviewedCampaign{}, fmt.Errorf("installed campaign record %q contains an invalid file entry", id)
		}
		destination := inventoryRecordString(entry, "destination")
		if !safeInventoryPath(destination) {
			return collectnative.ReviewedCampaign{}, fmt.Errorf("installed campaign record %q contains an unsafe destination", id)
		}
		if destinations[destination] {
			return collectnative.ReviewedCampaign{}, fmt.Errorf("installed campaign record %q contains a duplicate destination", id)
		}
		destinations[destination] = true
		if strings.HasSuffix(destination, "/README.md") && campaign.ReadmePath == "" {
			campaign.ReadmePath = destination
		}
		workflowPath := inventoryWorkflowPath(destination)
		if workflowPath != "" {
			fileSHA := inventoryRecordString(entry, "sha256")
			if !inventoryFileSHA256.MatchString(fileSHA) {
				return collectnative.ReviewedCampaign{}, fmt.Errorf("installed campaign record %q contains an invalid workflow SHA256", id)
			}
			content, err := readInventoryGitObject(ctx, checkout, revision, destination)
			if err != nil {
				return collectnative.ReviewedCampaign{}, fmt.Errorf("read campaign workflow %q: %w", destination, err)
			}
			actualSHA := sha256.Sum256(content)
			if !strings.EqualFold(fileSHA, hex.EncodeToString(actualSHA[:])) {
				return collectnative.ReviewedCampaign{}, fmt.Errorf("campaign workflow %q does not match its installed package record", destination)
			}
			workflowFiles[workflowPath] = false
			workflowSources[workflowPath] = content
		}
	}
	for workflowPath := range workflowFiles {
		lockPath := strings.TrimSuffix(workflowPath, ".md") + ".lock.yml"
		compiled, err := inventoryGitObjectExists(ctx, checkout, revision, lockPath)
		if err != nil {
			return collectnative.ReviewedCampaign{}, fmt.Errorf("check compiled campaign workflow %q: %w", lockPath, err)
		}
		workflowFiles[workflowPath] = compiled
	}
	manifestPath := id + "/aw.yml"
	manifest, err := readInventoryGitObject(ctx, checkout, revision, manifestPath)
	if err != nil {
		return collectnative.ReviewedCampaign{}, fmt.Errorf("read campaign manifest %q: %w", manifestPath, err)
	}
	campaign.Name = inventoryYAMLScalar(manifest, "name")
	campaign.Description = inventoryYAMLScalar(manifest, "description")
	campaign.MinVersion = inventoryYAMLScalar(manifest, "min-version")
	if campaign.ReadmePath == "" {
		readmePath := id + "/README.md"
		if exists, err := inventoryGitObjectExists(ctx, checkout, revision, readmePath); err != nil {
			return collectnative.ReviewedCampaign{}, fmt.Errorf("check campaign README %q: %w", readmePath, err)
		} else if exists {
			campaign.ReadmePath = readmePath
		}
	}
	if campaign.Name == "" {
		campaign.Name = id
	}
	for workflowPath, compiled := range workflowFiles {
		campaign.Workflows = append(campaign.Workflows, collectnative.ReviewedWorkflow{
			Path: workflowPath, Name: inventoryWorkflowName(workflowSources[workflowPath]), Compiled: compiled,
		})
	}
	return campaign, nil
}

func inventoryGitPaths(ctx context.Context, checkout, revision, directory string) ([]string, error) {
	if !safeInventoryPath(directory) {
		return nil, errors.New("unsafe committed source directory")
	}
	var output inventoryOutputBuffer
	output.limit = collectnative.InventoryMaxBytes
	command := exec.CommandContext(ctx, "git", "-C", checkout, "ls-tree", "-r", "-z", "--name-only", revision, "--", directory) // #nosec G204 -- Fixed git subcommand; revision and path are validated and no shell is used.
	command.Stdout = &output
	command.Stderr = io.Discard
	if err := command.Run(); err != nil {
		if errors.Is(err, errInventoryOutputLimit) {
			return nil, collectnative.ErrCapacity
		}
		return nil, fmt.Errorf("git source listing failed: %w", err)
	}
	var paths []string
	for _, name := range strings.Split(strings.TrimSuffix(output.String(), "\x00"), "\x00") {
		if name == "" {
			continue
		}
		paths = append(paths, name)
	}
	return paths, nil
}

func readInventoryGitObject(ctx context.Context, checkout, revision, object string) ([]byte, error) {
	if !safeInventoryPath(object) {
		return nil, errors.New("unsafe committed source path")
	}
	var output inventoryOutputBuffer
	output.limit = collectnative.InventoryMaxBytes
	command := exec.CommandContext(ctx, "git", "-C", checkout, "show", revision+":"+object) // #nosec G204 -- Fixed git subcommand; revision and object path are validated and no shell is used.
	command.Stdout = &output
	command.Stderr = io.Discard
	if err := command.Run(); err != nil {
		if errors.Is(err, errInventoryOutputLimit) {
			return nil, collectnative.ErrCapacity
		}
		return nil, fmt.Errorf("git source lookup failed: %w", err)
	}
	return bytes.Clone(output.Bytes()), nil
}

func inventoryGitObjectExists(ctx context.Context, checkout, revision, object string) (bool, error) {
	if !safeInventoryPath(object) {
		return false, errors.New("unsafe committed source path")
	}
	paths, err := inventoryGitPaths(ctx, checkout, revision, object)
	if err != nil {
		return false, err
	}
	for _, path := range paths {
		if path == object {
			return true, nil
		}
	}
	return false, nil
}

func validateInventoryGitCommit(ctx context.Context, checkout, revision string) error {
	var output inventoryOutputBuffer
	output.limit = 64
	command := exec.CommandContext(ctx, "git", "-C", checkout, "cat-file", "-t", revision) // #nosec G204 -- Fixed git subcommand and validated full object SHA; no shell is used.
	command.Stdout = &output
	command.Stderr = io.Discard
	if err := command.Run(); err != nil {
		return fmt.Errorf("source revision is not a commit in the selected checkout: %w", err)
	}
	if strings.TrimSpace(output.String()) != "commit" {
		return errors.New("source revision is not a commit in the selected checkout")
	}
	return nil
}

func safeInventoryPath(value string) bool {
	return value != "" && !strings.Contains(value, "\\") && !path.IsAbs(value) &&
		path.Clean(value) == value && value != "." && !strings.HasPrefix(value, "../")
}

func inventoryWorkflowPath(destination string) string {
	const prefix = ".github/workflows/"
	if !strings.HasPrefix(destination, prefix) {
		return ""
	}
	name := strings.TrimPrefix(destination, prefix)
	if name == "" || strings.Contains(name, "/") {
		return ""
	}
	if strings.HasSuffix(name, ".md") {
		return destination
	}
	return ""
}

func inventoryWorkflowName(source []byte) string {
	lines := strings.Split(string(source), "\n")
	if len(lines) == 0 || strings.TrimSpace(lines[0]) != "---" {
		return ""
	}
	for _, line := range lines[1:] {
		if strings.TrimSpace(line) == "---" {
			break
		}
		if name := inventoryYAMLLineScalar(line, "name"); name != "" {
			return name
		}
	}
	return ""
}

func inventoryYAMLScalar(source []byte, key string) string {
	for _, line := range strings.Split(string(source), "\n") {
		if !strings.HasPrefix(line, " ") && !strings.HasPrefix(line, "\t") {
			if value := inventoryYAMLLineScalar(line, key); value != "" {
				return value
			}
		}
	}
	return ""
}

func inventoryYAMLLineScalar(line, key string) string {
	name, value, found := strings.Cut(line, ":")
	if !found || strings.TrimSpace(name) != key {
		return ""
	}
	value = strings.TrimSpace(value)
	if len(value) >= 2 && value[0] == '"' && value[len(value)-1] == '"' {
		var decoded string
		if json.Unmarshal([]byte(value), &decoded) == nil {
			return strings.TrimSpace(decoded)
		}
		return ""
	}
	if len(value) >= 2 && value[0] == '\'' && value[len(value)-1] == '\'' {
		return strings.TrimSpace(strings.ReplaceAll(value[1:len(value)-1], "''", "'"))
	}
	if comment := strings.Index(value, " #"); comment >= 0 {
		value = strings.TrimSpace(value[:comment])
	}
	return value
}

func inventoryRecordString(record map[string]any, key string) string {
	value, _ := record[key].(string)
	return strings.TrimSpace(value)
}

var errInventoryOutputLimit = errors.New("committed source exceeds the inventory byte limit")

type inventoryOutputBuffer struct {
	bytes.Buffer
	limit int
}

func (buffer *inventoryOutputBuffer) Write(content []byte) (int, error) {
	if len(content) > buffer.limit-buffer.Len() {
		return 0, errInventoryOutputLimit
	}
	return buffer.Buffer.Write(content)
}
