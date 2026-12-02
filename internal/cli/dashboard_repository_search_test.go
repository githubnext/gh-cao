package cli

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"
)

func TestDashboardRepositoryLookupCancellationStopsGitHubCLI(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("POSIX GitHub CLI fixture")
	}
	directory := t.TempDir()
	started := filepath.Join(directory, "started")
	executable := filepath.Join(directory, "gh")
	if err := os.WriteFile(executable, []byte("#!/bin/sh\nprintf started > \"$CAO_TEST_SEARCH_STARTED\"\nexec sleep 30\n"), 0o700); err != nil {
		t.Fatal(err)
	}
	t.Setenv("GH_PATH", executable)
	t.Setenv("CAO_TEST_SEARCH_STARTED", started)
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	request := httptest.NewRequestWithContext(ctx, http.MethodPost, "/", strings.NewReader(`{"text":"octo/repo","limit":20}`))
	response := httptest.NewRecorder()
	done := make(chan struct{})
	go func() {
		defer close(done)
		dashboardRepositorySearch("octo")(response, request)
	}()
	deadline := time.Now().Add(5 * time.Second)
	for {
		if _, err := os.Stat(started); err == nil {
			break
		}
		if time.Now().After(deadline) {
			t.Fatal("GitHub lookup did not start")
		}
		time.Sleep(10 * time.Millisecond)
	}
	cancel()
	select {
	case <-done:
		if response.Code != http.StatusBadGateway {
			t.Fatalf("canceled lookup reported success: %d", response.Code)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("canceled lookup did not stop the native GitHub subprocess")
	}
}

func TestDashboardRepositoryLookupIsPrivateReadOnlyAndBounded(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("POSIX GitHub CLI fixture")
	}

	directory := t.TempDir()
	argsPath := filepath.Join(directory, "arguments")
	executable := filepath.Join(directory, "gh")
	if err := os.WriteFile(executable, []byte(`#!/bin/sh
printf '%s\n' "$@" > "$CAO_TEST_SEARCH_ARGS"
if [ "$1" = "repo" ]; then
  printf '%s' '[{"nameWithOwner":"octo/service-api","description":"Wildcard match"},{"nameWithOwner":"octo/other","description":"Not a match"}]'
else
  printf '%s' '[{"fullName":"octo/service","description":"GitHub suggestion"}]'
fi
`), 0o700); err != nil {
		t.Fatal(err)
	}
	t.Setenv("GH_PATH", executable)
	t.Setenv("CAO_TEST_SEARCH_ARGS", argsPath)
	t.Run("suggest checkout even when it is outside the list", func(t *testing.T) {
		scope := context.WithValue(t.Context(), dashboardConfigurationKey{}, &dashboardConfiguration{suggestedRepository: "octo/checkout"})
		request := httptest.NewRequestWithContext(t.Context(), http.MethodPost, "/", strings.NewReader(`{"id":"add-repository","text":"","limit":2}`))
		response := httptest.NewRecorder()
		dashboardRepositorySearchScoped(response, request, "", scope, nil)
		want := `[{"description":"Current checkout","fullName":"octo/checkout"},{"description":"Wildcard match","fullName":"octo/service-api"}]`
		if response.Code != http.StatusOK || response.Body.String() != want {
			t.Fatalf("checkout suggestion = %d %s; want %s", response.Code, response.Body.String(), want)
		}
	})
	filename, cleanup, err := startDashboardActionAdapter(t.Context(), []string{"octo/control"}, directory, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer cleanup()
	data, err := os.ReadFile(filename)
	if err != nil {
		t.Fatal(err)
	}
	var config struct{ AdapterURL string }
	if err := json.Unmarshal(data, &config); err != nil {
		t.Fatal(err)
	}
	for _, test := range []struct {
		body string
		code int
	}{
		{`{"text":"","limit":20}`, 200},
		{`{"text":"octo/service-*","limit":20}`, 200},
		{`{"text":"octo/ser","limit":20}`, 200},
		{`{"text":"octo/-repo","limit":2}`, 200},
		{`{"text":"octo","limit":20}`, 400},
		{`{"text":"octo/","limit":20}`, 400},
		{`{"text":"octo/*","limit":20}`, 200},
		{`{"text":"octo","limit":51}`, 400},
		{`{"text":"o","limit":20}`, 400},
		{`{"text":"octo","limit":20,"command":"delete"}`, 400},
	} {
		response, err := http.Post(config.AdapterURL+"/repositories/search", "application/json", strings.NewReader(test.body))
		if err != nil {
			t.Fatal(err)
		}
		body, readErr := io.ReadAll(response.Body)
		_ = response.Body.Close()
		if response.StatusCode != test.code || readErr != nil {
			t.Fatalf("lookup got %d: %s %v", response.StatusCode, body, readErr)
		}
		if test.code == 200 {
			args, err := os.ReadFile(argsPath)
			if err != nil {
				t.Fatalf("unexpected lookup argv: %s %v", args, err)
			}
			if strings.Contains(test.body, `"text":""`) &&
				string(args) != "repo\nlist\nocto\n--json\nnameWithOwner,description\n--limit\n20\n--no-archived\n" {
				t.Fatalf("initial repository list did not use bounded gh repo list: %s", args)
			}
			if strings.Contains(test.body, "*") &&
				string(args) != "repo\nlist\nocto\n--json\nnameWithOwner,description\n--limit\n100\n--no-archived\n" {
				t.Fatalf("wildcard preview did not use bounded gh repo list: %s", args)
			}
			if strings.Contains(test.body, "octo/") && !strings.Contains(test.body, "*") &&
				!strings.HasPrefix(string(args), "search\nrepos\n--json\nfullName,description,") {
				t.Fatalf("typed lookup did not use gh search repos: %s", args)
			}
			if strings.Contains(test.body, "octo/ser") && !strings.Contains(test.body, "*") &&
				!strings.HasSuffix(string(args), "--limit\n20\n--owner\nocto\n--\nser\n") {
				t.Fatalf("qualified partial repository was not scoped to its owner: %s", args)
			}
			if strings.Contains(test.body, "octo/-repo") && !strings.HasSuffix(string(args), "--limit\n2\n--owner\nocto\n--\n-repo\n") {
				t.Fatalf("query text escaped its positional argument: %s", args)
			}
		}
	}
	base := config.AdapterURL[:strings.LastIndex(config.AdapterURL, "/")]
	response, err := http.Post(base+"/repositories/search", "application/json", strings.NewReader(`{"text":"octo","limit":20}`))
	if err != nil {
		t.Fatal(err)
	}
	_ = response.Body.Close()
	if response.StatusCode != http.StatusNotFound {
		t.Fatal("lookup was reachable without the native adapter capability")
	}
}

func TestDashboardReviewRepositorySearchOnlyReturnsApprovedTargets(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("POSIX GitHub CLI fixture")
	}
	cache := t.TempDir()
	configuration := &dashboardConfiguration{
		path:           filepath.Join(cache, "cao.json"),
		monitoringPath: dashboardMonitoringPath(cache),
	}
	dashboardConfigurationTestPolicy(t, configuration.path, "octo/approved", "octo/not-approved")
	if err := writeDashboardFileAtomic(configuration.monitoringPath, []byte(`["octo/approved"]`)); err != nil {
		t.Fatal(err)
	}
	executable := filepath.Join(cache, "gh")
	if err := os.WriteFile(executable, []byte("#!/bin/sh\nprintf '%s' '[{\"fullName\":\"octo/approved\"},{\"fullName\":\"octo/not-approved\"}]'\n"), 0o700); err != nil {
		t.Fatal(err)
	}
	t.Setenv("GH_PATH", executable)
	request := httptest.NewRequestWithContext(t.Context(), http.MethodPost, "/",
		strings.NewReader(`{"id":"run-daily-repo-status","text":"octo/re","limit":20}`))
	response := httptest.NewRecorder()
	scopeContext := context.WithValue(t.Context(), dashboardConfigurationKey{}, configuration)
	dashboardRepositorySearchScoped(response, request, "", scopeContext, nil)
	if response.Code != http.StatusOK {
		t.Fatalf("scoped lookup failed: %d %s", response.Code, response.Body)
	}
	var rows []map[string]any
	if err := json.Unmarshal(response.Body.Bytes(), &rows); err != nil {
		t.Fatal(err)
	}
	if len(rows) != 1 || rows[0]["fullName"] != "octo/approved" {
		t.Fatalf("review selector returned unapproved repositories: %#v", rows)
	}
}

func TestDashboardRepositoryInitialListRequiresDefaultOwner(t *testing.T) {
	request := httptest.NewRequestWithContext(t.Context(), http.MethodPost, "/", strings.NewReader(`{"text":"","limit":20}`))
	response := httptest.NewRecorder()
	dashboardRepositorySearch("")(response, request)
	if response.Code != http.StatusServiceUnavailable {
		t.Fatalf("missing default owner got %d: %s", response.Code, response.Body.String())
	}
}

func TestDashboardRepositoryListNormalizationFiltersWildcardMatches(t *testing.T) {
	output, err := normalizeDashboardRepositoryList(
		`[{"nameWithOwner":"octo/service-api","description":"API"},{"nameWithOwner":"octo/other","description":"Other"}]`,
		100, 20, "service-*",
	)
	if err != nil || output != `[{"description":"API","fullName":"octo/service-api"}]` {
		t.Fatalf("wildcard normalization = %q, %v", output, err)
	}
}
