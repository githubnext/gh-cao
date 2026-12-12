package main

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/githubnext/gh-cao/server/internal/adxtrace"
)

func envMap(values map[string]string) func(string) string {
	return func(key string) string { return values[key] }
}

// validTraceEnv writes a private approved policy and returns an environment
// that adxtrace.FromEnv accepts.
func validTraceEnv(t *testing.T) map[string]string {
	t.Helper()
	dir := t.TempDir()
	policy := `{"version":"approved-v1","contentApproved":true,"rightsApproved":true,"events":{"user.message":["content"]}}`
	path := filepath.Join(t.TempDir(), "policy.json")
	if err := os.WriteFile(path, []byte(policy), 0o600); err != nil {
		t.Fatal(err)
	}
	return map[string]string{
		"CAO_ADX_TRACES_ENABLED": "true", "CAO_ADX_TRACE_DIRECTORY": dir,
		"CAO_ADX_TRACE_DURABLE_STORAGE": "true", "CAO_ADX_TRACE_POLICY": path,
		"CAO_ADX_TRACE_MODE": "full", "CAO_ADX_TRACE_REPOSITORIES": "octo/api",
	}
}

func TestTraceSettingsRequiresEnabledTracingAndDestination(t *testing.T) {
	cases := map[string]map[string]string{
		"disabled":         {"CAO_ADX_ENDPOINT": "https://contoso.invalid", "CAO_ADX_DATABASE": "db"},
		"missing endpoint": {"CAO_ADX_DATABASE": "db"},
		"missing database": {"CAO_ADX_ENDPOINT": "https://contoso.invalid"},
	}
	for name, extra := range cases {
		t.Run(name, func(t *testing.T) {
			env := map[string]string{}
			if name != "disabled" {
				env = validTraceEnv(t)
			}
			for k, v := range extra {
				env[k] = v
			}
			if _, _, err := traceSettings(envMap(env)); err == nil || !strings.Contains(err.Error(), "destination identity are required") {
				t.Fatalf("error = %v", err)
			}
		})
	}
}

func TestTraceSettingsRejectsInvalidConfig(t *testing.T) {
	_, _, err := traceSettings(envMap(map[string]string{"CAO_ADX_TRACES_ENABLED": "maybe"}))
	if err == nil || !strings.Contains(err.Error(), "must be true or false") {
		t.Fatalf("error = %v", err)
	}
}

func TestTraceSettingsDerivesNamespace(t *testing.T) {
	env := validTraceEnv(t)
	env["CAO_ADX_ENDPOINT"], env["CAO_ADX_DATABASE"] = "https://contoso.invalid", "db"
	config, namespace, err := traceSettings(envMap(env))
	if err != nil {
		t.Fatal(err)
	}
	if !config.Enabled || namespace == "" || namespace != adxtrace.Namespace(env["CAO_ADX_ENDPOINT"], env["CAO_ADX_DATABASE"]) {
		t.Fatalf("config=%+v namespace=%q", config, namespace)
	}
}

// validTraceDestinationEnv extends validTraceEnv with the destination identity
// that every traces subcommand requires.
func validTraceDestinationEnv(t *testing.T) map[string]string {
	t.Helper()
	env := validTraceEnv(t)
	env["CAO_ADX_ENDPOINT"], env["CAO_ADX_DATABASE"] = "https://contoso.invalid", "db"
	if err := os.Chmod(env["CAO_ADX_TRACE_DIRECTORY"], 0o700); err != nil {
		t.Fatal(err)
	}
	return env
}

func TestRunTraceStatusReportsEmptySpool(t *testing.T) {
	var out bytes.Buffer
	if err := runTraceStatus(t.Context(), &out, envMap(validTraceDestinationEnv(t))); err != nil {
		t.Fatal(err)
	}
	var status adxtrace.Status
	if err := json.Unmarshal(out.Bytes(), &status); err != nil {
		t.Fatalf("status output is not JSON: %v", err)
	}
	if status.Frames != 0 || status.Eligible != 0 || status.Pending != 0 {
		t.Fatalf("empty spool status = %+v", status)
	}
}

func TestRunTraceStatusRequiresDestination(t *testing.T) {
	var out bytes.Buffer
	err := runTraceStatus(t.Context(), &out, envMap(validTraceEnv(t)))
	if err == nil || !strings.Contains(err.Error(), "destination identity are required") || out.Len() != 0 {
		t.Fatalf("error = %v, output = %q", err, out.String())
	}
}

func TestRunTraceWithdrawPrintsNoticeOnlyAfterPersisting(t *testing.T) {
	env := validTraceDestinationEnv(t)
	var out bytes.Buffer
	if err := runTraceWithdraw(t.Context(), &out, envMap(env), "octo/api"); err != nil {
		t.Fatal(err)
	}
	if out.String() != traceWithdrawalNotice {
		t.Fatalf("output = %q", out.String())
	}
	out.Reset()
	err := runTraceWithdraw(t.Context(), &out, envMap(env), "octo/other")
	if err == nil || !strings.Contains(err.Error(), "outside trace scope") || out.Len() != 0 {
		t.Fatalf("out-of-scope error = %v, output = %q", err, out.String())
	}
}

func TestRunTraceWithdrawRequiresDestination(t *testing.T) {
	var out bytes.Buffer
	err := runTraceWithdraw(t.Context(), &out, envMap(map[string]string{}), "octo/api")
	if err == nil || out.Len() != 0 {
		t.Fatalf("error = %v, output = %q", err, out.String())
	}
}

func TestRunTraceDatasetRejectsMissingSpecWithoutOutput(t *testing.T) {
	env := validTraceDestinationEnv(t)
	var out bytes.Buffer
	err := runTraceDataset(t.Context(), &out, envMap(env), filepath.Join(t.TempDir(), "missing.json"))
	if err == nil || !strings.Contains(err.Error(), "private and bounded") || out.Len() != 0 {
		t.Fatalf("error = %v, output = %q", err, out.String())
	}
}
