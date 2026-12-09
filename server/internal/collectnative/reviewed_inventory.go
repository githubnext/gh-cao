package collectnative

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"path"
	"regexp"
	"sort"
	"strings"

	"github.com/githubnext/gh-cao/server/internal/model"
)

var inventoryCampaignID = regexp.MustCompile(`^[a-z0-9][a-z0-9-]{0,62}$`)
var inventoryCampaignSource = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9-]*/[A-Za-z0-9._-]+(?:/[A-Za-z0-9._/-]+)?(?:@[A-Za-z0-9._/-]+)?$`)

type ReviewedWorkflow struct {
	Path     string
	Name     string
	Compiled bool
}

type ReviewedCampaign struct {
	Name        string
	Description string
	Source      string
	Revision    string
	MinVersion  string
	ReadmePath  string
	Workflows   []ReviewedWorkflow
}

// BuildReviewedInventory creates the source-bound inventory snapshot consumed
// by the Go collector. Campaign membership comes from the control repository's
// policy and its installed campaign records, never from target repositories.
func BuildReviewedInventory(rawPolicy []byte, repository, revision string, installed map[string]ReviewedCampaign) ([]byte, error) {
	repository = strings.ToLower(strings.TrimSpace(repository))
	provenance := InventoryProvenance{SourceRepository: repository, SourceSHA: strings.ToLower(revision), PolicySHA: strings.ToLower(revision)}
	if err := provenance.Validate(); err != nil {
		return nil, err
	}
	if len(rawPolicy) == 0 || len(rawPolicy) > InventoryMaxBytes {
		return nil, ErrCapacity
	}
	decoded, err := DecodeUniqueJSON(rawPolicy)
	if err != nil {
		return nil, fmt.Errorf("invalid reviewed control policy: %w", err)
	}
	document, ok := decoded.(map[string]any)
	if !ok || document["version"] != json.Number("1") {
		return nil, errors.New("reviewed control policy requires version 1")
	}
	control, ok := document["control-plane"].(map[string]any)
	if !ok {
		return nil, errors.New("reviewed control policy requires control-plane")
	}
	policies, ok := control["campaigns"].(map[string]any)
	if !ok {
		return nil, errors.New("reviewed control policy requires an explicit campaigns map")
	}
	defaults := map[string]any{}
	if value, exists := control["defaults"]; exists {
		var ok bool
		defaults, ok = value.(map[string]any)
		if !ok {
			return nil, errors.New("reviewed control policy defaults must be an object")
		}
	}
	for _, field := range []string{"workflows", "operations"} {
		if entries, exists := control[field]; exists {
			values, ok := entries.(map[string]any)
			if !ok || len(values) != 0 {
				return nil, fmt.Errorf("reviewed inventory does not include standalone %s", field)
			}
		}
	}
	campaignIDs := make([]string, 0, len(policies))
	for id := range policies {
		campaignIDs = append(campaignIDs, id)
	}
	sort.Strings(campaignIDs)

	campaignRows := make([]model.Row, 0, len(campaignIDs))
	workflowRows := []model.Row{}
	for _, id := range campaignIDs {
		if !inventoryCampaignID.MatchString(id) {
			return nil, fmt.Errorf("invalid campaign identifier %q", id)
		}
		policy, ok := policies[id].(map[string]any)
		if !ok {
			return nil, fmt.Errorf("campaign policy %q must be an object", id)
		}
		campaign, exists := installed[id]
		if !exists {
			return nil, fmt.Errorf("campaign %q is declared but has no installed campaign record", id)
		}
		source := strings.TrimSpace(campaign.Source)
		sourcePackage, _, _ := strings.Cut(source, "@")
		if !inventorySHA.MatchString(strings.ToLower(campaign.Revision)) ||
			!inventoryCampaignSource.MatchString(source) || path.Base(sourcePackage) != id {
			return nil, fmt.Errorf("campaign %q has invalid source provenance", id)
		}
		name := strings.TrimSpace(campaign.Name)
		if name == "" {
			name = id
		}
		defaultMode, err := policyString(defaults, "mode", "review")
		if err != nil {
			return nil, fmt.Errorf("reviewed control policy defaults: %w", err)
		}
		mode, err := policyString(policy, "mode", defaultMode)
		if err != nil || mode != "review" && mode != "live" {
			return nil, fmt.Errorf("campaign %q requires review or live mode", id)
		}
		enabled, err := policyBool(policy, "enabled", true)
		if err != nil {
			return nil, fmt.Errorf("campaign %q: %w", id, err)
		}
		workers, err := campaignWorkers(policy)
		if err != nil {
			return nil, fmt.Errorf("campaign %q: %w", id, err)
		}
		paths := map[string]ReviewedWorkflow{}
		for _, workflow := range campaign.Workflows {
			key := inventoryPath(workflow.Path)
			if key == "" || path.Base(key) == "" || paths[key].Path != "" {
				return nil, fmt.Errorf("campaign %q has an invalid or duplicate workflow path", id)
			}
			workflow.Path = key
			workflow.Name = strings.TrimSpace(workflow.Name)
			if workflow.Name == "" {
				workflow.Name = strings.TrimSuffix(path.Base(key), ".md")
			}
			paths[key] = workflow
		}
		if len(paths) != len(workers)+1 {
			return nil, fmt.Errorf("campaign %q must have one orchestrator and every declared worker workflow", id)
		}
		workerPaths := map[string]string{}
		for _, slug := range workers {
			key := inventoryPath(".github/workflows/" + slug + ".md")
			if _, exists := paths[key]; !exists {
				return nil, fmt.Errorf("campaign %q is missing worker workflow %q", id, slug)
			}
			workerPaths[key] = slug
		}
		orchestrators := 0
		for workflowPath := range paths {
			if _, worker := workerPaths[workflowPath]; !worker {
				orchestrators++
			}
		}
		if orchestrators != 1 {
			return nil, fmt.Errorf("campaign %q must have exactly one installed orchestrator workflow", id)
		}
		warnings := 0
		for _, workflow := range paths {
			if !workflow.Compiled {
				warnings++
			}
		}
		if !strings.Contains(source, "@") {
			source += "@" + strings.ToLower(campaign.Revision)
		}
		sourceVersion := strings.ToLower(campaign.Revision)
		campaignRow := model.Row{
			"campaign": id, "campaign-name": name, "campaign-description": strings.TrimSpace(campaign.Description),
			"campaign-icon": policy["icon"], "campaign-mode": mode, "campaign-enabled": enabled,
			"campaign-worker-count": len(workers), "campaign-inventory-warnings": warnings,
			"campaign-min-version": strings.TrimSpace(campaign.MinVersion),
			"campaign-source":      source, "campaign-version": shortInventoryRevision(sourceVersion),
			"campaign-current-version": "unknown", "campaign-update-state": "unknown",
		}
		if campaignRow["campaign-icon"] == nil || campaignRow["campaign-icon"] == "" {
			campaignRow["campaign-icon"] = "goal"
		}
		if campaign.ReadmePath != "" {
			campaignRow["campaign-readme-path"] = campaign.ReadmePath
		}
		for _, field := range []string{"max-repositories", "rollout-percent", "monthly-ai-credit-budget"} {
			value, ok := policy[field]
			if !ok {
				value, ok = defaults[field]
			}
			if ok {
				campaignRow[map[string]string{"max-repositories": "campaign-max-repositories",
					"rollout-percent":          "campaign-rollout-percent",
					"monthly-ai-credit-budget": "campaign-monthly-ai-credit-budget"}[field]] = value
			}
		}
		campaignRows = append(campaignRows, campaignRow)

		workflowPaths := make([]string, 0, len(paths))
		for workflowPath := range paths {
			workflowPaths = append(workflowPaths, workflowPath)
		}
		sort.Strings(workflowPaths)
		for _, workflowPath := range workflowPaths {
			workflow := paths[workflowPath]
			role, admission, reason := "orchestrator", "authorized", "authorized"
			if slug, worker := workerPaths[workflowPath]; worker {
				role = "worker"
				workerEnabled, err := campaignWorkerEnabled(policy, slug)
				if err != nil {
					return nil, fmt.Errorf("campaign %q: %w", id, err)
				}
				if !workerEnabled {
					admission, reason = "blocked", "worker-disabled"
				}
			}
			if !enabled {
				admission, reason = "blocked", "campaign-disabled"
			}
			workflowRows = append(workflowRows, model.Row{
				"organization": strings.SplitN(repository, "/", 2)[0],
				"repository":   strings.SplitN(repository, "/", 2)[1],
				"campaign":     id, "campaign-name": name, "campaign-icon": campaignRow["campaign-icon"],
				"workflow": workflowPath, "workflow-name": workflow.Name, "workflow-role": role,
				"workflow-source-kind": "source-managed", "workflow-source": source,
				"workflow-source-version":         shortInventoryRevision(sourceVersion),
				"workflow-source-current-version": "unknown", "workflow-source-update-state": "unknown",
				"workflow-active": "unknown", "inventory-ready": workflow.Compiled,
				"admission-status": admission, "admission-reason": reason, "rollout-mode": mode,
				"gh-aw-version": "unknown", "gh-aw-current-version": "unknown", "gh-aw-update-state": "unknown",
			})
		}
	}
	if len(campaignRows) == 0 && len(workflowRows) != 0 {
		return nil, errors.New("bare inventory cannot include source workflows")
	}

	owner, name, _ := strings.Cut(repository, "/")
	sources := map[string]model.Source{
		"campaigns": {Source: "campaigns", Rows: campaignRows},
		"repositories": {Source: "repositories", Rows: []model.Row{{
			"organization": owner, "repository": name, "repository-name": name,
		}}},
		"workflows": {Source: "workflows", Rows: workflowRows},
		"configuration-policy": {Source: "configuration-policy", Rows: []model.Row{{
			"path": ".github/workflows/cao.json", "raw": string(rawPolicy), "document": document,
			"diagnostics": []any{model.Row{
				"severity": "valid", "title": "Policy JSON parsed for inventory",
				"detail": "Runtime policy resolution remains authoritative.",
			}},
		}}},
	}
	content, err := json.Marshal(struct {
		Version int `json:"version"`
		InventoryProvenance
		ControlRepository string                  `json:"controlRepository"`
		PolicyResolution  string                  `json:"policyResolution"`
		Sources           map[string]model.Source `json:"sources"`
	}{Version: 1, InventoryProvenance: provenance, ControlRepository: repository,
		PolicyResolution: "available", Sources: sources})
	if err != nil {
		return nil, err
	}
	content = append(content, '\n')
	sum := sha256.Sum256(content)
	snapshot, err := NewInventorySnapshot(content, hex.EncodeToString(sum[:]), provenance)
	if err != nil {
		return nil, err
	}
	if err := snapshot.Validate(); err != nil {
		return nil, err
	}
	return content, nil
}

func campaignWorkers(policy map[string]any) ([]string, error) {
	value, exists := policy["workers"]
	if !exists {
		return nil, nil
	}
	workers, ok := value.(map[string]any)
	if !ok {
		return nil, errors.New("workers must be an object")
	}
	seen := map[string]bool{}
	workflowNames := make([]string, 0, len(workers))
	for _, key := range sortedKeys(workers) {
		worker, ok := workers[key].(map[string]any)
		if !ok {
			return nil, fmt.Errorf("worker %q must be an object", key)
		}
		slug, ok := worker["workflow"].(string)
		slug = strings.TrimSpace(slug)
		if !ok || !inventoryCampaignID.MatchString(slug) || seen[slug] {
			return nil, fmt.Errorf("worker %q requires a unique workflow slug", key)
		}
		seen[slug] = true
		workflowNames = append(workflowNames, slug)
	}
	return workflowNames, nil
}

func campaignWorkerEnabled(policy map[string]any, workflow string) (bool, error) {
	workers, _ := policy["workers"].(map[string]any)
	for _, value := range workers {
		entry, _ := value.(map[string]any)
		if entry["workflow"] != workflow {
			continue
		}
		return policyBool(entry, "enabled", true)
	}
	return false, errors.New("declared worker policy is missing")
}

func policyString(policy map[string]any, name, fallback string) (string, error) {
	value, exists := policy[name]
	if !exists {
		return fallback, nil
	}
	text, ok := value.(string)
	if !ok {
		return "", fmt.Errorf("%s must be a string", name)
	}
	return strings.TrimSpace(text), nil
}

func policyBool(policy map[string]any, name string, fallback bool) (bool, error) {
	value, exists := policy[name]
	if !exists {
		return fallback, nil
	}
	enabled, ok := value.(bool)
	if !ok {
		return false, fmt.Errorf("%s must be a boolean", name)
	}
	return enabled, nil
}

func DecodeUniqueJSON(content []byte) (any, error) {
	decoder := json.NewDecoder(bytes.NewReader(content))
	decoder.UseNumber()
	var read func() (any, error)
	read = func() (any, error) {
		token, err := decoder.Token()
		if err != nil {
			return nil, err
		}
		switch token {
		case json.Delim('{'):
			value := map[string]any{}
			for decoder.More() {
				key, err := decoder.Token()
				if err != nil {
					return nil, err
				}
				name, ok := key.(string)
				if !ok {
					return nil, errors.New("JSON object key must be a string")
				}
				if _, exists := value[name]; exists {
					return nil, fmt.Errorf("duplicate JSON key %q", name)
				}
				value[name], err = read()
				if err != nil {
					return nil, err
				}
			}
			if _, err := decoder.Token(); err != nil {
				return nil, err
			}
			return value, nil
		case json.Delim('['):
			value := []any{}
			for decoder.More() {
				item, err := read()
				if err != nil {
					return nil, err
				}
				value = append(value, item)
			}
			if _, err := decoder.Token(); err != nil {
				return nil, err
			}
			return value, nil
		default:
			if _, ok := token.(json.Delim); ok {
				return nil, errors.New("unexpected JSON delimiter")
			}
			return token, nil
		}
	}
	value, err := read()
	if err != nil {
		return nil, err
	}
	if _, err := decoder.Token(); !errors.Is(err, io.EOF) {
		return nil, errors.New("expected one JSON document")
	}
	return value, nil
}

func sortedKeys(value map[string]any) []string {
	keys := make([]string, 0, len(value))
	for key := range value {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	return keys
}

func shortInventoryRevision(revision string) string {
	if inventorySHA.MatchString(strings.ToLower(revision)) {
		return strings.ToLower(revision)[:12]
	}
	return "unknown"
}
