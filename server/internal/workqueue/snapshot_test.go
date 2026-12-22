package workqueue

import (
	"context"
	"errors"
	"reflect"
	"strings"
	"testing"

	"github.com/githubnext/gh-cao/server/internal/githubapp"
	"github.com/githubnext/gh-cao/server/internal/workqueue/declaration"
)

func TestWorkQueueReadsOnlyDeclaredEvidence(t *testing.T) {
	const settings = `{"pools":{"daily":{"concurrency":2}}}`
	const config = `{"unrelated":"do not return","work_queue":` + settings + `}`
	const ledger = "{\"version\":6,\"operation\":\"checkpoint\"}\nopaque older record\n"
	for _, tt := range []struct {
		name      string
		config    string
		refErr    error
		state     string
		wantErr   bool
		wantCalls []string
	}{
		{"undeclared", `{"strict":true}`, nil, "", false, []string{"tree HEAD", "blob config"}},
		{"invalid declaration", `{"work_queue":null}`, nil, "", true, []string{"tree HEAD", "blob config"}},
		{"uninitialized", config, githubapp.ErrNotFound, "declared", false, []string{"tree HEAD", "blob config", "ref heads/work-queue"}},
		{"initialized", config, nil, "ledger", false, []string{"tree HEAD", "blob config", "ref heads/work-queue", "tree queue-commit", "blob ledger"}},
		{"missing ledger on existing branch", config, nil, "", true, []string{"tree HEAD", "blob config", "ref heads/work-queue", "tree queue-commit"}},
		{"truncated config tree", "", nil, "", true, []string{"tree HEAD"}},
	} {
		t.Run(tt.name, func(t *testing.T) {
			blob := func(path, oid, content string) githubapp.GitTreeEntry {
				return githubapp.GitTreeEntry{Path: path, OID: oid, Type: "blob", Mode: "100644", Size: int64(len(content))}
			}
			source := &workQueueSource{t: t, refErr: tt.refErr, blobs: map[string]string{"config": tt.config, "ledger": ledger}}
			if tt.config != "" {
				source.configEntries = []githubapp.GitTreeEntry{blob(declaration.Path, "config", tt.config)}
			}
			if tt.state == "ledger" {
				source.queueEntries = []githubapp.GitTreeEntry{blob(workQueueLedgerPath, "ledger", ledger)}
			}
			resolver := &Resolver{
				InstallationFor: func(_ context.Context, repo string) (int64, error) {
					if repo != "owner/control" {
						t.Fatalf("unexpected control repository: %q", repo)
					}
					return 42, nil
				},
				Source: source, Budget: allowReads{}, ControlRepository: "owner/control",
			}
			result, err := resolver.Read(context.Background(), "")
			if (err != nil) != tt.wantErr || !reflect.DeepEqual(source.calls, tt.wantCalls) {
				t.Fatalf("snapshot = %+v, error = %v, reads = %v; want error = %v, reads = %v",
					result, err, source.calls, tt.wantErr, tt.wantCalls)
			}
			if tt.state == "" {
				if result != nil {
					t.Fatalf("unexpected snapshot: %+v", result)
				}
				return
			}
			if result == nil || result.Repository != "owner/control" || result.Declaration != settings {
				t.Fatalf("invalid declaration snapshot: %+v", result)
			}
			if tt.state == "ledger" {
				if result.Ledger == nil || result.Ledger.Commit != "queue-commit" || result.Ledger.Content != ledger {
					t.Fatalf("invalid ledger: %+v", result.Ledger)
				}
			} else if result.Ledger != nil {
				t.Fatal("an unpublished branch must not report a ledger")
			}
		})
	}
}

func TestWorkQueueFileBounds(t *testing.T) {
	const config = `{"work_queue":{}}`
	ledger := strings.Repeat("{}\n", declaration.MaxBytes/3+1)
	source := &workQueueSource{t: t,
		configEntries: []githubapp.GitTreeEntry{{Path: declaration.Path, OID: "config", Type: "blob", Mode: "100644", Size: int64(len(config))}},
		queueEntries:  []githubapp.GitTreeEntry{{Path: workQueueLedgerPath, OID: "ledger", Type: "blob", Mode: "100644", Size: int64(len(ledger))}},
		blobs:         map[string]string{"config": config, "ledger": ledger},
	}
	resolver := &Resolver{Source: source, Budget: allowReads{}, ControlRepository: "owner/control",
		InstallationFor: func(context.Context, string) (int64, error) { return 42, nil }}
	result, err := resolver.Read(t.Context(), "")
	if err != nil || result == nil || result.Ledger == nil || result.Ledger.Content != ledger {
		t.Fatalf("expected complete ledger larger than the declaration limit, got error %v", err)
	}

	source.queueEntries[0].Size = maxLedgerBytes + 1
	source.calls = nil
	if _, err := resolver.Read(t.Context(), ""); err == nil || !reflect.DeepEqual(source.calls, []string{"tree HEAD", "blob config", "ref heads/work-queue", "tree queue-commit"}) {
		t.Fatalf("expected oversized ledger rejection before blob read, got %v, %v", source.calls, err)
	}
	source.configEntries[0].Size = declaration.MaxBytes + 1
	source.calls = nil
	if _, err := resolver.Read(t.Context(), ""); err == nil || !reflect.DeepEqual(source.calls, []string{"tree HEAD"}) {
		t.Fatalf("expected oversized declaration rejection before blob read, got %v, %v", source.calls, err)
	}
}

func TestWorkQueueReadsSelectedRepository(t *testing.T) {
	config := `{"work_queue":{}}`
	source := &workQueueSource{t: t, repo: "owner/target", refErr: githubapp.ErrNotFound,
		configEntries: []githubapp.GitTreeEntry{{Path: declaration.Path, OID: "config", Type: "blob", Mode: "100644", Size: int64(len(config))}},
		blobs:         map[string]string{"config": config}}
	resolver := &Resolver{Source: source, Budget: allowReads{}, ControlRepository: "owner/control",
		InstallationFor: func(_ context.Context, repository string) (int64, error) {
			if repository != "owner/target" {
				t.Fatalf("unexpected installation lookup for %q", repository)
			}
			return 42, nil
		}}
	snapshot, err := resolver.Read(t.Context(), "owner/target")
	if err != nil || snapshot == nil || snapshot.Repository != "owner/target" {
		t.Fatalf("snapshot = %+v, error = %v", snapshot, err)
	}
}

type workQueueSource struct {
	t                           *testing.T
	repo                        string
	refErr                      error
	calls                       []string
	configEntries, queueEntries []githubapp.GitTreeEntry
	blobs                       map[string]string
}

type allowReads struct{}

func (allowReads) Reserve(context.Context, int64) error { return nil }
func (allowReads) Observe(_ context.Context, _ int64, _ githubapp.APIResponse, err error) error {
	return err
}

func (s *workQueueSource) record(installation int64, repo, call string) {
	s.t.Helper()
	expected := s.repo
	if expected == "" {
		expected = "owner/control"
	}
	if installation != 42 || repo != expected {
		s.t.Fatalf("unexpected scope: %d %q", installation, repo)
	}
	s.calls = append(s.calls, call)
}

func (s *workQueueSource) ResolveRef(_ context.Context, installation int64, repo, ref, _ string) (string, githubapp.APIResponse, error) {
	s.record(installation, repo, "ref "+ref)
	return "queue-commit", githubapp.APIResponse{}, s.refErr
}

func (s *workQueueSource) Tree(_ context.Context, installation int64, repo, ref string) ([]githubapp.GitTreeEntry, githubapp.APIResponse, error) {
	s.record(installation, repo, "tree "+ref)
	switch ref {
	case "HEAD":
		return s.configEntries, githubapp.APIResponse{Truncated: s.configEntries == nil}, nil
	case "queue-commit":
		return s.queueEntries, githubapp.APIResponse{}, nil
	default:
		return nil, githubapp.APIResponse{}, errors.New("unexpected tree ref")
	}
}

func (s *workQueueSource) Blob(_ context.Context, installation int64, repo, oid string) ([]byte, githubapp.APIResponse, error) {
	s.record(installation, repo, "blob "+oid)
	return []byte(s.blobs[oid]), githubapp.APIResponse{}, nil
}
