package valueprocedure

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"
)

// gitCLISource is a test-only Source over a local clone; production uses reviewed Git transport.
type gitCLISource struct{ dir string }

func (g gitCLISource) git(ctx context.Context, stdin []byte, args ...string) ([]byte, error) {
	cmd := exec.CommandContext(ctx, "git", append([]string{"-C", g.dir}, args...)...) //nolint:gosec // Test-only git oracle over an explicitly selected local clone.
	cmd.Stdin = bytes.NewReader(stdin)
	output, err := cmd.CombinedOutput()
	if err != nil {
		return nil, fmt.Errorf("git %s: %w: %s", strings.Join(args, " "), err, strings.TrimSpace(string(output)))
	}
	return output, nil
}

func (g gitCLISource) Tree(ctx context.Context, commit string, prefixes ...string) ([]TreeEntry, error) {
	args := []string{"ls-tree", "-rz", commit}
	if len(prefixes) > 0 {
		args = append(args, "--")
		for _, prefix := range prefixes {
			args = append(args, ":(literal)"+prefix)
		}
	}
	output, err := g.git(ctx, nil, args...)
	if err != nil {
		return nil, err
	}
	var entries []TreeEntry
	for row := range strings.SplitSeq(strings.TrimSuffix(string(output), "\x00"), "\x00") {
		meta, path, _ := strings.Cut(row, "\t")
		fields := strings.Fields(meta)
		if len(fields) != 3 || path == "" {
			return nil, errors.New("malformed Git tree entry")
		}
		entries = append(entries, TreeEntry{Path: path, Mode: fields[0], Kind: fields[1], SHA: fields[2]})
	}
	return entries, nil
}

func (g gitCLISource) FirstParentBefore(ctx context.Context, tip string, at time.Time) (string, error) {
	output, err := g.git(ctx, nil, "rev-list", "--first-parent", "-1", "--before="+at.Format(time.RFC3339), tip)
	return strings.TrimSpace(string(output)), err
}

func (g gitCLISource) Blob(ctx context.Context, sha string) ([]byte, error) {
	sizeOutput, err := g.git(ctx, nil, "cat-file", "-s", sha)
	if err != nil {
		return nil, err
	}
	size, err := strconv.Atoi(strings.TrimSpace(string(sizeOutput)))
	if err != nil || size < 0 || size > maxBlobBytes {
		return nil, errors.New("unsupported Git blob size")
	}
	return g.git(ctx, nil, "cat-file", "blob", sha)
}

// TestEditionConformance reproduces every weekly reading in the published
// gh-aw-value editions. Set GH_AW_CHECKOUT to a github/gh-aw clone and
// GH_AW_VALUE_EDITIONS to gh-aw-value's docs/editions/current directory.
func TestEditionConformance(t *testing.T) {
	checkout, editions := os.Getenv("GH_AW_CHECKOUT"), os.Getenv("GH_AW_VALUE_EDITIONS")
	if checkout == "" || editions == "" {
		t.Skip("set GH_AW_CHECKOUT and GH_AW_VALUE_EDITIONS to run real-data conformance")
	}
	definitions := map[string]string{
		"daily-file-diet":            `{"version":1,"id":"largest-eligible-go-file-v1","name":"n","unit":"lines","direction":"lower_is_better","evaluator":"git-max-file-lines-v1","config":{"directory":"pkg","suffix":".go","exclude_suffix":"_test.go","weekday":"Friday"}}`,
		"daily-go-test-parallelizer": `{"version":1,"id":"go-test-parallel-first-v1","name":"n","unit":"percent","direction":"higher_is_better","evaluator":"git-go-test-parallel-first-v1","config":{"weekday":"Friday"}}`,
		"schema-feature-coverage":    `{"version":1,"id":"schema-textual-coverage-v1","name":"n","unit":"fields","direction":"higher_is_better","evaluator":"schema-example-coverage-v1","config":{"schema":"pkg/parser/schemas/main_workflow_schema.json","examples":[".github/workflows","schema-demos"]}}`,
	}
	source := gitCLISource{checkout}
	for workflow, raw := range definitions {
		t.Run(workflow, func(t *testing.T) {
			var def Definition
			if err := json.Unmarshal([]byte(raw), &def); err != nil {
				t.Fatal(err)
			}
			evaluator, err := New(def)
			if err != nil {
				t.Fatal(err)
			}
			content, err := os.ReadFile(filepath.Join(editions, workflow+".json")) //nolint:gosec // Explicitly selected, test-only edition oracle.
			if err != nil {
				t.Fatal(err)
			}
			var edition struct {
				Weekly []struct {
					SHA         string   `json:"sha"`
					Value       *float64 `json:"value"`
					LargestFile string   `json:"largest_file"`
				} `json:"weekly"`
			}
			if err := json.Unmarshal(content, &edition); err != nil {
				t.Fatal(err)
			}
			for _, reading := range edition.Weekly {
				got, err := evaluator.Measure(context.Background(), source, reading.SHA)
				if err != nil {
					t.Fatalf("%s: %v", reading.SHA, err)
				}
				if (got.Value == nil) != (reading.Value == nil) || got.Value != nil && *got.Value != *reading.Value ||
					got.LargestFile != reading.LargestFile {
					t.Errorf("%s: got %v %q, edition %v %q", reading.SHA, deref(got.Value), got.LargestFile, deref(reading.Value), reading.LargestFile)
				}
			}
			t.Logf("%d readings reproduced", len(edition.Weekly))
		})
	}
}

func deref(value *float64) any {
	if value == nil {
		return nil
	}
	return *value
}

// TestBackfillConformance natively backfills each published edition from its
// observed tip and reviewed declaration, and must reproduce every weekly
// reading plus the imported evidence packet identity.
func TestBackfillConformance(t *testing.T) {
	checkout, editions := os.Getenv("GH_AW_CHECKOUT"), os.Getenv("GH_AW_VALUE_EDITIONS")
	if checkout == "" || editions == "" {
		t.Skip("set GH_AW_CHECKOUT and GH_AW_VALUE_EDITIONS to run real-data conformance")
	}
	source := gitCLISource{checkout}
	definitions := filepath.Join(editions, "..", "..", "..", ".github", "study", "checked", "definitions")
	for _, workflow := range []string{"daily-file-diet", "daily-go-test-parallelizer", "schema-feature-coverage"} {
		t.Run(workflow, func(t *testing.T) {
			ctx := context.Background()
			content, err := os.ReadFile(filepath.Join(editions, workflow+".json")) //nolint:gosec // Explicitly selected, test-only edition oracle.
			if err != nil {
				t.Fatal(err)
			}
			edition, err := DecodeReport(content)
			if err != nil {
				t.Fatal(err)
			}
			var ref struct {
				Ref string `json:"ref"`
			}
			if err := json.Unmarshal(content, &ref); err != nil {
				t.Fatal(err)
			}
			declaration, err := os.ReadFile(filepath.Join(definitions, workflow+".json")) //nolint:gosec // Explicitly selected, test-only reviewed declaration.
			if err != nil {
				declaration, err = source.git(ctx, nil, "show", ref.Ref+":.github/aw/value/"+workflow+".json")
			}
			if err != nil {
				t.Fatal(err)
			}
			def, digest, err := ParseDefinition(declaration)
			if err != nil || digest != edition.Measurement.Digest {
				t.Fatalf("declaration digest %s, edition %s, err %v", digest, edition.Measurement.Digest, err)
			}
			evaluator, err := New(def)
			if err != nil {
				t.Fatal(err)
			}
			start, _ := parseInstant(edition.Start)
			end, _ := parseInstant(edition.End)
			observed, _ := parseInstant(edition.ObservedAt)
			weekly, complete, err := Backfill(ctx, source, source, evaluator, ref.Ref, start, end, nil, 1000)
			if err != nil || !complete {
				t.Fatalf("backfill complete=%v err=%v", complete, err)
			}
			if len(weekly) != len(edition.Weekly) {
				t.Fatalf("%d readings, edition %d", len(weekly), len(edition.Weekly))
			}
			for index, want := range edition.Weekly {
				got := weekly[index]
				if got.At != want.At || got.SHA != want.SHA || (got.Value == nil) != (want.Value == nil) ||
					got.Value != nil && !sameNumber(*got.Value, *want.Value) {
					t.Errorf("reading %d: got %s %s %v, edition %s %s %v", index, got.At, got.SHA, got.Value, want.At, want.SHA, want.Value)
				}
			}
			repository := edition.Measurement.Repository
			envelope, err := Envelope(MeasuredReport(def, digest, repository, workflow, start, end, observed, weekly, complete), repository, workflow)
			if err != nil {
				t.Fatal(err)
			}
			packet := envelope["operational_value_evidence"].(map[string]any)
			if want := EvidenceID(repository, workflow, edition.Measurement.ID, edition.Measurement.Digest); packet["id"] != want {
				t.Fatalf("packet id %v, imported %s", packet["id"], want)
			}
			t.Logf("%d readings and packet identity reproduced", len(weekly))
		})
	}
}

func sameNumber(a, b json.Number) bool {
	x, errX := a.Float64()
	y, errY := b.Float64()
	return errX == nil && errY == nil && x == y
}
