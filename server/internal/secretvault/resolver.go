package secretvault

import (
	"bytes"
	"context"
	"crypto/tls"
	"encoding/base64"
	"errors"
	"fmt"
	"net"
	"net/http"
	"net/url"
	"os"
	"strings"
)

const (
	// VaultURLEnv configures a shared Azure Key Vault base URL
	// ("https://<vault>.vault.azure.net") for secrets addressed by name.
	VaultURLEnv = "CAO_SECRET_VAULT_URL"
	// VaultClientIDEnv optionally selects a user-assigned Managed Identity
	// client ID for Key Vault requests; AZURE_CLIENT_ID is used when unset.
	VaultClientIDEnv = "CAO_SECRET_VAULT_CLIENT_ID"
	// VaultDirEnv configures a confined directory containing mounted secret
	// files (such as Kubernetes Secret projected volumes or CSI mounts).
	VaultDirEnv = "CAO_SECRET_VAULT_DIR"
	// SystemdCredentialsDirEnv is systemd's LoadCredential / LoadCredentialEncrypted
	// runtime directory, honored automatically when CAO_SECRET_VAULT_DIR is unset.
	SystemdCredentialsDirEnv = "CREDENTIALS_DIRECTORY" //nolint:gosec // Standard systemd variable name, not a credential.
)

// EnvLookup matches os.LookupEnv so callers and tests can pass custom
// environment lookup functions without mutating process state.
type EnvLookup func(string) (string, bool)

// Resolver resolves secrets according to a deployment Mode (ModeHosted vs
// ModeLocal) without exposing cloud or filesystem transport details to callers.
type Resolver struct {
	Mode       Mode
	LookupEnv  EnvLookup
	HTTPClient *http.Client
	Identity   ManagedIdentityTokenSource
	ClientID   string
}

// HostedFromEnv returns a ModeHosted Resolver backed by os.LookupEnv.
func HostedFromEnv() *Resolver {
	return &Resolver{Mode: ModeHosted, LookupEnv: os.LookupEnv}
}

// LocalFromEnv returns a ModeLocal Resolver backed by os.LookupEnv.
func LocalFromEnv() *Resolver {
	return &Resolver{Mode: ModeLocal, LookupEnv: os.LookupEnv}
}

// ForMode returns a Resolver backed by os.LookupEnv for the requested Mode.
func ForMode(hosted bool) *Resolver {
	if hosted {
		return HostedFromEnv()
	}
	return LocalFromEnv()
}

func (r *Resolver) lookup(key string) (string, bool) {
	if key == "" {
		return "", false
	}
	if r != nil && r.LookupEnv != nil {
		return r.LookupEnv(key)
	}
	return os.LookupEnv(key)
}

func (r *Resolver) envTrimmed(key string) string {
	val, _ := r.lookup(key)
	return strings.TrimSpace(val)
}

func (r *Resolver) mode() Mode {
	if r == nil {
		return ModeHosted
	}
	return r.Mode
}

func (r *Resolver) effectiveClientID() string {
	if r != nil && strings.TrimSpace(r.ClientID) != "" {
		return strings.TrimSpace(r.ClientID)
	}
	if id := r.envTrimmed(VaultClientIDEnv); id != "" {
		return id
	}
	return r.envTrimmed("AZURE_CLIENT_ID")
}

func (r *Resolver) readKeyVaultURL(ctx context.Context, secretURL string) ([]byte, error) {
	kv := KeyVault{
		SecretURL:  secretURL,
		ClientID:   r.effectiveClientID(),
		LookupEnv:  r.lookup,
		HTTPClient: nil,
		Identity:   nil,
	}
	if r != nil {
		kv.HTTPClient = r.HTTPClient
		kv.Identity = r.Identity
	}
	return kv.ReadSecret(ctx)
}

// Resolve locates and reads the secret described by spec. When optional and not
// configured in any source, it returns (Resolved{}, ErrNotConfigured).
func (r *Resolver) Resolve(ctx context.Context, spec Spec) (Resolved, error) {
	if strings.TrimSpace(spec.Name) == "" {
		return Resolved{}, errors.New("secret specification requires a name")
	}

	vaultBaseRaw := r.envTrimmed(VaultURLEnv)
	var vaultBaseURL string
	if vaultBaseRaw != "" {
		validated, err := ValidateKeyVaultBaseURL(vaultBaseRaw)
		if err != nil {
			return Resolved{}, err
		}
		vaultBaseURL = validated
	}

	explicitVaultDir := r.envTrimmed(VaultDirEnv)
	if explicitVaultDir != "" {
		if err := ValidateDir(explicitVaultDir); err != nil {
			return Resolved{}, fmt.Errorf("%s: %w", VaultDirEnv, err)
		}
	}

	// 1. Explicit per-secret Key Vault URL.
	for _, envName := range specKeyVaultURLEnvs(spec) {
		if secretURL := r.envTrimmed(envName); secretURL != "" {
			data, err := r.readKeyVaultURL(ctx, secretURL)
			if err != nil {
				return Resolved{}, fmt.Errorf("%s: %w", envName, err)
			}
			return finalizeResolved(data, SourceKeyVault, spec.TrimSpace)
		}
	}

	// 2. Shared CAO_SECRET_VAULT_URL + explicit <Name>_SECRET_NAME.
	secretNameEnv := specSecretNameEnv(spec)
	explicitSecretName := r.envTrimmed(secretNameEnv)
	if explicitSecretName != "" && vaultBaseURL != "" {
		secretURL, err := BuildKeyVaultSecretURL(vaultBaseURL, explicitSecretName)
		if err != nil {
			return Resolved{}, fmt.Errorf("%s: %w", secretNameEnv, err)
		}
		data, err := r.readKeyVaultURL(ctx, secretURL)
		if err != nil {
			return Resolved{}, fmt.Errorf("%s: %w", secretNameEnv, err)
		}
		return finalizeResolved(data, SourceKeyVault, spec.TrimSpace)
	}

	// 3. Explicit confined secret file (<Name>_FILE or aliases).
	for _, fileEnv := range specFileEnvs(spec) {
		if path := r.envTrimmed(fileEnv); path != "" {
			data, err := ReadFile(path)
			if err != nil {
				return Resolved{}, fmt.Errorf("%s: %w", fileEnv, err)
			}
			return finalizeResolved(data, SourceFile, spec.TrimSpace)
		}
	}

	// 4. Confined vault directory (CAO_SECRET_VAULT_DIR or systemd CREDENTIALS_DIRECTORY).
	vaultDir := explicitVaultDir
	vaultDirIsExplicit := vaultDir != ""
	if !vaultDirIsExplicit {
		vaultDir = r.envTrimmed(SystemdCredentialsDirEnv)
	}
	if explicitSecretName != "" && vaultBaseURL == "" && vaultDir == "" {
		return Resolved{}, fmt.Errorf("%s requires %s or %s", secretNameEnv, VaultURLEnv, VaultDirEnv)
	}
	if vaultDir != "" {
		candidates := specDirCandidates(spec, explicitSecretName)
		for _, candidate := range candidates {
			data, found, err := ReadFromDir(vaultDir, candidate)
			if err != nil {
				if vaultDirIsExplicit || r.mode() == ModeHosted {
					return Resolved{}, fmt.Errorf("vault directory secret %s: %w", spec.Name, err)
				}
				break
			}
			if found {
				return finalizeResolved(data, SourceDirectory, spec.TrimSpace)
			}
		}
		if explicitSecretName != "" && vaultBaseURL == "" {
			return Resolved{}, fmt.Errorf("%s: secret file does not exist in vault directory", secretNameEnv)
		}
	}

	// 5. Inline environment variables: rejected fail-closed in ModeHosted,
	// permitted as development fallback in ModeLocal.
	for _, inlineEnv := range specInlineEnvs(spec) {
		raw, ok := r.lookup(inlineEnv)
		if !ok || strings.TrimSpace(raw) == "" {
			continue
		}
		if r.mode() == ModeHosted {
			return Resolved{}, hostedInlineError(spec)
		}
		return finalizeResolved([]byte(raw), SourceEnv, spec.TrimSpace)
	}
	if spec.AllowBase64Env != "" {
		if raw := r.envTrimmed(spec.AllowBase64Env); raw != "" {
			if r.mode() == ModeHosted {
				return Resolved{}, hostedInlineError(spec)
			}
			decoded, err := base64.StdEncoding.DecodeString(raw)
			if err != nil || len(bytes.TrimSpace(decoded)) == 0 {
				return Resolved{}, fmt.Errorf("decode %s: invalid base64 secret", spec.AllowBase64Env)
			}
			return finalizeResolved(decoded, SourceEnv, spec.TrimSpace)
		}
	}

	return Resolved{}, ErrNotConfigured
}

// ResolveString resolves an optional string secret; returns ("", SourceNone, nil)
// when unconfigured.
func (r *Resolver) ResolveString(ctx context.Context, spec Spec) (string, SourceKind, error) {
	resolved, err := r.Resolve(ctx, spec)
	if errors.Is(err, ErrNotConfigured) {
		return "", SourceNone, nil
	}
	if err != nil {
		return "", SourceNone, err
	}
	return resolved.String(), resolved.Source, nil
}

// ResolveRequiredString resolves a mandatory string secret.
func (r *Resolver) ResolveRequiredString(ctx context.Context, spec Spec) (string, SourceKind, error) {
	resolved, err := r.Resolve(ctx, spec)
	if errors.Is(err, ErrNotConfigured) {
		if r.mode() == ModeHosted {
			return "", SourceNone, fmt.Errorf("%s is required from a secure vault (%s, %s, %s, or %s)",
				spec.Name, primaryKeyVaultURLEnv(spec), VaultURLEnv, primaryFileEnv(spec), VaultDirEnv)
		}
		return "", SourceNone, fmt.Errorf("%s is required", spec.Name)
	}
	if err != nil {
		return "", SourceNone, err
	}
	return resolved.String(), resolved.Source, nil
}

// ResolveBytes resolves an optional byte-slice secret; returns (nil, SourceNone, nil)
// when unconfigured.
func (r *Resolver) ResolveBytes(ctx context.Context, spec Spec) ([]byte, SourceKind, error) {
	resolved, err := r.Resolve(ctx, spec)
	if errors.Is(err, ErrNotConfigured) {
		return nil, SourceNone, nil
	}
	if err != nil {
		return nil, SourceNone, err
	}
	return resolved.Value, resolved.Source, nil
}

// ResolveRequiredBytes resolves a mandatory byte-slice secret.
func (r *Resolver) ResolveRequiredBytes(ctx context.Context, spec Spec) ([]byte, SourceKind, error) {
	resolved, err := r.Resolve(ctx, spec)
	if errors.Is(err, ErrNotConfigured) {
		if r.mode() == ModeHosted {
			return nil, SourceNone, fmt.Errorf("%s is required from a secure vault (%s, %s, %s, or %s)",
				spec.Name, primaryKeyVaultURLEnv(spec), VaultURLEnv, primaryFileEnv(spec), VaultDirEnv)
		}
		return nil, SourceNone, fmt.Errorf("%s is required", spec.Name)
	}
	if err != nil {
		return nil, SourceNone, err
	}
	return resolved.Value, resolved.Source, nil
}

// LoadTLSKeyPair loads an X.509 certificate and private key, requiring the
// private key to come from Key Vault or a confined secret file when hosted.
func (r *Resolver) LoadTLSKeyPair(ctx context.Context, certFile, keyFile string, spec Spec) (tls.Certificate, error) {
	if strings.TrimSpace(certFile) == "" {
		return tls.Certificate{}, errors.New("TLS certificate file is required")
	}
	// #nosec G304 -- Operator-selected public X.509 certificate path.
	certPEM, err := os.ReadFile(certFile)
	if err != nil {
		return tls.Certificate{}, errors.New("read TLS certificate file failed")
	}
	if spec.Name == "" {
		spec.Name = "CAO_TLS_PRIVATE_KEY"
	}
	spec.InlineEnv = nil
	keyPEM, _, err := r.ResolveBytes(ctx, spec)
	if err != nil {
		return tls.Certificate{}, err
	}
	if len(keyPEM) == 0 {
		if strings.TrimSpace(keyFile) == "" {
			return tls.Certificate{}, errors.New("TLS private key is required")
		}
		if r.mode() == ModeHosted {
			keyPEM, err = ReadFile(keyFile)
			if err != nil {
				return tls.Certificate{}, fmt.Errorf("TLS private key: %w", err)
			}
		} else {
			// #nosec G304 -- Local loopback TLS key path selected by operator.
			keyPEM, err = os.ReadFile(keyFile)
			if err != nil {
				return tls.Certificate{}, errors.New("read TLS private key file failed")
			}
		}
	}
	defer Wipe(keyPEM)
	pair, err := tls.X509KeyPair(certPEM, keyPEM)
	if err != nil {
		return tls.Certificate{}, errors.New("parse TLS certificate and private key failed")
	}
	return pair, nil
}

// ResolvePostgresDSN resolves a PostgreSQL connection string while ensuring
// that embedded passwords and libpq credential variables come from a secure
// vault in ModeHosted.
func (r *Resolver) ResolvePostgresDSN(ctx context.Context, flagDSN, urlEnv string) (string, SourceKind, error) {
	if urlEnv == "" {
		urlEnv = "CAO_POSTGRES_URL"
	}
	if r.mode() == ModeHosted {
		if r.envTrimmed("PGPASSFILE") != "" {
			return "", SourceNone, errors.New("PGPASSFILE is not permitted in hosted mode; configure database credentials in a secure vault")
		}
		if sslKey := r.envTrimmed("PGSSLKEY"); sslKey != "" {
			if err := ValidateFile(sslKey); err != nil {
				return "", SourceNone, fmt.Errorf("PGSSLKEY: %w", err)
			}
		}
	}

	// Check whether the DSN itself is stored in a vault backend (without
	// reading inline urlEnv yet, because urlEnv may legitimately hold a
	// credential-free endpoint such as "postgresql://host/db" or "postgresql://").
	vaultURLSpec := Spec{
		Name:      urlEnv,
		InlineEnv: []string{},
		TrimSpace: true,
	}
	dsnFromVault, dsnSource, err := r.ResolveString(ctx, vaultURLSpec)
	if err != nil {
		return "", SourceNone, err
	}

	passwordSpec := Spec{
		Name:                  urlEnv + "_PASSWORD",
		KeyVaultURLEnvAliases: []string{"CAO_POSTGRES_PASSWORD_KEY_VAULT_SECRET_URL", "PGPASSWORD_KEY_VAULT_SECRET_URL"},
		FileEnvAliases:        []string{"CAO_POSTGRES_PASSWORD_FILE", "PGPASSWORD_FILE"},
		DirectoryFileNames:    []string{urlEnv + "_PASSWORD", "CAO_POSTGRES_PASSWORD", "PGPASSWORD"},
		InlineEnv:             []string{},
		TrimSpace:             true,
	}
	vaultPassword, pwdSource, err := r.ResolveString(ctx, passwordSpec)
	if err != nil {
		return "", SourceNone, err
	}

	dsn := strings.TrimSpace(flagDSN)
	source := dsnSource
	switch {
	case dsn != "":
		if r.mode() == ModeHosted && PostgresDSNHasPassword(dsn) {
			return "", SourceNone, fmt.Errorf("%s flag must not embed credentials in hosted mode; use a secure vault", urlEnv)
		}
	case dsnFromVault != "":
		dsn = dsnFromVault
	default:
		dsn = r.envTrimmed(urlEnv)
		if dsn != "" && PostgresDSNHasPassword(dsn) {
			if r.mode() == ModeHosted {
				return "", SourceNone, hostedInlineError(Spec{Name: urlEnv})
			}
			source = SourceEnv
		}
	}
	if dsn == "" {
		return "", SourceNone, ErrNotConfigured
	}

	if PostgresDSNHasPassword(dsn) {
		return dsn, source, nil
	}
	if vaultPassword != "" {
		injected, injectErr := injectPostgresPassword(dsn, r.lookup, vaultPassword)
		if injectErr != nil {
			return "", SourceNone, injectErr
		}
		return injected, pwdSource, nil
	}
	if ambientPwd := r.envTrimmed("PGPASSWORD"); ambientPwd != "" {
		if r.mode() == ModeHosted {
			return "", SourceNone, errors.New("PGPASSWORD must come from a secure vault when hosted")
		}
		return dsn, SourceEnv, nil
	}
	return dsn, source, nil
}

// ResolveRedisURL resolves a Redis connection URL while enforcing vault custody
// for embedded or separate Redis passwords in ModeHosted.
func (r *Resolver) ResolveRedisURL(
	ctx context.Context,
	urlEnv, hostEnv, portEnv, usernameEnv, passwordEnv string,
	forceRedissScheme bool,
) (string, error) {
	if urlEnv != "" {
		vaultURL, _, err := r.ResolveString(ctx, Spec{
			Name:      urlEnv,
			InlineEnv: []string{},
			TrimSpace: true,
		})
		if err != nil {
			return "", err
		}
		if vaultURL != "" {
			return vaultURL, nil
		}
	}

	pwdCanonical := firstNonEmpty(passwordEnv, "CAO_REDIS_PASSWORD", "REDIS_PASSWORD")
	var dirNames []string
	for _, candidate := range []string{passwordEnv, "CAO_REDIS_PASSWORD", "REDIS_PASSWORD"} {
		if candidate != "" && !containsString(dirNames, candidate) {
			dirNames = append(dirNames, candidate)
		}
	}
	var inlineNames []string
	if passwordEnv != "" {
		inlineNames = []string{passwordEnv}
	}
	password, _, err := r.ResolveString(ctx, Spec{
		Name:               pwdCanonical,
		DirectoryFileNames: dirNames,
		InlineEnv:          inlineNames,
		TrimSpace:          true,
	})
	if err != nil {
		return "", err
	}

	if rawURL := r.envTrimmed(urlEnv); rawURL != "" {
		if RedisURLHasPassword(rawURL) {
			if r.mode() == ModeHosted {
				return "", hostedInlineError(Spec{Name: urlEnv})
			}
			return rawURL, nil
		}
		if password != "" {
			return injectURLPassword(rawURL, r.envTrimmed(usernameEnv), password)
		}
		return rawURL, nil
	}

	host := r.envTrimmed(hostEnv)
	if host == "" {
		return "", fmt.Errorf("redis connection requires environment variable %s", firstNonEmpty(urlEnv, hostEnv))
	}
	port := r.envTrimmed(portEnv)
	if port == "" {
		port = "6379"
	}
	scheme := "redis"
	if forceRedissScheme {
		scheme = "rediss"
	}
	parsed := &url.URL{Scheme: scheme, Host: net.JoinHostPort(host, port)}
	username := r.envTrimmed(usernameEnv)
	if username != "" || password != "" {
		parsed.User = url.UserPassword(username, password)
	}
	return parsed.String(), nil
}

// PostgresDSNHasPassword reports whether dsn carries an inline password in
// either PostgreSQL URI userinfo/query or keyword/value syntax.
func PostgresDSNHasPassword(dsn string) bool {
	trimmed := strings.TrimSpace(dsn)
	if trimmed == "" {
		return false
	}
	lower := strings.ToLower(trimmed)
	if strings.HasPrefix(lower, "postgres://") || strings.HasPrefix(lower, "postgresql://") {
		parsed, err := url.Parse(trimmed)
		if err != nil {
			// Fail closed on malformed URIs containing '@' or password=.
			return strings.Contains(trimmed, "@") || strings.Contains(lower, "password=")
		}
		if parsed.User != nil {
			if _, hasPassword := parsed.User.Password(); hasPassword {
				return true
			}
		}
		return parsed.Query().Get("password") != ""
	}
	for _, field := range splitConnFields(trimmed) {
		key, val, ok := strings.Cut(field, "=")
		if ok && strings.EqualFold(strings.TrimSpace(key), "password") && strings.TrimSpace(val) != "" {
			return true
		}
	}
	return false
}

// IsLoopbackPostgresTarget reports whether dsn (together with PGHOST when dsn
// omits a host) targets only a local loopback or Unix-socket PostgreSQL
// endpoint.
func IsLoopbackPostgresTarget(dsn string, lookup func(string) (string, bool)) bool {
	if lookup == nil {
		lookup = os.LookupEnv
	}
	hosts := postgresTargetHosts(dsn)
	if len(hosts) == 0 {
		pghost, _ := lookup("PGHOST")
		pghost = strings.TrimSpace(pghost)
		if pghost == "" {
			return true
		}
		hosts = strings.Split(pghost, ",")
	}
	for _, rawHost := range hosts {
		host := strings.TrimSpace(rawHost)
		if host == "" {
			continue
		}
		if strings.HasPrefix(host, "/") {
			continue
		}
		if stripped, _, err := net.SplitHostPort(host); err == nil {
			host = stripped
		}
		host = strings.Trim(host, "[]")
		if strings.EqualFold(host, "localhost") {
			continue
		}
		ip := net.ParseIP(host)
		if ip == nil || !ip.IsLoopback() {
			return false
		}
	}
	return true
}

// RedisURLHasPassword reports whether rawURL embeds a Redis password.
func RedisURLHasPassword(rawURL string) bool {
	parsed, err := url.Parse(strings.TrimSpace(rawURL))
	if err != nil {
		return strings.Contains(rawURL, "@")
	}
	if parsed.User == nil {
		return false
	}
	_, hasPwd := parsed.User.Password()
	return hasPwd
}

func postgresTargetHosts(dsn string) []string {
	trimmed := strings.TrimSpace(dsn)
	lower := strings.ToLower(trimmed)
	if strings.HasPrefix(lower, "postgres://") || strings.HasPrefix(lower, "postgresql://") {
		parsed, err := url.Parse(trimmed)
		if err != nil {
			return []string{"invalid"}
		}
		var out []string
		if parsed.Host != "" {
			out = append(out, strings.Split(parsed.Host, ",")...)
		}
		if qHost := strings.TrimSpace(parsed.Query().Get("host")); qHost != "" {
			out = append(out, strings.Split(qHost, ",")...)
		}
		return out
	}
	var out []string
	for _, field := range splitConnFields(trimmed) {
		key, val, ok := strings.Cut(field, "=")
		if ok && strings.EqualFold(strings.TrimSpace(key), "host") {
			val = strings.Trim(strings.TrimSpace(val), "'")
			if val != "" {
				out = append(out, strings.Split(val, ",")...)
			}
		}
	}
	return out
}

func injectPostgresPassword(dsn string, lookup func(string) (string, bool), password string) (string, error) {
	trimmed := strings.TrimSpace(dsn)
	lower := strings.ToLower(trimmed)
	if strings.HasPrefix(lower, "postgres://") || strings.HasPrefix(lower, "postgresql://") {
		parsed, err := url.Parse(trimmed)
		if err != nil {
			return "", errors.New("invalid PostgreSQL connection URI")
		}
		user := ""
		if parsed.User != nil {
			user = parsed.User.Username()
		}
		if user == "" && lookup != nil {
			u, _ := lookup("PGUSER")
			user = strings.TrimSpace(u)
		}
		if parsed.Host == "" && lookup != nil {
			pghost, _ := lookup("PGHOST")
			pghost = strings.TrimSpace(pghost)
			pgport, _ := lookup("PGPORT")
			pgport = strings.TrimSpace(pgport)
			if pghost != "" && !strings.HasPrefix(pghost, "/") && !strings.Contains(pghost, ",") {
				if pgport != "" {
					parsed.Host = net.JoinHostPort(pghost, pgport)
				} else {
					parsed.Host = pghost
				}
			} else if pghost != "" {
				q := parsed.Query()
				if q.Get("host") == "" {
					q.Set("host", pghost)
					parsed.RawQuery = q.Encode()
				}
			}
		}
		if (parsed.Path == "" || parsed.Path == "/") && lookup != nil {
			if pgdb, _ := lookup("PGDATABASE"); strings.TrimSpace(pgdb) != "" {
				parsed.Path = "/" + url.PathEscape(strings.TrimSpace(pgdb))
			}
		}
		parsed.User = url.UserPassword(user, password)
		return parsed.String(), nil
	}
	escaped := strings.ReplaceAll(password, `\`, `\\`)
	escaped = strings.ReplaceAll(escaped, `'`, `\'`)
	if trimmed == "" {
		return "password='" + escaped + "'", nil
	}
	return trimmed + " password='" + escaped + "'", nil
}

func injectURLPassword(rawURL, fallbackUser, password string) (string, error) {
	parsed, err := url.Parse(strings.TrimSpace(rawURL))
	if err != nil {
		return "", errors.New("invalid connection URL")
	}
	user := fallbackUser
	if parsed.User != nil && parsed.User.Username() != "" {
		user = parsed.User.Username()
	}
	parsed.User = url.UserPassword(user, password)
	return parsed.String(), nil
}

func splitConnFields(s string) []string {
	var fields []string
	var current strings.Builder
	inQuote := false
	escaped := false
	for _, r := range s {
		switch {
		case escaped:
			current.WriteRune(r)
			escaped = false
		case r == '\\' && inQuote:
			current.WriteRune(r)
			escaped = true
		case r == '\'':
			inQuote = !inQuote
			current.WriteRune(r)
		case (r == ' ' || r == '\t' || r == '\n' || r == '\r') && !inQuote:
			if current.Len() > 0 {
				fields = append(fields, current.String())
				current.Reset()
			}
		default:
			current.WriteRune(r)
		}
	}
	if current.Len() > 0 {
		fields = append(fields, current.String())
	}
	return fields
}

func finalizeResolved(data []byte, source SourceKind, trim bool) (Resolved, error) {
	if trim {
		trimmed := bytes.TrimSpace(data)
		if len(trimmed) == 0 {
			Wipe(data)
			return Resolved{}, errors.New("resolved secret is empty")
		}
		if len(trimmed) != len(data) {
			copied := append([]byte(nil), trimmed...)
			Wipe(data)
			data = copied
		}
	} else if len(bytes.TrimSpace(data)) == 0 {
		Wipe(data)
		return Resolved{}, errors.New("resolved secret is empty")
	}
	return Resolved{Value: data, Source: source}, nil
}

func hostedInlineError(spec Spec) error {
	return fmt.Errorf("%s must come from a secure vault when hosted (configure %s, %s with %s, %s, or %s)",
		spec.Name, primaryKeyVaultURLEnv(spec), VaultURLEnv, specSecretNameEnv(spec), primaryFileEnv(spec), VaultDirEnv)
}

func primaryKeyVaultURLEnv(spec Spec) string {
	if spec.KeyVaultURLEnv != "" {
		return spec.KeyVaultURLEnv
	}
	if len(spec.KeyVaultURLEnvAliases) > 0 {
		return spec.KeyVaultURLEnvAliases[0]
	}
	return spec.Name + "_KEY_VAULT_SECRET_URL"
}

func specKeyVaultURLEnvs(spec Spec) []string {
	primary := spec.KeyVaultURLEnv
	if primary == "" {
		primary = spec.Name + "_KEY_VAULT_SECRET_URL"
	}
	out := []string{primary}
	for _, alias := range spec.KeyVaultURLEnvAliases {
		if alias != "" && !containsString(out, alias) {
			out = append(out, alias)
		}
	}
	return out
}

func specSecretNameEnv(spec Spec) string {
	if spec.SecretNameEnv != "" {
		return spec.SecretNameEnv
	}
	return spec.Name + "_SECRET_NAME"
}

func primaryFileEnv(spec Spec) string {
	if spec.FileEnv != "" {
		return spec.FileEnv
	}
	if len(spec.FileEnvAliases) > 0 {
		return spec.FileEnvAliases[0]
	}
	return spec.Name + "_FILE"
}

func specFileEnvs(spec Spec) []string {
	primary := spec.FileEnv
	if primary == "" {
		primary = spec.Name + "_FILE"
	}
	out := []string{primary}
	for _, alias := range spec.FileEnvAliases {
		if alias != "" && !containsString(out, alias) {
			out = append(out, alias)
		}
	}
	return out
}

func specDirCandidates(spec Spec, explicitName string) []string {
	if explicitName != "" {
		return []string{explicitName}
	}
	if len(spec.DirectoryFileNames) > 0 {
		return spec.DirectoryFileNames
	}
	return []string{spec.Name}
}

func specInlineEnvs(spec Spec) []string {
	if spec.InlineEnv != nil {
		return spec.InlineEnv
	}
	return []string{spec.Name}
}

func firstNonEmpty(values ...string) string {
	for _, v := range values {
		if trimmed := strings.TrimSpace(v); trimmed != "" {
			return trimmed
		}
	}
	return ""
}

func containsString(items []string, target string) bool {
	for _, item := range items {
		if item == target {
			return true
		}
	}
	return false
}
