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
	"net"
	"net/http"
	"net/url"
	"os"
	"path"
	"regexp"
	"slices"
	"strings"
	"time"

	"github.com/spf13/cobra"

	"github.com/githubnext/gh-cao/server/internal/collectnative"
	"github.com/githubnext/gh-cao/server/internal/model"
)

var reviewSlug = regexp.MustCompile(`^[a-z0-9]+(?:-[a-z0-9]+)*$`)
var reviewRepository = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9-]*/[A-Za-z0-9._-]+$`)
var reviewCommit = regexp.MustCompile(`^[a-f0-9]{40}$`)

type reviewInventoryAPI struct {
	base   *url.URL
	token  string
	client *http.Client
	used   int
	bytes  int
}

type reviewInventoryFile struct {
	Name string `json:"name"`
	Path string `json:"path"`
	Type string `json:"type"`
}

type installedCampaignPackage struct {
	name           string
	resolvedCommit string
}

type reviewCampaignDeclaration struct {
	Campaign            string            `json:"campaign"`
	Orchestrator        string            `json:"orchestrator"`
	Workers             map[string]string `json:"workers"`
	StandaloneWorkflows []string          `json:"standalone-workflows"`
}

type reviewWorkflowRole struct {
	role   string
	worker string
}

func newReviewInventoryCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "review-inventory",
		Short: "build a source-bound inventory from a reviewed control-repository revision",
		Args:  cobra.NoArgs,
	}
	repository := cmd.Flags().String("repository", "", "control repository owner/name (required)")
	revision := cmd.Flags().String("revision", "", "immutable 40-character control-repository commit (required)")
	output := cmd.Flags().String("output", "", "new inventory JSON file (required)")
	apiURL := cmd.Flags().String("api-url", "", "GitHub.com API URL; defaults to https://api.github.com")
	cmd.RunE = func(cmd *cobra.Command, _ []string) error {
		if strings.TrimSpace(*repository) == "" || strings.TrimSpace(*revision) == "" ||
			strings.TrimSpace(*output) == "" {
			return errors.New("--repository, --revision and --output are required")
		}
		token := os.Getenv("GH_TOKEN")
		if token == "" {
			token = os.Getenv("GITHUB_TOKEN")
		}
		api, err := newReviewInventoryAPI(*apiURL, token)
		if err != nil {
			return err
		}
		content, digest, err := api.build(cmd.Context(), *repository, *revision)
		if err != nil {
			return err
		}
		file, err := os.OpenFile(*output, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o600)
		if err != nil {
			return err
		}
		_, writeErr := file.Write(content)
		closeErr := file.Close()
		if err := errors.Join(writeErr, closeErr); err != nil {
			_ = os.Remove(*output)
			return err
		}
		return json.NewEncoder(cmd.OutOrStdout()).Encode(map[string]string{
			"sourceRepository": strings.ToLower(*repository),
			"sourceSHA":        *revision,
			"inventoryDigest":  digest,
		})
	}
	return cmd
}

func newReviewInventoryAPI(apiURL, token string) (*reviewInventoryAPI, error) {
	value := strings.TrimSpace(apiURL)
	if value == "" {
		value = "https://api.github.com"
	}
	base, err := url.Parse(value)
	address := net.ParseIP(baseHostname(base))
	githubAPI := base != nil && strings.EqualFold(base.Hostname(), "api.github.com") &&
		(base.Port() == "" || base.Port() == "443")
	if err != nil || base.User != nil || base.RawQuery != "" || base.Fragment != "" ||
		base.Host == "" || !(base.Scheme == "https" && githubAPI ||
		base.Scheme == "http" && address != nil && address.IsLoopback()) {
		return nil, errors.New("review inventory requires GitHub HTTPS or a numeric loopback API URL")
	}
	if !strings.HasSuffix(base.Path, "/") {
		base.Path += "/"
	}
	if strings.ContainsAny(token, "\r\n") {
		return nil, errors.New("invalid GitHub API credential")
	}
	client := &http.Client{Timeout: 30 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error {
		return http.ErrUseLastResponse
	}}
	return &reviewInventoryAPI{base: base, token: token, client: client}, nil
}

func baseHostname(base *url.URL) string {
	if base == nil {
		return ""
	}
	return base.Hostname()
}

func (a *reviewInventoryAPI) request(ctx context.Context, endpoint, accept string) ([]byte, bool, error) {
	if a.used >= 4096 {
		return nil, false, collectnative.ErrCapacity
	}
	a.used++
	relative, err := url.Parse(endpoint)
	if err != nil || relative.IsAbs() || relative.Host != "" || strings.HasPrefix(endpoint, "/") {
		return nil, false, errors.New("invalid GitHub API endpoint")
	}
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, a.base.ResolveReference(relative).String(), nil)
	if err != nil {
		return nil, false, errors.New("unable to create GitHub API request")
	}
	request.Header.Set("Accept", accept)
	request.Header.Set("X-GitHub-Api-Version", "2022-11-28")
	if a.token != "" {
		request.Header.Set("Authorization", "Bearer "+a.token)
	}
	response, err := a.client.Do(request)
	if err != nil {
		if ctx.Err() != nil {
			return nil, false, ctx.Err()
		}
		return nil, false, errors.New("GitHub API request failed")
	}
	defer func() { _ = response.Body.Close() }()
	if response.StatusCode == http.StatusNotFound {
		return nil, true, nil
	}
	if response.StatusCode != http.StatusOK {
		return nil, false, fmt.Errorf("GitHub API returned HTTP %d", response.StatusCode)
	}
	content, err := io.ReadAll(io.LimitReader(response.Body, collectnative.InventoryMaxBytes+1))
	if err != nil || len(content) > collectnative.InventoryMaxBytes ||
		len(content) > collectnative.InventoryMaxBytes-a.bytes {
		return nil, false, collectnative.ErrCapacity
	}
	a.bytes += len(content)
	return content, false, nil
}

func (a *reviewInventoryAPI) content(ctx context.Context, repository, revision, file string) ([]byte, bool, error) {
	owner, name, ok := strings.Cut(repository, "/")
	if !ok || !reviewRepository.MatchString(repository) || !reviewCommit.MatchString(revision) ||
		file == "" || path.Clean(file) != file || strings.HasPrefix(file, "/") ||
		strings.ContainsAny(file, `\?#`) {
		return nil, false, errors.New("invalid reviewed repository content identity")
	}
	parts := strings.Split(file, "/")
	for index := range parts {
		if parts[index] == "" || parts[index] == "." || parts[index] == ".." {
			return nil, false, errors.New("invalid reviewed repository content path")
		}
		parts[index] = url.PathEscape(parts[index])
	}
	endpoint := "repos/" + url.PathEscape(owner) + "/" + url.PathEscape(name) + "/contents/" +
		strings.Join(parts, "/") + "?ref=" + url.QueryEscape(revision)
	return a.request(ctx, endpoint, "application/vnd.github.raw+json")
}

func (a *reviewInventoryAPI) directory(ctx context.Context, repository, revision, directory string) ([]reviewInventoryFile, error) {
	owner, name, ok := strings.Cut(repository, "/")
	if !ok || !reviewRepository.MatchString(repository) || !reviewCommit.MatchString(revision) {
		return nil, errors.New("invalid installed campaign directory identity")
	}
	parts := strings.Split(directory, "/")
	for index := range parts {
		if parts[index] == "" || parts[index] == "." || parts[index] == ".." {
			return nil, errors.New("invalid installed campaign directory path")
		}
		parts[index] = url.PathEscape(parts[index])
	}
	endpoint := "repos/" + url.PathEscape(owner) + "/" + url.PathEscape(name) + "/contents/" +
		strings.Join(parts, "/") + "?ref=" + url.QueryEscape(revision)
	content, missing, err := a.request(ctx, endpoint, "application/vnd.github+json")
	if err != nil {
		return nil, err
	}
	if missing {
		return nil, nil
	}
	var entries []reviewInventoryFile
	if err := json.Unmarshal(content, &entries); err != nil || len(entries) > 1024 {
		return nil, errors.New("invalid installed campaign inventory directory")
	}
	return entries, nil
}

func (a *reviewInventoryAPI) installedCampaigns(ctx context.Context, repository, revision string) ([]installedCampaignPackage, map[string]bool, error) {
	var records []installedCampaignPackage
	manifests := map[string]bool{}
	entries, err := a.directory(ctx, repository, revision, ".github/aw/campaigns")
	if err != nil {
		return nil, nil, err
	}
	for _, entry := range entries {
		slug := strings.TrimSuffix(entry.Name, ".json")
		if entry.Type != "file" || !strings.HasSuffix(entry.Name, ".json") ||
			entry.Path != path.Join(".github/aw/campaigns", entry.Name) || !reviewSlug.MatchString(slug) {
			continue
		}
		content, missing, err := a.content(ctx, repository, revision, entry.Path)
		if err != nil || missing {
			if err != nil {
				return nil, nil, err
			}
			return nil, nil, errors.New("installed campaign manifest disappeared at the reviewed revision")
		}
		value, err := decodeReviewJSON(content)
		if err != nil {
			return nil, nil, errors.New("invalid installed campaign ownership manifest")
		}
		document, ok := value.(map[string]any)
		if !ok {
			return nil, nil, errors.New("installed campaign ownership manifest must be an object")
		}
		if campaign, exists := document["campaign"]; exists && campaign != slug {
			return nil, nil, errors.New("installed campaign ownership manifest identity mismatch")
		}
		manifests[slug] = true
	}

	entries, err = a.directory(ctx, repository, revision, ".github/aw/packages")
	if err != nil {
		return nil, nil, err
	}
	for _, entry := range entries {
		if entry.Type != "file" || !strings.HasSuffix(entry.Name, ".json") ||
			entry.Path != path.Join(".github/aw/packages", entry.Name) {
			continue
		}
		content, missing, err := a.content(ctx, repository, revision, entry.Path)
		if err != nil || missing {
			if err != nil {
				return nil, nil, err
			}
			return nil, nil, errors.New("installed campaign package record disappeared at the reviewed revision")
		}
		value, err := decodeReviewJSON(content)
		if err != nil {
			return nil, nil, errors.New("invalid installed campaign package record")
		}
		fields, ok := value.(map[string]any)
		if !ok {
			return nil, nil, errors.New("installed campaign package record must be an object")
		}
		text := func(key string) string {
			value, _ := fields[key].(string)
			return strings.TrimSpace(value)
		}
		name := text("package")
		if name == "" {
			name = text("campaign")
		}
		if name == "" {
			name, _, _ = strings.Cut(text("source"), "@")
		}
		if name == "" || len(strings.Split(name, "/")) == 2 {
			continue
		}
		commit := text("resolvedCommit")
		if !reviewPackagePath(name) || !reviewCommit.MatchString(commit) {
			return nil, nil, errors.New("installed campaign package record requires a package identity and immutable resolvedCommit")
		}
		records = append(records, installedCampaignPackage{name: name, resolvedCommit: commit})
	}
	slices.SortFunc(records, func(left, right installedCampaignPackage) int {
		return strings.Compare(left.name, right.name)
	})
	return records, manifests, nil
}

func reviewPackagePath(value string) bool {
	parts := strings.Split(value, "/")
	if len(parts) < 3 || !reviewRepository.MatchString(strings.Join(parts[:2], "/")) {
		return false
	}
	for _, part := range parts[2:] {
		if part == "" || part == "." || part == ".." || strings.ContainsAny(part, `\?#`) {
			return false
		}
	}
	return true
}

func (a *reviewInventoryAPI) build(ctx context.Context, repository, revision string) ([]byte, string, error) {
	repository = strings.ToLower(strings.TrimSpace(repository))
	if !reviewRepository.MatchString(repository) || !reviewCommit.MatchString(revision) {
		return nil, "", errors.New("an explicit GitHub repository and immutable commit SHA are required")
	}
	rawPolicy, missing, err := a.content(ctx, repository, revision, ".github/workflows/cao.json")
	if err != nil || missing {
		if err != nil {
			return nil, "", err
		}
		return nil, "", errors.New("reviewed control policy is missing at the requested revision")
	}
	policy, err := decodeReviewJSON(rawPolicy)
	if err != nil {
		return nil, "", errors.New("reviewed control policy is not valid JSON")
	}
	root, ok := policy.(map[string]any)
	control, controlOK := root["control-plane"].(map[string]any)
	campaignPolicies, campaignsOK := control["campaigns"].(map[string]any)
	if !ok || !controlOK || !campaignsOK {
		return nil, "", errors.New("reviewed policy requires an explicit control-plane.campaigns mapping")
	}
	campaignIDs := make([]string, 0, len(campaignPolicies))
	if len(campaignPolicies) > 512 {
		return nil, "", collectnative.ErrCapacity
	}
	for slug, value := range campaignPolicies {
		if !reviewSlug.MatchString(slug) {
			return nil, "", errors.New("reviewed campaign policy has an invalid campaign identity")
		}
		if _, ok := value.(map[string]any); !ok {
			return nil, "", errors.New("reviewed campaign policy entries must be objects")
		}
		campaignIDs = append(campaignIDs, slug)
	}
	slices.Sort(campaignIDs)

	sources := map[string]model.Source{
		"campaigns":    {Source: "campaigns", Rows: []model.Row{}},
		"repositories": {Source: "repositories", Rows: []model.Row{}},
		"workflows":    {Source: "workflows", Rows: []model.Row{}},
		"configuration-policy": {Source: "configuration-policy", Rows: []model.Row{{
			"path": ".github/workflows/cao.json", "raw": string(rawPolicy), "document": policy,
			"diagnostics": []any{model.Row{
				"severity": "valid",
				"title":    "Policy and installed campaign declarations were source-verified",
			}},
		}}},
	}
	if len(campaignIDs) == 0 {
		for _, key := range []string{"workflows", "operations"} {
			entries, exists := control[key]
			if exists {
				mapping, ok := entries.(map[string]any)
				if !ok || len(mapping) != 0 {
					return nil, "", errors.New("bare hosted inventory requires no declared workflows or operations")
				}
			}
		}
	} else {
		installed, installedManifests, err := a.installedCampaigns(ctx, repository, revision)
		if err != nil {
			return nil, "", err
		}
		for _, slug := range campaignIDs {
			if !installedManifests[slug] {
				return nil, "", fmt.Errorf("campaign %s has no installed ownership manifest", slug)
			}
			var matches []installedCampaignPackage
			for _, record := range installed {
				if path.Base(record.name) == slug {
					matches = append(matches, record)
				}
			}
			if len(matches) != 1 {
				return nil, "", fmt.Errorf("campaign %s requires exactly one installed package record", slug)
			}
			parts := strings.SplitN(matches[0].name, "/", 3)
			sourceRepository := strings.Join(parts[:2], "/")
			if len(parts) != 3 {
				return nil, "", errors.New("installed campaign package must identify a source path")
			}
			declarationPath := path.Join(parts[2], "cao.json")
			rawDeclaration, missing, err := a.content(ctx, sourceRepository, matches[0].resolvedCommit, declarationPath)
			if err != nil || missing {
				if err != nil {
					return nil, "", err
				}
				return nil, "", fmt.Errorf("installed campaign %s has no pinned CAO manifest", slug)
			}
			var declaration reviewCampaignDeclaration
			decoder := json.NewDecoder(bytes.NewReader(rawDeclaration))
			decoder.DisallowUnknownFields()
			if err := decoder.Decode(&declaration); err != nil || declaration.Campaign != slug ||
				!reviewSlug.MatchString(declaration.Orchestrator) || len(declaration.Workers) == 0 ||
				len(declaration.Workers) > 32 || len(declaration.StandaloneWorkflows) > 64 {
				return nil, "", fmt.Errorf("installed campaign %s has an invalid CAO manifest", slug)
			}
			if err := decoder.Decode(new(any)); !errors.Is(err, io.EOF) {
				return nil, "", fmt.Errorf("installed campaign %s CAO manifest must contain one JSON object", slug)
			}
			policyCampaign := campaignPolicies[slug].(map[string]any)
			policyWorkers, ok := policyCampaign["workers"].(map[string]any)
			if !ok || len(policyWorkers) != len(declaration.Workers) {
				return nil, "", fmt.Errorf("campaign %s policy workers do not match its installed manifest", slug)
			}
			workflowOwners := map[string]reviewWorkflowRole{
				declaration.Orchestrator: {role: "orchestrator"},
			}
			for worker, workflow := range declaration.Workers {
				if !reviewSlug.MatchString(worker) || !reviewSlug.MatchString(workflow) {
					return nil, "", fmt.Errorf("campaign %s installed workflow identity is invalid", slug)
				}
				if _, exists := workflowOwners[workflow]; exists {
					return nil, "", fmt.Errorf("campaign %s declares a workflow more than once", slug)
				}
				workflowOwners[workflow] = reviewWorkflowRole{role: "worker", worker: worker}
				entry, ok := policyWorkers[worker].(map[string]any)
				if !ok || entry["workflow"] != workflow {
					return nil, "", fmt.Errorf("campaign %s policy workers do not match its installed manifest", slug)
				}
			}
			for _, workflow := range declaration.StandaloneWorkflows {
				if !reviewSlug.MatchString(workflow) {
					return nil, "", fmt.Errorf("campaign %s installed standalone workflow identity is invalid", slug)
				}
				if _, exists := workflowOwners[workflow]; exists {
					return nil, "", fmt.Errorf("campaign %s declares a workflow more than once", slug)
				}
				workflowOwners[workflow] = reviewWorkflowRole{role: "standalone"}
			}
			mode := "review"
			if rawMode, exists := policyCampaign["mode"]; exists {
				configured, ok := rawMode.(string)
				if !ok {
					return nil, "", fmt.Errorf("campaign %s has an invalid rollout mode", slug)
				}
				if configured != "review" && configured != "live" {
					return nil, "", fmt.Errorf("campaign %s has an invalid rollout mode", slug)
				}
				mode = configured
			}
			enabled := true
			if rawEnabled, exists := policyCampaign["enabled"]; exists {
				configured, ok := rawEnabled.(bool)
				if !ok {
					return nil, "", fmt.Errorf("campaign %s has an invalid enabled flag", slug)
				}
				enabled = configured
			}
			coordinate := matches[0].name
			version := matches[0].resolvedCommit[:12]
			campaignSource := sources["campaigns"]
			campaignSource.Rows = append(campaignSource.Rows, model.Row{
				"campaign": slug, "campaign-name": slug, "campaign-mode": mode, "campaign-enabled": enabled,
				"campaign-worker-count": len(declaration.Workers), "campaign-source": coordinate,
				"campaign-version": version, "campaign-current-version": "unknown", "campaign-update-state": "unknown",
			})
			sources["campaigns"] = campaignSource
			for _, workflow := range sortedReviewWorkflows(workflowOwners) {
				workflowPath := ".github/workflows/" + workflow + ".md"
				_, missing, err := a.content(ctx, repository, revision, workflowPath)
				if err != nil || missing {
					if err != nil {
						return nil, "", err
					}
					return nil, "", fmt.Errorf("campaign %s installed workflow %s is missing at the reviewed revision", slug, workflow)
				}
				workflowRole := workflowOwners[workflow]
				row := model.Row{
					"organization": strings.Split(repository, "/")[0], "repository": strings.Split(repository, "/")[1],
					"campaign": slug, "campaign-name": slug, "workflow": workflowPath, "workflow-name": workflow,
					"workflow-source-kind": "source-managed", "workflow-source": coordinate,
					"workflow-source-version": version, "workflow-role": workflowRole.role,
					"workflow-active": "unknown", "rollout-mode": mode,
				}
				if workflowRole.worker != "" {
					row["worker"] = workflowRole.worker
					if workerPolicy, ok := policyWorkers[workflowRole.worker].(map[string]any); ok {
						if workerPolicy["enabled"] == false || !enabled {
							row["admission-status"], row["admission-reason"] = "blocked", "campaign-or-worker-disabled"
						} else {
							row["admission-status"], row["admission-reason"] = "authorized", "authorized"
						}
					}
				} else if !enabled {
					row["admission-status"], row["admission-reason"] = "blocked", "campaign-disabled"
				} else {
					row["admission-status"], row["admission-reason"] = "authorized", "authorized"
				}
				workflowSource := sources["workflows"]
				workflowSource.Rows = append(workflowSource.Rows, row)
				sources["workflows"] = workflowSource
			}
		}
	}
	document := map[string]any{
		"version": 1, "sourceRepository": repository, "sourceSHA": revision,
		"policySHA": revision, "controlRepository": repository, "policyResolution": "available",
		"sources": sources,
	}
	content, err := json.Marshal(document)
	if err != nil || len(content)+1 > collectnative.InventoryMaxBytes {
		return nil, "", collectnative.ErrCapacity
	}
	content = append(content, '\n')
	digest := sha256.Sum256(content)
	sha := hex.EncodeToString(digest[:])
	snapshot, err := collectnative.NewInventorySnapshot(content, sha, collectnative.InventoryProvenance{
		SourceRepository: repository, SourceSHA: revision, PolicySHA: revision,
	})
	if err != nil {
		return nil, "", err
	}
	if err := snapshot.Validate(); err != nil {
		return nil, "", err
	}
	return content, sha, nil
}

func sortedReviewWorkflows(workflows map[string]reviewWorkflowRole) []string {
	names := make([]string, 0, len(workflows))
	for workflow := range workflows {
		names = append(names, workflow)
	}
	slices.Sort(names)
	return names
}

func decodeReviewJSON(content []byte) (any, error) {
	decoder := json.NewDecoder(bytes.NewReader(content))
	decoder.UseNumber()
	value, err := decodeReviewValue(decoder)
	if err != nil {
		return nil, err
	}
	if _, err := decoder.Token(); !errors.Is(err, io.EOF) {
		return nil, errors.New("trailing JSON content")
	}
	return value, nil
}

func decodeReviewValue(decoder *json.Decoder) (any, error) {
	token, err := decoder.Token()
	if err != nil {
		return nil, err
	}
	switch token {
	case json.Delim('{'):
		value := map[string]any{}
		for decoder.More() {
			keyToken, err := decoder.Token()
			if err != nil {
				return nil, err
			}
			key, ok := keyToken.(string)
			if !ok || key == "" {
				return nil, errors.New("invalid JSON object key")
			}
			if _, duplicate := value[key]; duplicate {
				return nil, errors.New("duplicate JSON object key")
			}
			item, err := decodeReviewValue(decoder)
			if err != nil {
				return nil, err
			}
			value[key] = item
		}
		if _, err := decoder.Token(); err != nil {
			return nil, err
		}
		return value, nil
	case json.Delim('['):
		var values []any
		for decoder.More() {
			item, err := decodeReviewValue(decoder)
			if err != nil {
				return nil, err
			}
			values = append(values, item)
		}
		if _, err := decoder.Token(); err != nil {
			return nil, err
		}
		return values, nil
	default:
		return token, nil
	}
}
