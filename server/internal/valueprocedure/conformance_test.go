package valueprocedure

import (
	"bytes"
	"context"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

// gitCLISource is a test-only Source over a local clone; production uses reviewed Git transport.
type gitCLISource struct{ dir string }

func (g gitCLISource) git(ctx context.Context, stdin []byte, args ...string) ([]byte, error) {
	cmd := exec.CommandContext(ctx, "git", append([]string{"-C", g.dir}, args...)...) //nolint:gosec // Test-only git oracle over an explicitly selected local clone.
	cmd.Stdin = bytes.NewReader(stdin)
	return cmd.Output()
}

func (g gitCLISource) Tree(ctx context.Context, commit string, prefixes ...string) ([]TreeEntry, error) {
	args := []string{"ls-tree", "-rlz", commit}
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
		size, _ := strconv.Atoi(fields[3])
		entries = append(entries, TreeEntry{Path: path, Mode: fields[0], Kind: fields[1], SHA: fields[2], Size: size})
	}
	return entries, nil
}

func (g gitCLISource) Blob(ctx context.Context, sha string) ([]byte, error) {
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
