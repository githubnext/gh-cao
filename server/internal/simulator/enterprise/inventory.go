package enterprise

import "fmt"

// InventoryInput returns the raw inventory observation for one fleet member.
// Callers pass it through production inventory normalization; package
// manifests are returned as source text for the production manifest parser.
func InventoryInput(index float64, generatedAt string) (map[string]any, error) {
	repository, err := Repository(index)
	if err != nil {
		return nil, err
	}
	coordinate := int(index)
	live := coordinate%3 != 0
	mode := "review"
	version, ghAwVersion := previousRevision, "1.2.1"
	if live {
		mode, version, ghAwVersion = "live", revision, "1.2.2"
	}
	visibility := "internal"
	if coordinate%2 != 0 {
		visibility = "private"
	}
	standaloneDocumentation := coordinate%3 == 2
	campaignPolicy := map[string]any{}
	for _, item := range campaigns {
		workers := map[string]any{}
		for _, definition := range workflows {
			if definition.Campaign == item.ID && definition.Role == "worker" {
				workers[definition.ID] = map[string]any{"worker": definition.ID, "enabled": true, "max_mode": "live"}
			}
		}
		campaignPolicy[item.ID] = map[string]any{
			"enabled": true, "mode": mode, "icon": item.Icon,
			"max-repositories": 12, "rollout-percent": 100, "monthly-ai-credit-budget": 5000,
			"target_policies": map[string]any{repository: map[string]any{"mode": mode}},
			"worker_policies": workers,
		}
	}
	policy := func() map[string]any {
		return map[string]any{"scope": map[string]any{"allowed-repositories": []string{repository}}, "campaigns": campaignPolicy}
	}
	bundles := []any{}
	for _, item := range campaigns {
		var members []workflow
		for _, definition := range workflows {
			if definition.Campaign == item.ID && (!standaloneDocumentation || definition.ID != "documentation") {
				members = append(members, definition)
			}
		}
		if len(members) == 0 {
			continue
		}
		workers := []any{}
		for _, definition := range members[1:] {
			workers = append(workers, map[string]any{
				"id": definition.ID, "sourcePath": ".github/workflows/" + definition.ID + ".md", "compiled": true, "maxAiCredits": 50,
			})
		}
		bundles = append(bundles, map[string]any{
			"id": item.ID, "name": item.Name, "description": item.Description, "icon": item.Icon,
			"workflow": ".github/workflows/" + members[0].ID + ".md",
			"source":   fmt.Sprintf("%s/%s@%s", catalog, item.ID, revision), "version": version,
			"minVersion": "1.2.2", "compiled": true, "maxAiCredits": 25, "missingWorkers": []any{},
			"readmePath": item.ID + "/README.md",
			"readme":     fmt.Sprintf("# %s\n\n%s\n\nGenerated demonstration only; no live execution.", item.Name, item.Description),
			"workers":    workers,
		})
	}
	manifests := []any{}
	for _, item := range campaigns {
		var entry string
		for _, definition := range workflows {
			if definition.Campaign == item.ID {
				entry = definition.ID
				break
			}
		}
		manifests = append(manifests, map[string]any{
			"text": fmt.Sprintf("name: %s\ndescription: %s\nicon: %s\nversion: 2.0.0\nincludes:\n  - .github/workflows/%s.md\n",
				item.Name, item.Description, item.Icon, entry),
			"options": map[string]any{
				"repository": catalog, "registryId": "enterprise-demo", "registryName": "Synthetic enterprise catalog",
				"precedence": 1, "ref": "v2.0.0", "resolvedCommit": revision, "path": item.ID + "/aw.yml",
				"readme": fmt.Sprintf("# %s\n\n%s", item.Name, item.Description), "readmePath": item.ID + "/README.md",
				"repositoryCounts": map[string]any{"stars": 128, "forks": 24},
			},
		})
	}
	installed := []any{}
	for _, definition := range workflowsFor(repository) {
		role := definition.Role
		if standaloneDocumentation && definition.ID == "documentation" {
			role = "standalone"
		}
		installed = append(installed, map[string]any{
			"id": definition.ID, "name": definition.Name, "campaign": definition.Campaign, "role": role,
			"goal": definition.Goal, "metric": definition.Metric,
			"sourcePath": ".github/workflows/" + definition.ID + ".md", "compiled": true,
			"ghAwVersion": ghAwVersion, "maxAiCredits": 50,
			"source":  fmt.Sprintf("%s/.github/workflows/%s.md@%s", catalog, definition.ID, revision),
			"version": revision,
		})
	}
	controlSettings := policy()
	controlSettings["allowed_repositories"] = []string{repository}
	controlSettings["policy_document"] = map[string]any{"version": 1, "control-plane": policy()}
	controlSettings["policy_source"] = ".github/workflows/cao.json"
	controlSettings["policy_resolution"] = map[string]any{"status": "available"}
	return map[string]any{
		"repository": repository, "generatedAt": generatedAt,
		"discoveredRepositories":   []any{map[string]any{"full_name": repository, "visibility": visibility}},
		"inventory":                map[string]any{"workflows": installed, "bundles": bundles},
		"controlSettings":          controlSettings,
		"latestGhAwVersion":        "1.2.2",
		"latestCampaignResolution": map[string]any{"commits": map[string]any{catalog: revision}},
		"marketplace": map[string]any{
			"packageManifests": manifests,
			"diagnostics": []any{map[string]any{
				"id": "enterprise-demo", "name": "Synthetic enterprise catalog", "repository": catalog,
				"status": "available", "packages": len(manifests), "observed-at": generatedAt,
			}},
		},
	}, nil
}

// Memory returns each campaign's synthetic observation memory file.
func Memory(now float64) []map[string]any {
	generatedAt := isoTime(now)
	records := []map[string]string{
		{"repository": repositoryName(0), "observation": "Synthetic dependency upgrade accepted", "nextReview": generatedAt, "status": "verified"},
		{"repository": repositoryName(4), "observation": "Synthetic review retained for approval", "nextReview": generatedAt, "status": "review"},
	}
	content := ""
	for _, record := range records {
		content += fmt.Sprintf(`{"repository":%q,"observation":%q,"nextReview":%q,"status":%q}`+"\n",
			record["repository"], record["observation"], record["nextReview"], record["status"])
	}
	files := make([]map[string]any, 0, len(campaigns))
	for _, item := range campaigns {
		sum := digest(content)
		files = append(files, map[string]any{"campaign": item.ID, "path": "observations.jsonl", "content": content, "sha256": sum, "oid": sum[:40]})
	}
	return files
}
