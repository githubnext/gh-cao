package topology

import (
	"encoding/json"
	"fmt"
	"slices"
	"strings"
)

func deploymentParameters(input Requirements, definitions map[string]ParameterDefinition, secretNames []string) (map[string]Parameter, map[string]any, error) {
	parameters := map[string]Parameter{}
	defaults := map[string]any{}
	for name, definition := range definitions {
		if definition.DefaultValue != nil {
			var value any
			if err := json.Unmarshal(definition.DefaultValue, &value); err != nil {
				return nil, nil, err
			}
			defaults[name] = value
		}
	}
	for name, value := range input.Azure.Parameters {
		definition, exists := definitions[name]
		if slices.Contains(secretNames, name) || exists && strings.HasPrefix(strings.ToLower(definition.Type), "secure") {
			return nil, nil, fmt.Errorf("SEC-VAULT-002: %s must use a vault reference, not a literal parameter", name)
		}
		if !exists {
			return nil, nil, fmt.Errorf("unknown or secret Azure parameter: %s", name)
		}
		if err := validateParameter(name, value, definition); err != nil {
			return nil, nil, err
		}
		parameters[name] = Parameter{Value: value}
	}
	return parameters, defaults, nil
}

// GitHub.com usernames are at most 39 characters; managed accounts append a
// shortcode of at least three alphanumeric characters within the same limit.
const (
	githubUsernamePattern  = `^[A-Za-z0-9](?:[A-Za-z0-9]|-[A-Za-z0-9])*$`
	githubShortcodePattern = `^[A-Za-z0-9]{3,}$`
	githubLoginMaxLength   = 39
)

func validGitHubOrganizationLogin(login string) bool {
	return len(login) <= githubLoginMaxLength && match(githubUsernamePattern, login)
}

func validGitHubUserLogin(login string) bool {
	if len(login) > githubLoginMaxLength {
		return false
	}
	if match(githubUsernamePattern, login) {
		return true
	}
	username, shortcode, hasShortcode := strings.Cut(login, "_")
	return hasShortcode && match(githubUsernamePattern, username) && match(githubShortcodePattern, shortcode)
}

func validateHostedParameters(input Requirements, value func(string) any) error {
	if !nonempty(value("githubClientId")) {
		return fmt.Errorf("hosted OAuth requires githubClientId")
	}
	authorized := false
	for _, field := range []string{"githubAllowedOrganizations", "githubAllowedTeams", "githubAllowedUsers", "githubAdminUsers"} {
		users, ok := list(value(field))
		if !ok || slices.ContainsFunc(users, func(user string) bool { return strings.TrimSpace(user) == "" }) {
			return fmt.Errorf("%s must contain nonempty strings", field)
		}
		var validLogin func(string) bool
		switch field {
		case "githubAllowedOrganizations":
			validLogin = validGitHubOrganizationLogin
		case "githubAllowedUsers", "githubAdminUsers":
			validLogin = validGitHubUserLogin
		}
		if validLogin != nil {
			for index, login := range users {
				if !validLogin(login) {
					return fmt.Errorf("%s[%d] must be a valid GitHub login", field, index)
				}
			}
		}
		if field == "githubAdminUsers" && len(users) == 0 {
			return fmt.Errorf("hosted service requires githubAdminUsers")
		}
		if field != "githubAdminUsers" && len(users) > 0 {
			authorized = true
		}
	}
	if !authorized {
		return fmt.Errorf("hosted OAuth requires at least one allowed organization, team or user")
	}
	if _, exists := input.Azure.Parameters["postgresRunRetentionDays"]; !exists {
		return fmt.Errorf("explicit postgresRunRetentionDays is required")
	}
	return nil
}

func validateVaultReferences(input Requirements, required []string) error {
	if !isVaultResourceID(input.Azure.SecretVaultID) {
		return fmt.Errorf("SEC-VAULT-001: secrets require an explicit Azure Key Vault resource ID")
	}
	for _, name := range required {
		if !match(`^[a-zA-Z0-9-]{1,127}$`, input.Azure.Secrets[name]) {
			return fmt.Errorf("SEC-VAULT-001: missing or invalid Key Vault reference for %s", name)
		}
	}
	passwords := map[string]bool{}
	for _, role := range []string{"postgresAdministratorPassword", "postgresOwnerPassword", "postgresRuntimePassword"} {
		name := input.Azure.Secrets[role]
		if passwords[name] {
			return fmt.Errorf("SEC-VAULT-001: PostgreSQL roles require distinct vault secret references")
		}
		passwords[name] = true
		if !match(`^[a-fA-F0-9]{32}$`, input.Azure.SecretVersions[role]) {
			return fmt.Errorf("SEC-VAULT-001: %s requires a pinned Key Vault secret version", role)
		}
	}
	for name := range input.Azure.SecretVersions {
		switch name {
		case "postgresAdministratorPassword", "postgresOwnerPassword", "postgresRuntimePassword":
		default:
			return fmt.Errorf("unsupported Key Vault secret version field: %s", name)
		}
	}
	return nil
}
