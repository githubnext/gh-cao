package marketplace

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"math"
	"net/http"
	"net/url"
	"os"
	"regexp"
	"strings"
	"time"

	"github.com/githubnext/gh-cao/server/internal/inputlimits"
	"github.com/githubnext/gh-cao/server/internal/secretvault"
)

// HTTPDoer is the minimal client interface Resolve needs, satisfied by
// *http.Client and by test doubles.
type HTTPDoer interface {
	Do(request *http.Request) (*http.Response, error)
}

// Options configures how registries are resolved. Every field has a safe
// default so a zero Options value talks to the real GitHub API and the real
// process environment.
type Options struct {
	// HTTPClient issues GitHub REST requests. Defaults to http.DefaultClient.
	HTTPClient HTTPDoer
	// Env resolves secret names and input-limit overrides. Defaults to os.LookupEnv.
	Env EnvLookup
	// Vault resolves registry credentials when non-nil, enforcing hosted vault
	// custody when configured in ModeHosted.
	Vault *secretvault.Resolver
	// Now supplies the current time for GitHub App JWT minting. Defaults to time.Now.
	Now func() time.Time
}

func (o Options) httpClient() HTTPDoer {
	if o.HTTPClient != nil {
		return o.HTTPClient
	}
	return http.DefaultClient
}

func (o Options) env() EnvLookup {
	if o.Env != nil {
		return o.Env
	}
	return os.LookupEnv
}

func (o Options) now() time.Time {
	if o.Now != nil {
		return o.Now()
	}
	return time.Now()
}

func pathEscape(value string) string {
	return url.PathEscape(value)
}

func githubRequest(ctx context.Context, opts Options, method, requestURL, token string) (*http.Response, error) {
	return githubRequestAccept(ctx, opts, method, requestURL, token, "application/vnd.github+json")
}

func githubRequestAccept(ctx context.Context, opts Options, method, requestURL, token, accept string) (*http.Response, error) {
	request, err := http.NewRequestWithContext(ctx, method, requestURL, nil)
	if err != nil {
		return nil, err
	}
	request.Header.Set("Accept", accept)
	request.Header.Set("X-GitHub-Api-Version", "2022-11-28")
	if token != "" {
		request.Header.Set("Authorization", "Bearer "+token)
	}
	response, err := opts.httpClient().Do(request)
	if err != nil {
		return nil, fmt.Errorf("GitHub API request failed: %w", err)
	}
	if response.StatusCode < 200 || response.StatusCode >= 300 {
		_ = response.Body.Close()
		return nil, fmt.Errorf("GitHub API request failed with status %d", response.StatusCode)
	}
	return response, nil
}

// githubCommitSHA resolves a ref with the SHA media type; the JSON commit
// representation embeds the full diff and can exceed the JSON size limit.
func githubCommitSHA(ctx context.Context, opts Options, requestURL, token string) (string, error) {
	response, err := githubRequestAccept(ctx, opts, http.MethodGet, requestURL, token, "application/vnd.github.sha")
	if err != nil {
		return "", err
	}
	defer func() {
		_ = response.Body.Close()
	}()
	body, err := io.ReadAll(io.LimitReader(response.Body, 129))
	if err != nil {
		return "", fmt.Errorf("read GitHub API response: %w", err)
	}
	return strings.TrimSpace(string(body)), nil
}

func githubJSON(ctx context.Context, opts Options, method, requestURL, token string) (map[string]any, error) {
	return githubJSONWithLimit(ctx, opts, method, requestURL, token, inputlimits.MarketplaceJSON)
}

func githubJSONWithLimit(ctx context.Context, opts Options, method, requestURL, token string, setting inputlimits.ByteLimit) (map[string]any, error) {
	limit, err := setting.Resolve(opts.env())
	if err != nil {
		return nil, err
	}
	response, err := githubRequest(ctx, opts, method, requestURL, token)
	if err != nil {
		return nil, err
	}
	defer func() {
		_ = response.Body.Close()
	}()
	body, err := io.ReadAll(io.LimitReader(response.Body, limit+1))
	if err != nil {
		return nil, fmt.Errorf("read GitHub API response: %w", err)
	}
	if int64(len(body)) > limit {
		return nil, fmt.Errorf("GitHub API response exceeds size limit")
	}
	var payload map[string]any
	if err := json.Unmarshal(body, &payload); err != nil {
		return nil, fmt.Errorf("decode GitHub API response: %w", err)
	}
	return payload, nil
}

// Coordinates locates one package manifest blob within a resolved registry
// commit.
type Coordinates struct {
	RegistryID     string
	RegistryName   string
	Precedence     int
	Repository     string
	APIURL         string
	Path           string
	Format         string
	Ref            string
	ResolvedCommit string
	Readme         string
	ReadmePath     string
}

var awManifestSuffix = regexp.MustCompile(`/?aw\.yml$`)

var readmePattern = regexp.MustCompile(`(?i)^readme\.(?:md|markdown)$`)

var octiconPattern = regexp.MustCompile(`^:([a-z0-9]+(?:-[a-z0-9]+)*):$`)

// ParsePackageManifest normalizes one aw.yml manifest's safe, publicly
// documented fields into the shared Package DTO. It never reads any field
// activity/marketplace.mjs does not also read.
func ParsePackageManifest(source string, coordinates Coordinates) (Package, error) {
	if len(source) > maxManifestBytes {
		return Package{}, fmt.Errorf("package manifest exceeds size limit")
	}
	workflow := coordinates.Format == "workflows"
	body := ""
	if workflow {
		document := workflowDocumentPattern.FindStringSubmatch(strings.ReplaceAll(source, "\r\n", "\n"))
		if document == nil || !workflowTriggerPattern.MatchString(document[1]) {
			return Package{}, nil
		}
		source, body = document[1], strings.TrimSpace(document[2])
		if scalar(source, "private") == "true" {
			return Package{}, nil
		}
	}
	name := scalar(source, "name")
	if name == "" && workflow {
		if title := workflowTitlePattern.FindStringSubmatch(body); title != nil {
			name = strings.TrimSpace(title[1])
		} else {
			parts := strings.Split(coordinates.Path, "/")
			name = strings.TrimSuffix(parts[len(parts)-1], ".md")
		}
	}
	if name == "" {
		return Package{}, fmt.Errorf("package manifest name is required")
	}
	contents := includes(source)
	readme := coordinates.Readme
	readmePath := coordinates.ReadmePath
	if readme == "" {
		readmePath = ""
		if workflow && body != "" {
			readme, readmePath = body, coordinates.Path
		}
	}
	version := scalar(source, "version")
	if version == "" {
		version = coordinates.Ref
	}
	packagePath := awManifestSuffix.ReplaceAllString(coordinates.Path, "")
	addCLI := "gh cao"
	if workflow {
		packagePath, addCLI = coordinates.Path, "gh aw"
		contents = []string{coordinates.Path}
	}
	description := scalar(source, "description")
	if workflow && workflowBlockIndicatorPattern.MatchString(description) {
		lines := ""
		if block := workflowDescriptionPattern.FindStringSubmatch(source); block != nil {
			lines = strings.TrimSpace(block[1])
		}
		parts := strings.Split(lines, "\n")
		for index := range parts {
			parts[index] = strings.TrimSpace(parts[index])
		}
		separator := "\n"
		if strings.HasPrefix(description, ">") {
			separator = " "
		}
		description = strings.Join(parts, separator)
	}
	sourceCoordinate := coordinates.Repository
	if packagePath != "" {
		sourceCoordinate += "/" + packagePath
	}
	sourceCoordinate += "@" + coordinates.ResolvedCommit
	icon := octiconPattern.ReplaceAllString(scalar(source, "icon"), "${1}")
	if icon == "" {
		icon = "workflow"
	}
	publisher := coordinates.Repository
	if index := strings.Index(publisher, "/"); index >= 0 {
		publisher = publisher[:index]
	}
	packageID := strings.ToLower(coordinates.Repository)
	if packagePath != "" {
		packageID += "/" + strings.ToLower(packagePath)
	}
	return Package{
		ID:                 packageID,
		RegistryID:         coordinates.RegistryID,
		RegistryName:       coordinates.RegistryName,
		RegistryPrecedence: coordinates.Precedence,
		Name:               name,
		Description:        description,
		Publisher:          publisher,
		Repository:         coordinates.Repository,
		RepositoryLink:     repositoryLink(coordinates.Repository, coordinates.APIURL),
		Path:               packagePath,
		Ref:                coordinates.Ref,
		ResolvedCommit:     coordinates.ResolvedCommit,
		Version:            version,
		Icon:               icon,
		Artwork:            scalar(source, "artwork"),
		Contents:           contents,
		Readme:             readme,
		ReadmePath:         readmePath,
		Source:             sourceCoordinate,
		AddCommand:         addCLI + " add " + sourceCoordinate,
	}, nil
}

func repositoryLink(repository, apiURL string) *RepositoryLink {
	if !repositoryPattern.MatchString(repository) {
		return nil
	}
	if apiURL == "" {
		apiURL = "https://api.github.com"
	}
	api, err := url.Parse(apiURL)
	if err != nil || api.Scheme != "https" || api.Hostname() == "" || api.User != nil ||
		api.RawQuery != "" || api.Fragment != "" || api.EscapedPath() != api.Path {
		return nil
	}
	var webBase string
	switch {
	case strings.EqualFold(api.Hostname(), "api.github.com") && (api.Path == "" || api.Path == "/"):
		webBase = "https://github.com"
	case strings.HasSuffix(strings.TrimSuffix(api.Path, "/"), "/api/v3"):
		webBase = api.Scheme + "://" + api.Host + strings.TrimSuffix(strings.TrimSuffix(api.Path, "/"), "/api/v3")
	default:
		return nil
	}
	owner, name, _ := strings.Cut(repository, "/")
	return &RepositoryLink{
		Relation: "repository",
		Href:     strings.TrimRight(webBase, "/") + "/" + url.PathEscape(owner) + "/" + url.PathEscape(name),
		Label:    "Open " + repository + " on GitHub",
	}
}

const maxRepositorySignalBytes = 64 * 1024

func repositoryCounts(ctx context.Context, opts Options, url, token string) (*int, *int) {
	response, err := githubRequest(ctx, opts, http.MethodGet, url, token)
	if err != nil {
		return nil, nil
	}
	defer func() { _ = response.Body.Close() }()
	body, err := io.ReadAll(io.LimitReader(response.Body, maxRepositorySignalBytes+1))
	if err != nil || len(body) > maxRepositorySignalBytes {
		resolveLog.Printf("repository signals request failed stage=read-body")
		return nil, nil
	}
	stars, forks, outcome := decodeRepositorySignals(body)
	resolveLog.Printf("repository signals decoded outcome=%s", outcome)
	return stars, forks
}

// repositorySignalsOutcome names why decodeRepositorySignals did or did not
// confirm public star and fork counts, stable across response shape changes
// so it is useful to log without exposing the counts or visibility value.
type repositorySignalsOutcome string

const (
	repositorySignalsOutcomeConfirmed     repositorySignalsOutcome = "confirmed"
	repositorySignalsOutcomeNotPublic     repositorySignalsOutcome = "not-public"
	repositorySignalsOutcomeInvalidCounts repositorySignalsOutcome = "invalid-counts"
	repositorySignalsOutcomeDecodeFailed  repositorySignalsOutcome = "decode-failed"
)

// decodeRepositorySignals parses a GitHub repository API response body and
// decides whether it confirms a public repository with valid, non-negative
// star and fork counts. It is a pure function so each outcome (malformed
// JSON, a private/internal/unknown-visibility repository, or an invalid
// count) is testable without a fake GitHub HTTP server.
func decodeRepositorySignals(body []byte) (*int, *int, repositorySignalsOutcome) {
	var repo map[string]any
	if err := json.Unmarshal(body, &repo); err != nil {
		return nil, nil, repositorySignalsOutcomeDecodeFailed
	}
	if private, ok := repo["private"].(bool); !ok || private || repo["visibility"] != "public" {
		return nil, nil, repositorySignalsOutcomeNotPublic
	}
	stars, starsOK := nonnegativeCount(repo["stargazers_count"])
	forks, forksOK := nonnegativeCount(repo["forks_count"])
	if !starsOK || !forksOK {
		return nil, nil, repositorySignalsOutcomeInvalidCounts
	}
	return stars, forks, repositorySignalsOutcomeConfirmed
}

func nonnegativeCount(raw any) (*int, bool) {
	number, ok := raw.(float64)
	if !ok || math.IsNaN(number) || number < 0 || number > float64(math.MaxInt) || math.Trunc(number) != number {
		return nil, false
	}
	count := int(number)
	return &count, true
}

func scalarPattern(name string) *regexp.Regexp {
	return regexp.MustCompile(`(?m)^` + regexp.QuoteMeta(name) + `:[ \t]*(.+?)[ \t]*$`)
}

// scalar reads a single top-level "name: value" line from a YAML manifest,
// mirroring the regex-based scalar() helper in activity/marketplace.mjs. A
// full YAML parser is deliberately not used so both backends read manifests
// identically.
func scalar(source, name string) string {
	match := scalarPattern(name).FindStringSubmatch(source)
	if match == nil {
		return ""
	}
	value := strings.TrimSpace(match[1])
	if len(value) >= 2 {
		if (strings.HasPrefix(value, `"`) && strings.HasSuffix(value, `"`)) ||
			(strings.HasPrefix(value, "'") && strings.HasSuffix(value, "'")) {
			return value[1 : len(value)-1]
		}
	}
	return value
}

var (
	workflowDocumentPattern       = regexp.MustCompile(`^---\n([\s\S]*?)\n---(?:\n|$)([\s\S]*)$`)
	workflowTriggerPattern        = regexp.MustCompile(`(?m)^on[ \t]*:`)
	workflowTitlePattern          = regexp.MustCompile(`(?m)^#\s+(.+)$`)
	workflowBlockIndicatorPattern = regexp.MustCompile(`^[|>][-+]?$`)
	workflowDescriptionPattern    = regexp.MustCompile(`(?m)^description:[ \t]*[|>][-+]?[ \t]*\n((?:[ \t]+[^\n]*(?:\n|$)|\n)*)`)
	includesBlockPattern          = regexp.MustCompile(`(?m)^includes:[ \t]*\n((?:^[ \t]+.*\n?)*)`)
	includesLinePattern           = regexp.MustCompile(`^\s*-\s+(?:source:\s+)?([^#]+?)\s*$`)
	newlinePattern                = regexp.MustCompile(`\r?\n`)
)

// includes reads the manifest's "includes:" block, mirroring the includes()
// helper in activity/marketplace.mjs.
func includes(source string) []string {
	block := ""
	if match := includesBlockPattern.FindStringSubmatch(source); match != nil {
		block = match[1]
	}
	var result []string
	for _, line := range newlinePattern.Split(block, -1) {
		match := includesLinePattern.FindStringSubmatch(line)
		if match == nil {
			continue
		}
		value := strings.Trim(match[1], `'"`)
		if value != "" {
			result = append(result, value)
		}
	}
	return result
}

type treeEntry struct {
	path string
	sha  string
}

// ResolveRegistry resolves one registry's ref to a commit, walks its Git tree
// for package manifests, and normalizes each into a Package. Callers are
// expected to isolate its error per registry (see Resolve).
func ResolveRegistry(ctx context.Context, registry Registry, precedence int, opts Options) ([]Package, error) {
	token, err := registryToken(ctx, registry, opts)
	if err != nil {
		return nil, err
	}
	base := apiBase(registry)
	owner, name, found := strings.Cut(registry.Repository, "/")
	if !found {
		return nil, fmt.Errorf("registry repository %q is invalid", registry.Repository)
	}
	repositoryPath := pathEscape(owner) + "/" + pathEscape(name)

	commit, err := githubCommitSHA(ctx, opts,
		fmt.Sprintf("%s/repos/%s/commits/%s", base, repositoryPath, pathEscape(registry.Ref)), token)
	if err != nil {
		return nil, err
	}
	if !commitPattern.MatchString(commit) {
		return nil, fmt.Errorf("registry ref did not resolve to a commit")
	}

	treePayload, err := githubJSONWithLimit(ctx, opts, http.MethodGet,
		fmt.Sprintf("%s/repos/%s/git/trees/%s?recursive=1", base, repositoryPath, commit), token, inputlimits.MarketplaceTreeJSON)
	if err != nil {
		return nil, err
	}
	if truncated, _ := treePayload["truncated"].(bool); truncated {
		return nil, fmt.Errorf("registry tree is unavailable or truncated")
	}
	rawTree, ok := treePayload["tree"].([]any)
	if !ok {
		return nil, fmt.Errorf("registry tree is unavailable or truncated")
	}

	prefix := ""
	if registry.Path != "" {
		prefix = registry.Path + "/"
	}
	entries, truncated := manifestEntries(rawTree, prefix)
	workflow := registry.Format == "workflows"
	if workflow {
		entries, truncated = workflowEntries(rawTree, prefix)
	}
	if truncated {
		resolveLog.Printf("registry manifests truncated registry_id=%s limit=%d",
			registry.ID, maxPackagesPerRegistry)
	}
	readmes := readmeEntries(rawTree, prefix)
	workflowDocs := map[string]treeEntry{}
	if workflow {
		for _, raw := range rawTree {
			entry, ok := raw.(map[string]any)
			if !ok || entry["type"] != "blob" {
				continue
			}
			path, _ := entry["path"].(string)
			sha, _ := entry["sha"].(string)
			if strings.HasPrefix(path, "docs/") && sha != "" {
				workflowDocs[path] = treeEntry{path: path, sha: sha}
			}
		}
	}

	stars, forks := repositoryCounts(ctx, opts, fmt.Sprintf("%s/repos/%s", base, repositoryPath), token)

	packages := make([]Package, 0, len(entries))
	skippedPrivate := 0
	for _, entry := range entries {
		blobPayload, err := githubJSON(ctx, opts, http.MethodGet,
			fmt.Sprintf("%s/repos/%s/git/blobs/%s", base, repositoryPath, entry.sha), token)
		if err != nil {
			return nil, err
		}
		manifest, err := decodeManifestBlob(blobPayload)
		if err != nil {
			return nil, err
		}
		if !workflow && scalar(manifest, "private") == "true" {
			skippedPrivate++
			continue
		}
		readme, readmePath := "", ""
		readmeEntry, hasReadme := readmes[strings.TrimSuffix(entry.path, "aw.yml")]
		if workflow {
			parts := strings.Split(entry.path, "/")
			readmeEntry, hasReadme = workflowDocs["docs/"+parts[len(parts)-1]]
		}
		if hasReadme {
			readme = fetchReadme(ctx, opts, base, repositoryPath, token, readmeEntry.sha)
			if readme != "" {
				readmePath = readmeEntry.path
			}
		}
		pkg, err := ParsePackageManifest(manifest, Coordinates{
			RegistryID:     registry.ID,
			RegistryName:   registry.Name,
			Precedence:     precedence,
			Repository:     registry.Repository,
			APIURL:         apiBase(registry),
			Path:           entry.path,
			Format:         registry.Format,
			Ref:            registry.Ref,
			ResolvedCommit: commit,
			Readme:         readme,
			ReadmePath:     readmePath,
		})
		if err != nil {
			return nil, err
		}
		if pkg.ID == "" {
			continue
		}
		pkg.Stars, pkg.Forks = stars, forks
		packages = append(packages, pkg)
	}
	resolveLog.Printf("resolved registry registry_id=%s entries=%d packages=%d skipped_private=%d",
		registry.ID, len(entries), len(packages), skippedPrivate)
	return packages, nil
}

func workflowEntries(rawTree []any, prefix string) (entries []treeEntry, truncated bool) {
	for _, raw := range rawTree {
		entry, ok := raw.(map[string]any)
		if !ok || entry["type"] != "blob" {
			continue
		}
		path, _ := entry["path"].(string)
		sha, _ := entry["sha"].(string)
		if !strings.HasPrefix(path, prefix) || sha == "" || !isSafePath(path) {
			continue
		}
		relative := strings.TrimPrefix(path, prefix)
		if strings.Contains(relative, "/") || !strings.HasSuffix(relative, ".md") || strings.EqualFold(relative, "README.md") {
			continue
		}
		if len(entries) >= maxPackagesPerRegistry {
			return entries, true
		}
		entries = append(entries, treeEntry{path: path, sha: sha})
	}
	return entries, false
}

// decodeBlobOutcome names why decodeBase64Blob did or did not confirm a
// usable decoded blob, stable across error-message wording so it is useful
// to log without exposing the blob's encoded content.
type decodeBlobOutcome string

const (
	decodeBlobOutcomeDecoded      decodeBlobOutcome = "decoded"
	decodeBlobOutcomeInvalidShape decodeBlobOutcome = "invalid-shape"
	decodeBlobOutcomeBadBase64    decodeBlobOutcome = "bad-base64"
	decodeBlobOutcomeOversized    decodeBlobOutcome = "oversized"
)

// decodeBase64Blob extracts and base64-decodes one GitHub git/blobs API
// response, rejecting a blob that is not base64-encoded, empty, or
// malformed. It is the shared decode boundary for both an aw.yml manifest
// blob (decodeManifestBlob) and a README blob (fetchReadme), so the same
// shape and encoding rules apply to both and are independently testable
// without a fake GitHub API. Callers that need a size limit apply it to the
// returned content themselves, matching each blob kind's own limit.
func decodeBase64Blob(blobPayload map[string]any) (string, decodeBlobOutcome, error) {
	encoding, _ := blobPayload["encoding"].(string)
	content, _ := blobPayload["content"].(string)
	if encoding != "base64" || content == "" {
		return "", decodeBlobOutcomeInvalidShape, fmt.Errorf("blob is invalid")
	}
	decoded, err := base64.StdEncoding.DecodeString(stripBase64Whitespace(content))
	if err != nil {
		return "", decodeBlobOutcomeBadBase64, fmt.Errorf("blob is invalid")
	}
	return string(decoded), decodeBlobOutcomeDecoded, nil
}

// decodeManifestBlob extracts and base64-decodes one aw.yml manifest from a
// GitHub git/blobs API response. It is a pure function so the blob-shape
// validation ResolveRegistry relies on (a missing encoding, empty content, or
// content that fails to base64-decode) is testable without a fake GitHub API.
func decodeManifestBlob(blobPayload map[string]any) (string, error) {
	manifest, _, err := decodeBase64Blob(blobPayload)
	if err != nil {
		return "", fmt.Errorf("package manifest blob is invalid")
	}
	return manifest, nil
}

// readmeEntries indexes each package directory's README blob by directory
// prefix. A README is optional presentation detail, so a directory without one
// simply resolves to no entry.
func readmeEntries(rawTree []any, prefix string) map[string]treeEntry {
	entries := map[string]treeEntry{}
	for _, raw := range rawTree {
		entry, ok := raw.(map[string]any)
		if !ok {
			continue
		}
		entryType, _ := entry["type"].(string)
		entryPath, _ := entry["path"].(string)
		entrySHA, _ := entry["sha"].(string)
		if entryType != "blob" || entryPath == "" || entrySHA == "" {
			continue
		}
		if !strings.HasPrefix(entryPath, prefix) {
			continue
		}
		separator := strings.LastIndex(entryPath, "/")
		if separator < 0 {
			continue
		}
		if !readmePattern.MatchString(entryPath[separator+1:]) {
			continue
		}
		if size, ok := entry["size"].(float64); ok && size > maxReadmeBytes {
			continue
		}
		directory := entryPath[:separator+1]
		if _, seen := entries[directory]; !seen {
			entries[directory] = treeEntry{path: entryPath, sha: entrySHA}
		}
	}
	return entries
}

// fetchReadme reads one README blob. Every failure resolves to empty content
// because an unreadable README must never fail an otherwise usable registry.
func fetchReadme(ctx context.Context, opts Options, base, repositoryPath, token, sha string) string {
	blobPayload, err := githubJSON(ctx, opts, http.MethodGet,
		fmt.Sprintf("%s/repos/%s/git/blobs/%s", base, repositoryPath, sha), token)
	if err != nil {
		resolveLog.Printf("readme blob request failed")
		return ""
	}
	decoded, outcome, err := decodeBase64Blob(blobPayload)
	if err == nil && len(decoded) > maxReadmeBytes {
		outcome, err = decodeBlobOutcomeOversized, fmt.Errorf("blob exceeds size limit")
	}
	if err != nil {
		resolveLog.Printf("readme blob discarded outcome=%s", outcome)
		return ""
	}
	return decoded
}

// manifestEntries collects eligible package manifests from a registry tree in
// order, stopping at maxPackagesPerRegistry. truncated reports whether at least
// one further eligible manifest was dropped because of the cap.
func manifestEntries(rawTree []any, prefix string) (entries []treeEntry, truncated bool) {
	for _, raw := range rawTree {
		entry, ok := manifestTreeEntry(raw, prefix)
		if !ok {
			continue
		}
		if len(entries) >= maxPackagesPerRegistry {
			return entries, true
		}
		entries = append(entries, entry)
	}
	return entries, false
}

// manifestTreeEntry reports whether one raw Git tree entry is a package
// manifest within prefix, excluding the registry root manifest and internal
// packages.
func manifestTreeEntry(raw any, prefix string) (treeEntry, bool) {
	entry, ok := raw.(map[string]any)
	if !ok {
		return treeEntry{}, false
	}
	entryType, _ := entry["type"].(string)
	entryPath, _ := entry["path"].(string)
	entrySHA, _ := entry["sha"].(string)
	if entryType != "blob" || entryPath == "" || entrySHA == "" {
		return treeEntry{}, false
	}
	if !strings.HasPrefix(entryPath, prefix) || !strings.HasSuffix(entryPath, "/aw.yml") {
		return treeEntry{}, false
	}
	if entryPath == prefix+"aw.yml" {
		return treeEntry{}, false
	}
	relative := entryPath[len(prefix):]
	firstSegment, _, _ := strings.Cut(relative, "/")
	if internalPackages[firstSegment] {
		return treeEntry{}, false
	}
	return treeEntry{path: entryPath, sha: entrySHA}, true
}

func stripBase64Whitespace(value string) string {
	return strings.Map(func(r rune) rune {
		switch r {
		case ' ', '\t', '\n', '\r':
			return -1
		default:
			return r
		}
	}, value)
}
