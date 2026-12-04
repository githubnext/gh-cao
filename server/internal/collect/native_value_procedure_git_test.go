package collect

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/githubnext/gh-cao/server/internal/model"

	"github.com/githubnext/gh-cao/internal/valueprocedure"
)

func TestValueProcedureGitScope(t *testing.T) {
	root, err := filepath.Abs(".")
	if err != nil {
		t.Fatal(err)
	}
	workspace, err := valueProcedureGitWorkspace(root)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.RemoveAll(workspace) })
	if _, err := newValueProcedureGit(t.Context(), workspace, "another/private-repository"); err == nil {
		t.Fatal("unreviewed value procedure repository admitted")
	}
	git, err := newValueProcedureGit(t.Context(), workspace, dailyFileDietRepository)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := git.Tree(t.Context(), "not-a-commit"); err == nil {
		t.Fatal("mutable tree revision admitted")
	}
	if _, err := git.Tree(t.Context(), testFileDietSHA("a"), "../escape"); err == nil {
		t.Fatal("escaping tree path admitted")
	}
	if _, err := git.FirstParentBefore(t.Context(), testFileDietSHA("a"), time.Now()); err == nil {
		t.Fatal("cutoff resolved without loaded history")
	}
}

func TestValueProcedurePullRequestMergeUsesUniqueFirstParentCommit(t *testing.T) {
	first := valueProcedureCommit{
		sha: testFileDietSHA("a"), parent: testFileDietSHA("b"), at: 100,
		subject: "Merge pull request #42 from org/feature",
	}
	git := &valueProcedureGit{commits: []valueProcedureCommit{
		{sha: testFileDietSHA("c"), parent: testFileDietSHA("d"), at: 200, subject: "Unrelated change (#420)"},
		first,
	}}
	if got, ok := git.PullRequestMerge(42); !ok || got.sha != first.sha || got.parent != first.parent {
		t.Fatalf("merge = %+v, found %v; want exact PR #42 first-parent commit", got, ok)
	}
	git.commits = append(git.commits, valueProcedureCommit{
		sha: testFileDietSHA("e"), parent: testFileDietSHA("f"), at: 300, subject: "Squash title (#42)",
	})
	if _, ok := git.PullRequestMerge(42); ok {
		t.Fatal("ambiguous first-parent PR matches were accepted")
	}
}

// TestValueProcedureGitLiveEdition backfills one published gh-aw-value edition
// through the reviewed transport. Set CAO_VALUE_PROCEDURE_EDITION to
// gh-aw-value's docs/editions/current/schema-feature-coverage.json.
func TestValueProcedureGitLiveEdition(t *testing.T) {
	path := os.Getenv("CAO_VALUE_PROCEDURE_EDITION")
	if path == "" {
		t.Skip("set CAO_VALUE_PROCEDURE_EDITION to run the live reviewed-transport backfill")
	}
	content, err := os.ReadFile(path) //nolint:gosec // Explicitly selected, test-only edition oracle.
	if err != nil {
		t.Fatal(err)
	}
	edition, err := valueprocedure.DecodeReport(content)
	if err != nil {
		t.Fatal(err)
	}
	var ref struct {
		Ref string `json:"ref"`
	}
	if err := json.Unmarshal(content, &ref); err != nil {
		t.Fatal(err)
	}
	root, err := filepath.Abs(".")
	if err != nil {
		t.Fatal(err)
	}
	workspace, err := valueProcedureGitWorkspace(root)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.RemoveAll(workspace) })
	git, err := newValueProcedureGit(t.Context(), workspace, edition.Measurement.Repository)
	if err != nil {
		t.Fatal(err)
	}
	start, _ := time.Parse(time.RFC3339, edition.Start)
	end, _ := time.Parse(time.RFC3339, edition.End)
	if err := git.LoadHistory(t.Context(), ref.Ref, start); err != nil {
		t.Fatal(err)
	}
	// The reviewed declaration is committed in this control repository.
	declaration, err := readValueMeasure(t.Context(), filepath.Join(root, "..", "..", ".."),
		valueMeasureDirectory+edition.Measurement.Workflow+".json")
	if err != nil {
		t.Fatal(err)
	}
	def, digest, err := valueprocedure.ParseDefinition(declaration)
	if err != nil || digest != edition.Measurement.Digest {
		t.Fatalf("declaration digest %s, edition %s, err %v", digest, edition.Measurement.Digest, err)
	}
	evaluator, err := valueprocedure.New(def)
	if err != nil {
		t.Fatal(err)
	}
	began := time.Now()
	weekly, complete, err := valueprocedure.Backfill(t.Context(), git, git, evaluator, ref.Ref, start, end, nil, 1000)
	if err != nil || !complete || len(weekly) != len(edition.Weekly) {
		t.Fatalf("backfill %d readings complete=%v err=%v", len(weekly), complete, err)
	}
	for index, want := range edition.Weekly {
		got := weekly[index]
		if got.At != want.At || got.SHA != want.SHA || got.Value == nil || want.Value == nil || got.Value.String() != want.Value.String() {
			t.Errorf("reading %d: got %+v, edition %+v", index, got, want)
		}
	}
	t.Logf("%d readings reproduced through reviewed transport in %s", len(weekly), time.Since(began).Round(time.Second))

	// Scheduled collection measures a bounded batch per run and resumes from the
	// readings already published in the evidence packet.
	repository, workflow := edition.Measurement.Repository, edition.Measurement.Workflow
	id := valueprocedure.EvidenceID(repository, workflow, def.ID, digest)
	var previous model.Row
	for run := 1; ; run++ {
		readings, err := previousValueReadings(previous, id)
		if err != nil {
			t.Fatal(err)
		}
		resumed, done, err := valueprocedure.Backfill(t.Context(), git, git, evaluator, ref.Ref, start, end, readings, valueMeasureBudget)
		if err != nil {
			t.Fatal(err)
		}
		report := valueprocedure.MeasuredReport(def, digest, repository, workflow, start, end, end, resumed, done)
		envelope, err := valueprocedure.Envelope(report, repository, workflow)
		if err != nil {
			t.Fatal(err)
		}
		encoded, _ := json.Marshal(envelope)
		var decoded struct {
			Packet model.Row `json:"operational_value_evidence"`
		}
		if err := json.Unmarshal(encoded, &decoded); err != nil || decoded.Packet["id"] != id {
			t.Fatalf("run %d packet id %v, want %s (err %v)", run, decoded.Packet["id"], id, err)
		}
		previous = decoded.Packet
		if done {
			for index, want := range edition.Weekly {
				if resumed[index].SHA != want.SHA || resumed[index].Value.String() != want.Value.String() {
					t.Errorf("resumed reading %d: got %+v, edition %+v", index, resumed[index], want)
				}
			}
			t.Logf("resumed backfill completed in %d bounded runs", run)
			return
		}
		if run > len(edition.Weekly) {
			t.Fatal("bounded backfill made no progress")
		}
	}
}
