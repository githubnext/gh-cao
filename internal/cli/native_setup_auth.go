package cli

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"os"
	"regexp"
	"slices"
	"sort"
	"strconv"
	"strings"

	"github.com/spf13/cobra"
)

type nativeSetupAuthOptions struct {
	repo, policy, readClient, writeClient string
	readName, writeName, expires          string
	write                                 []string
	dryRun, force, noOpen, keep, replace  bool
}

type nativeSetupCredential struct {
	Role        string            `json:"role"`
	Label       string            `json:"-"`
	Variable    string            `json:"variable"`
	Secret      string            `json:"secret"`
	Permissions map[string]string `json:"permissions,omitempty"`
}

func nativeSetupWorkflowToken(cmd *cobra.Command, gh ghExecutor, repo string) error {
	if err := nativeSetupNote(cmd, "Checking Actions token defaults...\n"); err != nil {
		return err
	}
	for _, source := range []string{"variables", "organization-variables"} {
		if source == "organization-variables" {
			ownerType, err := nativeSetupGH(cmd, gh, "api", "repos/"+repo, "--jq", ".owner.type")
			if err != nil {
				return err
			}
			switch ownerType {
			case "User":
				return nil
			case "Organization":
			default:
				return errors.New("unable to verify the repository owner type for Actions authentication")
			}
		}
		out, err := nativeSetupGH(cmd, gh, "api", "repos/"+repo+"/actions/"+source+"?per_page=30",
			"--paginate", "--jq", `.variables[] | select(.name == "GH_AW_GITHUB_AUTH_MODE") | {value}`)
		if err != nil {
			return err
		}
		if out == "" {
			continue
		}
		var setting struct {
			Value *string `json:"value"`
		}
		if json.Unmarshal([]byte(out), &setting) != nil || setting.Value == nil {
			return errors.New("unable to verify the existing Actions authentication mode")
		}
		if *setting.Value == "" || *setting.Value == "workflow-token" {
			return nil
		}
		if err := nativeSetupNote(cmd, "Switching to built-in Actions token...\n"); err != nil {
			return err
		}
		_, err = nativeSetupGH(cmd, gh, "variable", "set", "GH_AW_GITHUB_AUTH_MODE", "--repo", repo, "--body", "workflow-token")
		return err
	}
	return nil
}

func nativeSetupCredentials(pat bool) []nativeSetupCredential {
	read := map[string]string{
		"actions": "read", "contents": "read", "issues": "read", "pull_requests": "read",
		"secret_scanning_alerts": "read", "security_events": "read", "statuses": "read", "vulnerability_alerts": "read",
	}

	if !pat {
		read["checks"], read["packages"] = "read", "read"
	}
	write := map[string]string{"actions": "write", "administration": "read", "contents": "write", "issues": "write", "pull_requests": "write"}
	return []nativeSetupCredential{
		{Role: "read", Label: "read-only", Variable: "GH_AW_GITHUB_READ_APP_ID", Secret: "GH_AW_GITHUB_READ_APP_PRIVATE_KEY", Permissions: read},
		{Role: "write", Label: "write-capable", Variable: "GH_AW_GITHUB_WRITE_APP_ID", Secret: "GH_AW_GITHUB_WRITE_APP_PRIVATE_KEY", Permissions: write},
	}
}

func nativeSetupSortedPermissions(permissions map[string]string) []string {
	keys := make([]string, 0, len(permissions))
	for permission := range permissions {
		keys = append(keys, permission)
	}
	sort.Strings(keys)
	return keys
}

func nativeSetupAuth(cmd *cobra.Command, gh ghExecutor) error {
	if cmd.Name() == "hosted-cli" {
		return nativeSetupHostedCLI(cmd, gh)
	}
	for _, name := range []string{"repo", "policy", "read-client-id", "write-client-id", "read-app-name", "write-app-name", "expires-in"} {
		if cmd.Flags().Lookup(name) != nil && cmd.Flags().Changed(name) && strings.TrimSpace(nativeSetupFlag(cmd, name)) == "" {
			return fmt.Errorf("--%s requires a value", name)
		}
	}
	write, _ := cmd.Flags().GetStringArray("write-repository")
	options := nativeSetupAuthOptions{
		repo: nativeSetupFlag(cmd, "repo"), policy: nativeSetupFlag(cmd, "policy"),
		readClient: nativeSetupFlag(cmd, "read-client-id"), writeClient: nativeSetupFlag(cmd, "write-client-id"),
		readName: nativeSetupFlag(cmd, "read-app-name"), writeName: nativeSetupFlag(cmd, "write-app-name"),
		expires: nativeSetupFlag(cmd, "expires-in"), write: write, dryRun: nativeSetupBool(cmd, "dry-run"),
		force: nativeSetupBool(cmd, "force"), noOpen: nativeSetupBool(cmd, "no-open"),
		keep: nativeSetupBool(cmd, "keep-existing"), replace: nativeSetupBool(cmd, "replace-existing"),
	}
	result, err := nativeSetupAuthenticate(cmd, gh, cmd.Name(), options, nil)
	if err != nil {
		return err
	}
	if cmd.Name() == "token" && !options.dryRun {
		repositories := result["repositories"].(map[string]map[string]string)
		owners := []string{}
		environments := []string{}
		for _, secret := range result["secrets"].([]map[string]any) {
			if secret["role"] == "read" {
				owners = append(owners, secret["owner"].(string))
			}
			if environment, _ := secret["environment"].(string); environment != "" && !slices.Contains(environments, environment) {
				environments = append(environments, environment)
			}
		}
		writeRepositories := make([]string, 0, len(repositories["write"]))
		for repo := range repositories["write"] {
			writeRepositories = append(writeRepositories, repo)
		}
		sort.Strings(writeRepositories)
		noun := "repositories"
		if len(repositories["read"]) == 1 {
			noun = "repository"
		}
		_, err := fmt.Fprintf(cmd.OutOrStdout(), "✓ Fine-grained PAT authentication configured for %s.\n  Read scope: %d %s across %s\n  Write scope: %s\n  Authentication mode: pat\n",
			options.repo, len(repositories["read"]), noun, strings.Join(nativeSetupUnique(owners, false), ", "), strings.Join(writeRepositories, ", "))
		if err != nil {
			return err
		}
		if len(environments) > 0 {
			sort.Strings(environments)
			if _, err := fmt.Fprintf(cmd.OutOrStdout(), "  Credential environments: %s\n", strings.Join(environments, ", ")); err != nil {
				return err
			}
		}
		_, err = fmt.Fprintf(cmd.OutOrStdout(), "\nExisting GitHub App credentials, if present, are inactive while PAT mode is selected.\nNext: review and publish policy changes, then run gh workflow run cao-validate.yml and a bounded review workflow before removing App credentials.\n")
		return err
	}
	return printJSON(cmd, result)
}

func nativeSetupServerURL() (string, error) {
	server := strings.TrimSpace(os.Getenv("GH_HOST"))
	if server == "" {
		server = strings.TrimSpace(os.Getenv("GITHUB_SERVER_URL"))
	}
	if server == "" {
		server = "github.com"
	}
	if !strings.Contains(server, "://") {
		server = "https://" + server
	}
	parsed, err := url.Parse(server)
	if err != nil || parsed.Host == "" || (parsed.Scheme != "https" && parsed.Scheme != "http") || parsed.User != nil {
		return "", errors.New("invalid GitHub server URL")
	}
	return parsed.Scheme + "://" + parsed.Host, nil
}

func nativeSetupAuthenticate(cmd *cobra.Command, gh ghExecutor, method string, options nativeSetupAuthOptions, intended map[string]any) (map[string]any, error) {
	if method != "github-app" && method != "enterprise-app" && method != "token" {
		return nil, errors.New("setup auth requires github-app, enterprise-app, or token")
	}
	if method == "github-app" {
		for _, value := range []*string{&options.repo, &options.policy, &options.readClient, &options.writeClient, &options.readName, &options.writeName} {
			*value = strings.TrimSpace(*value)
		}
		options.write = append([]string(nil), options.write...)
		for i := range options.write {
			options.write[i] = strings.TrimSpace(options.write[i])
		}
	}
	if options.repo == "" && method == "github-app" {
		var err error
		options.repo, err = nativeSetupGH(cmd, gh, "repo", "view", "--json", "nameWithOwner", "--jq", ".nameWithOwner")
		if err != nil {
			return nil, err
		}
	}
	if !repositoryPattern.MatchString(options.repo) {
		return nil, errors.New("--repo must be an exact OWNER/REPOSITORY")
	}
	for _, repo := range options.write {
		if !repositoryPattern.MatchString(repo) {
			return nil, errors.New("--write-repository must be an exact OWNER/REPOSITORY")
		}
	}
	if len(options.write) == 0 {
		options.write = []string{options.repo}
	}
	options.write = nativeSetupUnique(options.write, false)
	if options.policy == "" && method != "enterprise-app" {
		options.policy = policyPath
	}
	policy := intended
	if policy == nil && options.policy != "" {
		var err error
		policy, err = nativeSetupReadPolicy(options.policy)
		if err != nil {
			return nil, err
		}
		if method == "github-app" {
			if err := nativeValidatePolicy(policy); err != nil {
				return nil, err
			}
		}
	}
	read := []string{}
	scope := nativeSetupMap(nativeSetupMap(policy["control-plane"])["scope"])
	if value, exists := scope["allowed-repositories"]; exists {
		var ok bool
		read, ok = nativeSetupStrings(value)
		if !ok {
			return nil, errors.New("control-plane.scope.allowed-repositories must contain exact OWNER/REPOSITORY values")
		}
	}
	for _, repo := range read {
		if !repositoryPattern.MatchString(repo) {
			return nil, errors.New("control-plane.scope.allowed-repositories must contain exact OWNER/REPOSITORY values")
		}
	}
	read = nativeSetupUnique(append([]string{options.repo}, read...), false)
	switch method {
	case "github-app":
		return nativeSetupGitHubApps(cmd, gh, options, read)
	case "enterprise-app":
		if options.readClient == "" || options.writeClient == "" {
			return nil, errors.New("enterprise App setup requires --read-client-id and --write-client-id")
		}
		result := map[string]any{
			"command": "setup-auth", "profile": "enterprise-app", "repo": options.repo,
			"repositories": map[string]any{"read": read, "write": options.write},
		}
		if options.dryRun {
			credentials := []map[string]any{}
			for _, profile := range nativeSetupCredentials(false) {
				clientID := options.readClient
				if profile.Role == "write" {
					clientID = options.writeClient
				}
				credentials = append(credentials, map[string]any{"role": profile.Role, "clientId": clientID, "variable": profile.Variable, "secret": profile.Secret})
			}
			result["credentials"] = credentials
			return result, nil
		}
		if _, err := nativeSetupGH(cmd, gh, "auth", "status"); err != nil {
			return nil, err
		}
		for _, profile := range nativeSetupCredentials(false) {
			clientID := options.readClient
			if profile.Role == "write" {
				clientID = options.writeClient
			}
			if _, err := nativeSetupGH(cmd, gh, "variable", "set", profile.Variable, "--repo", options.repo, "--body", clientID); err != nil {
				return nil, err
			}
			if err := nativeSetupNote(cmd, "Enter the %s App private key only at gh's secure secret prompt.\n", profile.Label); err != nil {
				return nil, err
			}
			if _, err := nativeSetupExec(cmd, "gh", nil, "secret", "set", profile.Secret, "--repo", options.repo); err != nil {
				return nil, errors.New("enterprise App private-key setup failed")
			}
		}
		if _, err := nativeSetupGH(cmd, gh, "variable", "set", "GH_AW_GITHUB_AUTH_MODE", "--repo", options.repo, "--body", "app"); err != nil {
			return nil, err
		}
		return result, nil
	default:
		return nativeSetupTokens(cmd, gh, options, read)
	}
}

type nativeSetupOwnerGroup struct {
	Owner        string   `json:"owner"`
	Repositories []string `json:"repositories"`
}

func nativeSetupGroups(repos []string, control string, namesOnly bool) []nativeSetupOwnerGroup {
	groups := []nativeSetupOwnerGroup{}
	index := map[string]int{}
	for _, repo := range repos {
		parts := strings.SplitN(repo, "/", 2)
		key := strings.ToLower(parts[0])
		i, exists := index[key]
		if !exists {
			i = len(groups)
			index[key] = i
			groups = append(groups, nativeSetupOwnerGroup{Owner: parts[0], Repositories: []string{}})
		}
		name := repo
		if namesOnly {
			name = parts[1]
			for j, prior := range groups[i].Repositories {
				if strings.EqualFold(prior, name) {
					groups[i].Repositories[j] = name
					name = ""
					break
				}
			}
		}
		if name != "" {
			groups[i].Repositories = append(groups[i].Repositories, name)
		}
	}
	owner := strings.Split(control, "/")[0]
	for i := range groups {
		sort.Strings(groups[i].Repositories)
	}
	sort.SliceStable(groups, func(i, j int) bool {
		left, right := strings.EqualFold(groups[i].Owner, owner), strings.EqualFold(groups[j].Owner, owner)
		if left != right {
			return left
		}
		return groups[i].Owner < groups[j].Owner
	})
	return groups
}

func nativeSetupOpen(cmd *cobra.Command, gh ghExecutor, address string, noOpen bool) error {
	if !noOpen {
		if _, _, err := gh(cmd.Context(), "browse", address); err == nil {
			return nil
		}
	}
	return nativeSetupNote(cmd, "Open this URL to continue: %s\n", address)
}

func nativeSetupTokens(cmd *cobra.Command, gh ghExecutor, options nativeSetupAuthOptions, read []string) (map[string]any, error) {
	if options.keep && options.replace {
		return nil, errors.New("--keep-existing and --replace-existing cannot be used together")
	}
	if options.expires == "" {
		options.expires = "30"
	}
	days, err := strconv.Atoi(options.expires)
	if err != nil || days < 1 || days > 366 || strconv.Itoa(days) != options.expires {
		return nil, errors.New("--expires-in must be an integer from 1 through 366")
	}
	server, err := nativeSetupServerURL()
	if err != nil {
		return nil, err
	}
	type setup struct {
		nativeSetupCredential
		owner, secret, environment, address string
		repositories                        []string
	}
	setups := []setup{}
	secrets := []map[string]any{}
	maps := map[string]map[string]string{"read": {}, "write": {}}
	controlName := strings.Split(options.repo, "/")[1]
	controlName = regexp.MustCompile(`(?i)-token$`).ReplaceAllString(controlName, "")
	for _, profile := range nativeSetupCredentials(true) {
		repos := read
		if profile.Role == "write" {
			repos = options.write
		}
		for _, group := range nativeSetupGroups(repos, options.repo, false) {
			// Static secret names keep workflows from indexing the secrets context; a
			// per-owner environment scopes the target PAT for other owners.
			credentialEnvironment := nativeSetupCredentialEnvironment(group.Owner)
			secret, environment := "CAO_TARGET_"+strings.ToUpper(profile.Role)+"_PAT", credentialEnvironment
			if strings.EqualFold(group.Owner, strings.Split(options.repo, "/")[0]) {
				secret, environment = "CAO_CONTROL_"+strings.ToUpper(profile.Role)+"_PAT", ""
			}
			name := strings.ToUpper("CAO-" + group.Owner + "-" + controlName + "-PAT-" + profile.Role)
			if len(name) > 40 {
				name = name[:40]
			}
			params := url.Values{
				"name": {name}, "description": {"Central Agentic Ops " + profile.Role + " access for " + options.repo},
				"target_name": {group.Owner}, "expires_in": {options.expires},
			}
			for permission, level := range profile.Permissions {
				params.Set(permission, level)
			}
			setups = append(setups, setup{nativeSetupCredential: profile, owner: group.Owner, secret: secret, environment: environment, address: server + "/settings/personal-access-tokens/new?" + params.Encode(), repositories: group.Repositories})
			entry := map[string]any{"owner": group.Owner, "role": profile.Role, "secret": secret}
			if environment != "" {
				entry["environment"] = environment
			}
			secrets = append(secrets, entry)
			for _, repo := range group.Repositories {
				maps[profile.Role][repo] = credentialEnvironment
			}
		}
	}
	result := map[string]any{"command": "setup-auth", "profile": "fine-grained-token", "secrets": secrets, "repo": options.repo, "repositories": maps}
	if options.dryRun {
		return result, nil
	}
	if _, err := nativeSetupGH(cmd, gh, "auth", "status"); err != nil {
		return nil, err
	}
	environments := []string{}
	for _, setup := range setups {
		if setup.environment != "" && !slices.Contains(environments, setup.environment) {
			environments = append(environments, setup.environment)
		}
	}
	// Inspect before mutating so a denied capability leaves repository state unchanged.
	missing := map[string]bool{}
	for _, environment := range environments {
		if _, err := nativeSetupGH(cmd, gh, "api", "repos/"+options.repo+"/environments/"+environment); err != nil {
			missing[environment] = true
		}
	}
	// Repository secrets are always inspected: a repository-level target secret
	// would reach jobs that select no credential environment.
	existing := map[string]bool{}
	for _, environment := range append([]string{""}, environments...) {
		if missing[environment] || (environment != "" && options.replace) {
			continue
		}
		args := []string{"secret", "list", "--repo", options.repo, "--json", "name"}
		if environment != "" {
			args = []string{"secret", "list", "--env", environment, "--repo", options.repo, "--json", "name"}
		}
		var entries []struct{ Name string }
		if err := nativeSetupJSON(cmd, gh, &entries, args...); err != nil {
			return nil, err
		}
		if entries == nil {
			return nil, errors.New("existing token lookup returned invalid secret data")
		}
		for _, entry := range entries {
			existing[environment+"/"+entry.Name] = true
		}
	}
	legacy := []string{}
	for key := range existing {
		name, repositoryLevel := strings.CutPrefix(key, "/")
		if !repositoryLevel {
			continue
		}
		if name == "CAO_TARGET_READ_PAT" || name == "CAO_TARGET_WRITE_PAT" {
			return nil, fmt.Errorf("repository secret %s must not exist: jobs without a credential environment would receive it; delete it with gh secret delete %s --repo %s, then rerun setup", name, name, options.repo)
		}
		if nativeSetupLegacyTokenSecret.MatchString(name) {
			legacy = append(legacy, name)
		}
	}
	sort.Strings(legacy)
	if len(legacy) > 0 {
		result["legacySecrets"] = legacy
	}
	if options.replace {
		existing = map[string]bool{}
	}
	for _, setup := range setups {
		keep := options.keep
		scope := "repository secret " + setup.secret
		if setup.environment != "" {
			scope = "environment " + setup.environment + " secret " + setup.secret
		}
		found := existing[setup.environment+"/"+setup.secret]
		if found && !keep {
			prompt := nativeSetupGetPrompt(cmd)
			if prompt == nil {
				return nil, fmt.Errorf("%s already exists; rerun with --keep-existing or --replace-existing in a non-interactive environment", scope)
			}
			keep, err = prompt.Confirm(strings.ToUpper(scope[:1])+scope[1:]+" already exists. Keep it?", true)
			if err != nil {
				return nil, err
			}
		}
		if found && keep {
			if err := nativeSetupNote(cmd, "Skipping existing %s.\n", scope); err != nil {
				return nil, err
			}
			continue
		}
		if err := nativeSetupNote(cmd, "Create the %s fine-grained PAT for %s:\n- expiration: %d days\n- repository access: Only select repositories\n", setup.Role, setup.owner, days); err != nil {
			return nil, err
		}
		for _, repo := range setup.repositories {
			if err := nativeSetupNote(cmd, "  - %s\n", repo); err != nil {
				return nil, err
			}
		}
		if err := nativeSetupNote(cmd, "- repository permissions:\n"); err != nil {
			return nil, err
		}
		keys := []string{}
		for permission := range setup.Permissions {
			keys = append(keys, permission)
		}
		sort.Strings(keys)
		for _, permission := range keys {
			if err := nativeSetupNote(cmd, "  - %s: %s\n", permission, setup.Permissions[permission]); err != nil {
				return nil, err
			}
		}
		if err := nativeSetupOpen(cmd, gh, setup.address, options.noOpen); err != nil {
			return nil, err
		}
		if err := nativeSetupNote(cmd, "Generate the token, then paste it only into the secure prompt for %s.\n", scope); err != nil {
			return nil, err
		}
		if missing[setup.environment] {
			if _, err := nativeSetupGH(cmd, gh, "api", "--method", "PUT", "repos/"+options.repo+"/environments/"+setup.environment); err != nil {
				return nil, fmt.Errorf("credential environment %s setup failed", setup.environment)
			}
			missing[setup.environment] = false
		}
		args := []string{"secret", "set", setup.secret, "--repo", options.repo}
		if setup.environment != "" {
			args = []string{"secret", "set", setup.secret, "--env", setup.environment, "--repo", options.repo}
		}
		if _, err := nativeSetupExec(cmd, "gh", nil, args...); err != nil {
			return nil, fmt.Errorf("%s fine-grained token setup failed", setup.Role)
		}
	}
	for _, role := range []string{"read", "write"} {
		body, _ := json.Marshal(maps[role])
		if _, err := nativeSetupGH(cmd, gh, "variable", "set", "GH_AW_GITHUB_"+strings.ToUpper(role)+"_PAT_REPOSITORIES", "--repo", options.repo, "--body", string(body)); err != nil {
			return nil, err
		}
	}
	if _, err := nativeSetupGH(cmd, gh, "variable", "set", "GH_AW_GITHUB_AUTH_MODE", "--repo", options.repo, "--body", "pat"); err != nil {
		return nil, err
	}
	if len(environments) > 0 {
		if err := nativeSetupNote(cmd, "Keep CAO_TARGET_* secrets only in %s, without required reviewers, wait timers, or custom deployment protection rules.\n", strings.Join(environments, ", ")); err != nil {
			return nil, err
		}
	}
	if len(legacy) > 0 {
		if err := nativeSetupNote(cmd, "Workflows no longer read these earlier token secrets. After validation, delete them:\n"); err != nil {
			return nil, err
		}
		for _, name := range legacy {
			if err := nativeSetupNote(cmd, "  gh secret delete %s --repo %s\n", name, options.repo); err != nil {
				return nil, err
			}
		}
	}
	return result, nil
}

// nativeSetupLegacyTokenSecret matches owner-scoped secrets from earlier token
// setups, which workflows no longer reference.
var nativeSetupLegacyTokenSecret = regexp.MustCompile(`^GH_AW_GITHUB_(READ|WRITE)_PAT_[A-Z0-9_]+$`)

// nativeSetupCredentialEnvironment names the GitHub Environment that holds an
// owner's target PATs; the PAT repository maps store this name.
func nativeSetupCredentialEnvironment(owner string) string {
	return "CAO_PAT_" + strings.ReplaceAll(strings.ToUpper(owner), "-", "_")
}
