package cli

import (
	"errors"
	"fmt"
	"io"
	"strings"

	"gopkg.in/yaml.v3"
)

// workflowFrontmatter extracts metadata only; gh aw compile validates the workflow.
func workflowFrontmatter(content string) (map[string]any, error) {
	lines := strings.Split(content, "\n")
	if len(lines) == 0 || strings.TrimSuffix(lines[0], "\r") != "---" {
		return nil, errors.New("failed to parse frontmatter: missing opening delimiter")
	}
	end := 1
	for end < len(lines) && strings.TrimSuffix(lines[end], "\r") != "---" {
		end++
	}
	if end == len(lines) {
		return nil, errors.New("failed to parse frontmatter: missing closing delimiter")
	}
	decoder := yaml.NewDecoder(strings.NewReader(strings.Join(lines[1:end], "\n")))
	var doc yaml.Node
	if err := decoder.Decode(&doc); err != nil {
		return nil, fmt.Errorf("failed to parse frontmatter: %w", err)
	}
	var extra yaml.Node
	if err := decoder.Decode(&extra); err != io.EOF {
		if err == nil {
			err = errors.New("multiple YAML documents")
		}
		return nil, fmt.Errorf("failed to parse frontmatter: %w", err)
	}
	if len(doc.Content) != 1 || doc.Content[0].Kind != yaml.MappingNode {
		return nil, errors.New("failed to parse frontmatter: expected a YAML mapping")
	}
	if err := validateWorkflowYAMLNode(doc.Content[0]); err != nil {
		return nil, fmt.Errorf("failed to parse frontmatter: %w", err)
	}
	var result map[string]any
	if err := doc.Decode(&result); err != nil {
		return nil, fmt.Errorf("failed to parse frontmatter: %w", err)
	}
	return result, nil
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
