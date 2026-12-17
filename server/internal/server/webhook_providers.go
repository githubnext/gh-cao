package server

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"regexp"
	"strings"

	"github.com/githubnext/gh-cao/server/internal/githubwebhook"
)

// WebhookProvider is a GitHub-compatible signer, not a collection credential.
type WebhookProvider struct {
	ID     string
	Secret string `json:"-"`
}

// Bound the work needed to authenticate an untrusted 10 MiB request.
const maxWebhookProviders = 8

var webhookProviderID = regexp.MustCompile(`^[a-z][a-z0-9-]{0,31}$`)

type webhookProviders []WebhookProvider

// ApplyWebhookEnvironment resolves the same signing configuration for hosted
// and local receivers. Secret bytes must not be trimmed or normalized.
func (c *Config) ApplyWebhookEnvironment(getenv func(string) string) error {
	secret := getenv("CAO_GITHUB_WEBHOOK_SECRET")
	var providers []WebhookProvider
	if names := getenv("CAO_WEBHOOK_PROVIDERS"); names != "" {
		for name := range strings.SplitSeq(names, ",") {
			id := strings.TrimSpace(name)
			if !webhookProviderID.MatchString(id) || id == githubwebhook.GitHub || len(providers) >= maxWebhookProviders {
				return errors.New("invalid CAO_WEBHOOK_PROVIDERS list")
			}
			key := "CAO_WEBHOOK_PROVIDER_" + strings.ToUpper(strings.ReplaceAll(id, "-", "_")) + "_SECRET"
			providers = append(providers, WebhookProvider{ID: id, Secret: getenv(key)})
		}
	}
	config := Config{WebhookSecret: secret, WebhookProviders: providers}
	resolved, err := config.webhookProviders()
	if err != nil {
		return err
	}
	if len(resolved) == 0 {
		return errors.New("configure CAO_GITHUB_WEBHOOK_SECRET or CAO_WEBHOOK_PROVIDERS")
	}
	c.WebhookSecret, c.WebhookProviders = secret, providers
	return nil
}

func (c *Config) webhookProviders() (webhookProviders, error) {
	var signers webhookProviders
	if c.WebhookSecret != "" {
		if len(c.WebhookSecret) < 32 || strings.TrimSpace(c.WebhookSecret) == "" {
			return nil, errors.New("CAO_GITHUB_WEBHOOK_SECRET must be nonblank and at least 32 bytes")
		}
		signers = append(signers, WebhookProvider{ID: githubwebhook.GitHub, Secret: c.WebhookSecret})
	}
	if len(c.WebhookProviders)+len(signers) > maxWebhookProviders {
		return nil, fmt.Errorf("at most %d webhook providers are supported", maxWebhookProviders)
	}
	for _, provider := range c.WebhookProviders {
		if !webhookProviderID.MatchString(provider.ID) || provider.ID == githubwebhook.GitHub {
			return nil, errors.New("invalid or reserved webhook provider ID")
		}
		if len(provider.Secret) < 32 || strings.TrimSpace(provider.Secret) == "" {
			return nil, fmt.Errorf("webhook provider %s requires a signing secret of at least 32 bytes", provider.ID)
		}
		for _, existing := range signers {
			if existing.ID == provider.ID || existing.Secret == provider.Secret {
				return nil, errors.New("webhook providers must have distinct IDs and signing secrets")
			}
		}
		signers = append(signers, provider)
	}
	return signers, nil
}

// Authenticate every candidate. Neither a sender-supplied name nor the
// registration order can select a provider when signatures are ambiguous.
func (providers webhookProviders) authenticate(payload []byte, signatures []string) (string, bool) {
	if len(signatures) != 1 {
		return "", false
	}
	var id string
	matches := 0
	for _, provider := range providers {
		if validWebhookSignature(payload, signatures[0], []byte(provider.Secret)) {
			id = provider.ID
			matches++
		}
	}
	return id, matches == 1
}

func validWebhookSignature(payload []byte, signature string, secret []byte) bool {
	const prefix = "sha256="
	if len(signature) != len(prefix)+2*sha256.Size || !strings.HasPrefix(signature, prefix) {
		return false
	}
	provided, err := hex.DecodeString(strings.TrimPrefix(signature, prefix))
	if err != nil {
		return false
	}
	mac := hmac.New(sha256.New, secret)
	_, _ = mac.Write(payload)
	return hmac.Equal(provided, mac.Sum(nil))
}
