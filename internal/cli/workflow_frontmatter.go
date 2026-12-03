package cli

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"gopkg.in/yaml.v3"
)

// workflowFrontmatter uses gh-aw for metadata; the YAML check only rejects
// ambiguous input before invoking the parser.
func workflowFrontmatter(ctx context.Context, gh ghExecutor, content, workflowPath string) (_ map[string]any, resultErr error) {
	if err := validateWorkflowFrontmatter(content); err != nil {
		return nil, err
	}
	if _, err := requireGHAW(ctx, gh); err != nil {
		return nil, err
	}
	file, err := os.CreateTemp(".", ".cao-workflow-*.md")
	if err != nil {
		return nil, fmt.Errorf("create private workflow parse file: %w", err)
	}
	defer func() {
		if err := os.Remove(file.Name()); err != nil {
			resultErr = errors.Join(resultErr, fmt.Errorf("remove private workflow parse file: %w", err))
		}
	}()
	if _, err := io.WriteString(file, content); err != nil {
		return nil, errors.Join(fmt.Errorf("write workflow parse file: %w", err), file.Close())
	}
	if err := file.Close(); err != nil {
		return nil, fmt.Errorf("close workflow parse file: %w", err)
	}
	stdout, stderr, err := gh(ctx, "aw", "parse", file.Name(), "--base-dir", filepath.Dir(workflowPath))
	if err != nil {
		return nil, commandError("gh aw parse failed; install github/gh-aw "+minimumGHAWVersion+" or newer with parse support and ensure workflow imports are available", stderr, err)
	}
	value, err := nativeDecodeJSON([]byte(stdout))
	if err != nil {
		return nil, fmt.Errorf("gh aw parse returned invalid JSON: %w", err)
	}
	result, ok := value.(map[string]any)
	if !ok {
		return nil, errors.New("gh aw parse returned invalid metadata: expected a JSON object")
	}
	return result, nil
}

func validateWorkflowFrontmatter(content string) error {
	lines := strings.Split(content, "\n")
	if len(lines) == 0 || strings.TrimSuffix(lines[0], "\r") != "---" {
		return errors.New("failed to parse frontmatter: missing opening delimiter")
	}
	end := 1
	for end < len(lines) && strings.TrimSuffix(lines[end], "\r") != "---" {
		end++
	}
	if end == len(lines) {
		return errors.New("failed to parse frontmatter: missing closing delimiter")
	}
	decoder := yaml.NewDecoder(strings.NewReader(strings.Join(lines[1:end], "\n")))
	var doc yaml.Node
	if err := decoder.Decode(&doc); err != nil {
		return fmt.Errorf("failed to parse frontmatter: %w", err)
	}
	var extra yaml.Node
	if err := decoder.Decode(&extra); err != io.EOF {
		if err == nil {
			err = errors.New("multiple YAML documents")
		}
		return fmt.Errorf("failed to parse frontmatter: %w", err)
	}
	if len(doc.Content) != 1 || doc.Content[0].Kind != yaml.MappingNode {
		return errors.New("failed to parse frontmatter: expected a YAML mapping")
	}
	if err := validateWorkflowYAMLNode(doc.Content[0]); err != nil {
		return fmt.Errorf("failed to parse frontmatter: %w", err)
	}
	return nil
}

func validateWorkflowYAMLNode(node *yaml.Node) error {
	if node.Kind == yaml.MappingNode {
		seen := map[string]bool{}
		for i := 0; i < len(node.Content); i += 2 {
			key := node.Content[i]
			if key.Kind != yaml.ScalarNode || key.Tag != "!!str" {
				return errors.New("mapping keys must be strings; YAML merge keys are not supported")
			}
			if seen[key.Value] {
				return fmt.Errorf("duplicate mapping key %q", key.Value)
			}
			seen[key.Value] = true
		}
	}
	for _, child := range node.Content {
		if err := validateWorkflowYAMLNode(child); err != nil {
			return err
		}
	}
	return nil
}
