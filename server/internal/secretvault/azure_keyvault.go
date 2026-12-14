package secretvault

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net"
	"net/http"
	"net/url"
	"os"
	"regexp"
	"strconv"
	"strings"
	"time"
)

var (
	vaultHostPattern       = regexp.MustCompile(`^[a-z][a-z0-9-]{1,22}[a-z0-9]\.vault\.azure\.net$`)
	vaultPathPattern       = regexp.MustCompile(`^/secrets/[a-zA-Z0-9-]{1,127}(/[a-zA-Z0-9-]{1,127})?$`)
	vaultSecretNamePattern = regexp.MustCompile(`^[a-zA-Z0-9-]{1,127}(/[a-zA-Z0-9-]{1,127})?$`)
)

// ManagedIdentityTokenSource supplies a current bearer token for the Azure Key
// Vault audience. Implementations must honor cancellation, reject expired
// tokens, and return sanitized errors.
type ManagedIdentityTokenSource interface {
	AccessToken(context.Context) (string, error)
}

// KeyVault reads a secret from Azure Key Vault over HTTPS using Managed
// Identity and the Go standard library only.
type KeyVault struct {
	SecretURL  string
	ClientID   string
	HTTPClient *http.Client
	Identity   ManagedIdentityTokenSource
	LookupEnv  func(string) (string, bool)
}

// ManagedIdentity implements the Azure App Service / Container Apps
// IDENTITY_ENDPOINT protocol and the Azure VM / AKS IMDS protocol.
type ManagedIdentity struct {
	ClientID   string
	HTTPClient *http.Client
	LookupEnv  func(string) (string, bool)
}

var (
	_ SecretReader               = KeyVault{}
	_ ManagedIdentityTokenSource = ManagedIdentity{}
)

// ValidateKeyVaultSecretURL verifies that rawURL is a canonical HTTPS Azure Key
// Vault secret URL without userinfo, explicit port, query string, or fragment.
func ValidateKeyVaultSecretURL(rawURL string) error {
	parsed, err := url.Parse(rawURL)
	if err != nil || strings.Contains(rawURL, "#") || !safeVaultURL(parsed) {
		return errors.New("invalid Key Vault secret URL")
	}
	return nil
}

// ValidateKeyVaultBaseURL verifies that rawURL is a canonical HTTPS Azure Key
// Vault base URL ("https://<vault>.vault.azure.net").
func ValidateKeyVaultBaseURL(rawURL string) (string, error) {
	trimmed := strings.TrimSuffix(strings.TrimSpace(rawURL), "/")
	parsed, err := url.Parse(trimmed)
	if err != nil || strings.Contains(rawURL, "#") || !safeVaultBaseURL(parsed) {
		return "", errors.New("invalid CAO_SECRET_VAULT_URL")
	}
	return parsed.String(), nil
}

// BuildKeyVaultSecretURL combines a validated Key Vault base URL with a secret
// name (and optional "/<version>" suffix).
func BuildKeyVaultSecretURL(vaultBaseURL, secretName string) (string, error) {
	base, err := ValidateKeyVaultBaseURL(vaultBaseURL)
	if err != nil {
		return "", err
	}
	name := strings.TrimSpace(secretName)
	if !vaultSecretNamePattern.MatchString(name) {
		return "", errors.New("invalid Key Vault secret name")
	}
	full := base + "/secrets/" + name
	if err := ValidateKeyVaultSecretURL(full); err != nil {
		return "", err
	}
	return full, nil
}

// ReadSecret reads the current secret value from Azure Key Vault without
// caching credentials or secret material.
func (v KeyVault) ReadSecret(ctx context.Context) ([]byte, error) {
	secretURL, err := url.Parse(v.SecretURL)
	if err != nil || strings.Contains(v.SecretURL, "#") || !safeVaultURL(secretURL) {
		return nil, errors.New("invalid Key Vault secret URL")
	}

	client := copyVaultHTTPClient(v.HTTPClient)
	identity := v.Identity
	if identity == nil {
		identity = ManagedIdentity{
			ClientID:   v.ClientID,
			HTTPClient: &client,
			LookupEnv:  v.LookupEnv,
		}
	}
	token, err := identity.AccessToken(ctx)
	if err != nil {
		return nil, err
	}
	if !validIdentityToken(token) {
		return nil, errors.New("invalid managed identity response")
	}
	query := secretURL.Query()
	query.Set("api-version", "7.4")
	secretURL.RawQuery = query.Encode()
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, secretURL.String(), nil)
	if err != nil {
		return nil, errors.New("cannot create Key Vault request")
	}
	request.Header.Set("Authorization", "Bearer "+token)
	body, err := vaultHTTPRequest(&client, request)
	if err != nil {
		return nil, errors.New("key vault secret request failed")
	}
	var secret struct {
		Value string `json:"value"`
	}
	if json.Unmarshal(body, &secret) != nil || strings.TrimSpace(secret.Value) == "" {
		return nil, errors.New("invalid Key Vault secret response")
	}
	return []byte(secret.Value), nil
}

// AccessToken acquires a short-lived Key Vault bearer token from the platform
// managed identity endpoint.
func (m ManagedIdentity) AccessToken(ctx context.Context) (string, error) {
	client := copyVaultHTTPClient(m.HTTPClient)
	lookup := m.LookupEnv
	if lookup == nil {
		lookup = os.LookupEnv
	}
	endpoint, configured := lookup("IDENTITY_ENDPOINT")
	header, _ := lookup("IDENTITY_HEADER")
	apiVersion := "2018-02-01"
	if configured || header != "" {
		u, err := url.Parse(endpoint)
		if err != nil || strings.Contains(endpoint, "#") || !safeIdentityEndpoint(u) || header == "" || strings.ContainsAny(header, "\r\n") {
			return "", errors.New("invalid managed identity configuration")
		}
		apiVersion = "2019-08-01"
	} else {
		endpoint = "http://169.254.169.254/metadata/identity/oauth2/token"
	}
	u, err := url.Parse(endpoint)
	if err != nil {
		return "", errors.New("invalid managed identity configuration")
	}
	query := u.Query()
	query.Set("api-version", apiVersion)
	query.Set("resource", "https://vault.azure.net")
	if m.ClientID != "" {
		query.Set("client_id", m.ClientID)
	}
	u.RawQuery = query.Encode()
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, u.String(), nil)
	if err != nil {
		return "", errors.New("cannot create managed identity request")
	}
	if configured {
		request.Header.Set("X-IDENTITY-HEADER", header)
	} else {
		request.Header.Set("Metadata", "true")
	}
	body, err := vaultHTTPRequest(&client, request)
	if err != nil {
		return "", errors.New("managed identity request failed")
	}
	var response struct {
		AccessToken string          `json:"access_token"`
		TokenType   string          `json:"token_type"`
		ExpiresOn   json.RawMessage `json:"expires_on"`
	}
	if json.Unmarshal(body, &response) != nil ||
		!validIdentityToken(response.AccessToken) ||
		(response.TokenType != "" && !strings.EqualFold(response.TokenType, "Bearer")) {
		return "", errors.New("invalid managed identity response")
	}
	expiry := string(response.ExpiresOn)
	if strings.HasPrefix(expiry, `"`) {
		if json.Unmarshal(response.ExpiresOn, &expiry) != nil {
			return "", errors.New("invalid managed identity response")
		}
	}
	expiresOn, err := strconv.ParseInt(expiry, 10, 64)
	if err != nil || expiresOn <= time.Now().Unix() {
		return "", errors.New("invalid managed identity response")
	}
	return response.AccessToken, nil
}

func copyVaultHTTPClient(source *http.Client) http.Client {
	client := http.Client{Timeout: 15 * time.Second}
	if source != nil {
		client = *source
		if client.Timeout == 0 {
			client.Timeout = 15 * time.Second
		}
	}
	// Never follow redirects with managed identity headers or bearer tokens.
	client.CheckRedirect = func(_ *http.Request, _ []*http.Request) error {
		return http.ErrUseLastResponse
	}
	client.Jar = nil
	return client
}

func safeVaultBaseURL(u *url.URL) bool {
	return u != nil && u.Scheme == "https" && u.Opaque == "" &&
		u.User == nil && u.Port() == "" && u.Host == u.Hostname() &&
		vaultHostPattern.MatchString(strings.ToLower(u.Hostname())) &&
		!strings.Contains(u.Hostname(), "--") &&
		u.Path == "" && u.RawPath == "" &&
		u.RawQuery == "" && !u.ForceQuery && u.Fragment == "" && u.RawFragment == ""
}

func safeVaultURL(u *url.URL) bool {
	return u != nil && u.Scheme == "https" && u.Opaque == "" &&
		u.User == nil && u.Port() == "" && u.Host == u.Hostname() &&
		vaultHostPattern.MatchString(strings.ToLower(u.Hostname())) &&
		!strings.Contains(u.Hostname(), "--") &&
		u.RawPath == "" && vaultPathPattern.MatchString(u.Path) &&
		u.RawQuery == "" && !u.ForceQuery && u.Fragment == "" && u.RawFragment == ""
}

func safeIdentityEndpoint(u *url.URL) bool {
	if u == nil || u.Scheme != "http" || u.Opaque != "" || u.User != nil ||
		u.RawQuery != "" || u.ForceQuery || u.Fragment != "" || u.RawFragment != "" || u.RawPath != "" {
		return false
	}
	ip := net.ParseIP(u.Hostname())
	if ip == nil {
		return false
	}
	// App Service / Container Apps can expose the platform identity endpoint on
	// 169.254.255.2/msi/token in addition to loopback.
	if !ip.IsLoopback() && (u.Hostname() != "169.254.255.2" || u.Path != "/msi/token") {
		return false
	}
	if port := u.Port(); port != "" {
		n, err := strconv.Atoi(port)
		return err == nil && n > 0 && n <= 65535
	}
	return u.Host == u.Hostname() || u.Host == "["+u.Hostname()+"]"
}

func validIdentityToken(token string) bool {
	if token == "" {
		return false
	}
	for _, c := range token {
		if c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' ||
			c >= '0' && c <= '9' || strings.ContainsRune("-._~+/=", c) {
			continue
		}
		return false
	}
	return true
}

func vaultHTTPRequest(client *http.Client, request *http.Request) ([]byte, error) {
	response, err := client.Do(request)
	if err != nil {
		return nil, errors.New("request failed")
	}
	defer func() { _ = response.Body.Close() }()
	if response.StatusCode != http.StatusOK {
		return nil, errors.New("unexpected response status")
	}
	body, err := io.ReadAll(io.LimitReader(response.Body, MaxSecretBytes+1))
	if err != nil || len(body) > MaxSecretBytes {
		return nil, errors.New("invalid response body")
	}
	return body, nil
}
