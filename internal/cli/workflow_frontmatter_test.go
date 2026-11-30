package cli

import (
	"strings"
	"testing"
)

func TestWorkflowFrontmatter(t *testing.T) {
	for _, tt := range []struct {
		name, content string
		valid         bool
	}{
		{"mapping", workflowDispatchFixture, true},
		{"CRLF", strings.ReplaceAll(workflowDispatchFixture, "\n", "\r\n"), true},
		{"body delimiters ignored", standaloneFixture + "---\nbody\n", true},
		{"alias", "---\ndefaults: &values {required: true}\non: {workflow_dispatch: {inputs: {target_repo: *values}}}\n---\n", true},
		{"missing open", "text\n---\nif: true\n---\n", false},
		{"indented open", " ---\nif: true\n---\n", false},
		{"missing close", "---\nif: true\n", false},
		{"indented close", "---\nif: true\n ---\n", false},
		{"empty", "---\n---\n", false},
		{"sequence", "---\n- a\n---\n", false},
		{"invalid yaml", "---\nimports: [\n---\n", false},
		{"duplicate root", "---\non: {}\non: {}\n---\n", false},
		{"duplicate nested", "---\non: {workflow_dispatch: {inputs: {x: {required: true, required: false}}}}\n---\n", false},
		{"merge", "---\ndefaults: &defaults {role: standalone}\nimports: [{uses: shared/control.md, with: {<<: *defaults}}]\n---\n", false},
		{"non-string key", "---\ntrue: value\n---\n", false},
		{"extra document", "---\non: {}\n...\nother: value\n---\n", false},
	} {
		t.Run(tt.name, func(t *testing.T) {
			_, err := workflowFrontmatter(tt.content)
			if (err == nil) != tt.valid {
				t.Fatalf("valid=%v error=%v", tt.valid, err)
			}
		})
	}
}

func TestVerifyStandaloneFrontmatterFailsClosed(t *testing.T) {
	for _, tt := range []struct {
		name, source string
		valid        bool
	}{
		{"ordinary", standaloneFixture, true},
		{"expression", strings.Replace(standaloneFixture, "if: needs.pre_activation.outputs.cao_authorized == 'true'", `if: "${{ needs.pre_activation.outputs.cao_authorized == 'true' }}"`, 1), true},
		{"unclosed expression", strings.Replace(standaloneFixture, "if: needs.pre_activation.outputs.cao_authorized == 'true'", `if: "${{ needs.pre_activation.outputs.cao_authorized == 'true'"`, 1), false},
		{"duplicate control import", strings.Replace(standaloneFixture, "---\nReport.", "  - uses: shared/control.md\n    with: {role: worker, workflow: other}\n---\nReport.", 1), false},
		{"duplicate gate", strings.Replace(standaloneFixture, "imports:", "if: true\nimports:", 1), false},
	} {
		t.Run(tt.name, func(t *testing.T) {
			t.Chdir(t.TempDir())
			installWorkflowFixture(t, tt.source)
			err := verifyStandaloneWorkflow(".github/workflows/daily-repo-status.md", "daily-repo-status")
			if (err == nil) != tt.valid {
				t.Fatalf("valid=%v error=%v", tt.valid, err)
			}
		})
	}
}
