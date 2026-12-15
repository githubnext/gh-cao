package collectnative

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"regexp"
	"testing"
	"time"
)

func TestLocalUnsupportedAuditEngine(t *testing.T) {
	input := func(engine string, attempt int) LocalInput {
		var artifact LocalArtifacts
		artifact.Run.GithubRunID, artifact.Run.Attempt = "49620379420", attempt
		artifact.Files = []LocalFile{{Path: "run-49620379420/usage/aw_session.jsonl", Content: `{"type":"session.format","data":{"version":1}}
{"type":"safe_output.result","data":{"type":"create_issue","repo":"octo/api","number":42,"url":"https://github.com/octo/api/issues/42"}}
`}}
		return LocalInput{
			JSONL:     fmt.Sprintf(`{"schema_version":5,"kind":"run","run":{"repository":"octo/api","run_id":"49620379420","run_attempt":"%d","workflow_path":".github/workflows/daily-code-debt-aider.lock.yml","status":"completed","conclusion":"success","engine_id":%s,"audit":{"key_findings":[]}}}`, attempt, engine),
			Artifacts: []LocalArtifacts{artifact},
		}
	}
	published := time.Now()
	var gapID string
	for _, pass := range []struct {
		attempt    int
		hasSession bool
	}{{1, true}, {1, false}, {1, true}, {2, true}} {
		attempt := pass.attempt
		engine := "future-engine"
		if attempt == 2 {
			engine = "copilot"
		}
		selected := input(fmt.Sprintf("%q", engine), attempt)
		wantOutputs := 1
		if !pass.hasSession {
			selected.Artifacts = nil
			wantOutputs = 0
		}
		rows, err := HydrateLocal(t.Context(), selected, published, Limits{})
		if err != nil {
			t.Fatal(err)
		}
		published = published.Add(time.Minute)
		if len(rows["runs"]) != 1 || rows["runs"][0]["engineId"] != engine || len(rows["outputLifecycles"]) != wantOutputs {
			t.Fatalf("%s: unexpected run, engine or outputs with session=%t", engine, pass.hasSession)
		}
		gaps := 0
		for _, row := range rows["audits"] {
			if row["type"] == "collection.coverage" {
				gaps++
				id := text(row["id"])
				if row["status"] != "unavailable" || id == "" || gapID != "" && id != gapID {
					t.Fatalf("unexpected coverage after replay: %v", row)
				}
				gapID = id
			}
		}
		if attempt == 2 {
			if gaps != 0 || rows["runs"][0]["highPriorityAuditItems"] == nil {
				t.Fatal("supported retry inherited the audit gap")
			}
		} else if gaps != 1 || rows["runs"][0]["highPriorityAuditItems"] != nil || rows["runs"][0]["mediumPriorityAuditItems"] != nil {
			t.Fatal("expected one gap and no audit totals")
		}
	}

	malformed := input(`{"id":"aider"}`, 1)
	report := input(`"aider"`, 1)
	report.Artifacts[0].Files = append(report.Artifacts[0].Files, LocalFile{Path: "agent_output.json", Content: `{"items":[{"type":"expanded_report"}]}`})
	metadata := input(`"aider"`, 1)
	metadata.Artifacts[0].Files = append(metadata.Artifacts[0].Files, LocalFile{Path: "aw_info.json", Content: `{"repository":"octo/api","run_id":49620379420,"run_attempt":1}`})
	for _, invalid := range []LocalInput{malformed, report, metadata} {
		if _, err := HydrateLocal(t.Context(), invalid, published, Limits{}); !errors.Is(err, ErrUnsupported) {
			t.Fatalf("expected unsupported input to fail, got %v", err)
		}
	}
}

func TestLocalHydrationActivityOracle(t *testing.T) {
	names, err := filepath.Glob("testdata/local-hydrate/*.json")
	if err != nil || len(names) == 0 {
		t.Fatal("missing local hydration fixtures", err)
	}
	root, err := os.OpenRoot("testdata/local-hydrate")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := root.Close(); err != nil {
			t.Error(err)
		}
	})
	for _, name := range names {
		t.Run(filepath.Base(name), func(t *testing.T) {
			content, err := root.ReadFile(filepath.Base(name))
			if err != nil {
				t.Fatal(err)
			}
			expected := oracle(t, localHydrationOracle, content)
			var want map[string]any
			if err := json.Unmarshal(expected, &want); err != nil {
				t.Fatal(err)
			}
			var input LocalInput
			if err := json.Unmarshal(content, &input); err != nil {
				t.Fatal(err)
			}
			collections, err := HydrateLocal(t.Context(), input, time.Now(), Limits{})
			if err != nil {
				t.Fatal(err)
			}
			actual := comparable(t, collections).(map[string]any)
			localDivergence(filepath.Base(name), actual)
			localDivergence(filepath.Base(name), want)
			for collection, rows := range want {
				if !reflect.DeepEqual(actual[collection], rows) {
					reportProjectionDifference(t, collection, actual[collection], rows)
				}
			}
			for collection := range actual {
				if want[collection] == nil {
					t.Errorf("unexpected collection %s", collection)
				}
			}
		})
	}
}

// localDivergence removes accepted differences between the retired JavaScript
// hydrator and native projection: display sequence is assigned by canonical
// convergence, parent rows only gap-fill existing catalog records, and native
// artifact audits use run clocks and derived durations as hosted collection does.
// When unified-session totals enter token_usage_summary, the usage audit identity
// digest differs: JavaScript hashes insertion-ordered keys, while Go hashes the
// sorted keys that hosted collection already persists. Only that digest is masked.
func localDivergence(fixture string, collections map[string]any) {
	for collection, value := range collections {
		values := value.([]any)
		kept := values[:0]
		for _, candidate := range values {
			row := candidate.(map[string]any)
			delete(row, "sequence")
			if collection == "repositories" || collection == "workflows" {
				delete(row, "observedAt")
				delete(row["provenance"].(map[string]any), "observedAt")
			}
			if fixture == "unified-session.json" {
				if row["type"] == "workflow_run_usage" {
					maskUsageDigest(row)
				}
				for _, field := range []string{"duration", "actionMinutes", "timestamp", "observedAt", "adoptionObservedAt"} {
					delete(row, field)
				}
				if provenance, ok := row["provenance"].(map[string]any); ok {
					delete(provenance, "observedAt")
				}
			}
			kept = append(kept, row)
		}
		collections[collection] = kept
	}
}

var usageDigest = regexp.MustCompile(`workflow_run_usage(:|%3A)[0-9a-f]{8}$`)

func maskUsageDigest(row map[string]any) {
	row["id"] = usageDigest.ReplaceAllString(row["id"].(string), "workflow_run_usage${1}digest")
	if provenance, ok := row["provenance"].(map[string]any); ok {
		provenance["sourceId"] = usageDigest.ReplaceAllString(provenance["sourceId"].(string), "workflow_run_usage${1}digest")
	}
}

const localHydrationOracle = `
import { adaptCachedGhAwJsonl, adaptGhAwLogs } from './dashboard/site/src/data/adapters/gh-aw-logs.js';
import { normalize } from './dashboard/site/src/data/normalize/index.js';
import { parseUnifiedSessionDocument } from './dashboard/site/src/data/adapters/unified-session.js';
let content=''; for await (const chunk of process.stdin) content += chunk;
const input = JSON.parse(content);
const envelopes = input.jsonl.trim().split('\n').filter(Boolean).map((line) => JSON.parse(line));
const legacy = [];
for (const artifacts of input.artifacts ?? []) {
  const session = artifacts.files.find((file) => /(^|\/)aw_session\.jsonl$/.test(file.path));
  if (session) {
    const parent = envelopes.find((envelope) => envelope.kind === 'run' && String(envelope.run.run_id) === String(artifacts.run.githubRunId));
    parent.run.cao_unified_session = { version: 1, path: session.path,
      ...parseUnifiedSessionDocument(session.content, session.path, { runId: artifacts.run.githubRunId, attempt: artifacts.run.attempt }) };
  }
  legacy.push({ unified: Boolean(session), observations: adaptGhAwLogs(artifacts).observations });
}
let { observations } = adaptCachedGhAwJsonl(envelopes.map((envelope) => JSON.stringify(envelope)).join('\n'));
for (const artifact of legacy) {
  const additions = artifact.unified
    ? artifact.observations.filter((observation) =>
      ['experiment', 'experiment-assignment', 'grader', 'grader-observation', 'eval', 'eval-observation', 'issue'].includes(observation.kind)
      || observation.kind === 'audit' && ['grader.result', 'eval.result', 'safe_output.result'].includes(observation.data.type))
    : artifact.observations;
  if (!artifact.unified) {
    const facets = new Set(additions.filter((observation) => ['tool', 'domain'].includes(observation.kind))
      .map((observation) => observation.data.runId + ':' + observation.kind));
    observations = observations.filter((observation) => !facets.has(observation.data.runId + ':' + observation.kind));
  }
  observations.push(...additions);
}
const batch = normalize(observations);
for (const [collection, rows] of Object.entries(batch)) {
  if (!rows.length) delete batch[collection];
  rows.sort((a,b) => a.id < b.id ? -1 : a.id > b.id ? 1 : 0);
}
console.log(JSON.stringify(batch));
`
