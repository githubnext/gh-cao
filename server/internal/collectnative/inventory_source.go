package collectnative

import (
	"context"
	"errors"
	"fmt"
	"sort"
	"strings"
)

// InventorySource reads a control repository using its App installation and
// the shared quota service. It is scoped to one build, not shared across calls.
type InventorySource struct {
	GitHub         GitHub
	Repository     string
	InstallationID int64
	revision       string
	files          map[string]string
}

func (s *InventorySource) ValidateCommit(ctx context.Context, revision string) error {
	if !coordinate.MatchString(s.Repository) || s.InstallationID <= 0 || !inventorySHA.MatchString(revision) {
		return ErrIdentity
	}
	content, _, _, err := s.GitHub.get(ctx, s.InstallationID, "repos/"+s.Repository+"/git/commits/"+revision)
	if err != nil {
		return err
	}
	var commit struct {
		SHA  string `json:"sha"`
		Tree struct {
			SHA string `json:"sha"`
		} `json:"tree"`
	}
	if err := decode(content, &commit); err != nil || commit.SHA != revision || !inventorySHA.MatchString(commit.Tree.SHA) {
		return errors.New("invalid inventory source commit")
	}
	content, _, _, err = s.GitHub.get(ctx, s.InstallationID, "repos/"+s.Repository+"/git/trees/"+commit.Tree.SHA+"?recursive=1")
	if err != nil {
		return err
	}
	var tree struct {
		SHA       string `json:"sha"`
		Truncated bool   `json:"truncated"`
		Tree      []struct {
			Path string `json:"path"`
			Type string `json:"type"`
			Mode string `json:"mode"`
		} `json:"tree"`
	}
	if err := decode(content, &tree); err != nil || tree.SHA != commit.Tree.SHA || tree.Tree == nil {
		return errors.New("invalid inventory source tree")
	}
	if tree.Truncated || len(tree.Tree) > InventoryMaxRows {
		return ErrCapacity
	}
	files := map[string]string{}
	for _, entry := range tree.Tree {
		if !inventoryObjectPath(entry.Path) {
			return ErrIdentity
		}
		if entry.Type == "blob" {
			if _, duplicate := files[entry.Path]; duplicate {
				return errors.New("duplicate inventory source path")
			}
			files[entry.Path] = entry.Mode
		}
	}
	s.files, s.revision = files, revision
	return nil
}

func (s *InventorySource) ReadFile(ctx context.Context, revision, name string) ([]byte, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if revision != s.revision || !inventorySHA.MatchString(revision) || !inventoryObjectPath(name) {
		return nil, ErrIdentity
	}
	if mode := s.files[name]; mode != "100644" && mode != "100755" {
		return nil, fmt.Errorf("inventory source requires a regular committed file: %s", name)
	}
	return s.GitHub.inventoryContent(ctx, s.InstallationID, s.Repository, name, revision)
}

func (s *InventorySource) ListFiles(ctx context.Context, revision, prefix string) ([]string, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if revision != s.revision || !inventorySHA.MatchString(revision) || !inventoryObjectPath(prefix) {
		return nil, ErrIdentity
	}
	var names []string
	for name := range s.files {
		if name == prefix || strings.HasPrefix(name, prefix+"/") {
			names = append(names, name)
		}
	}
	sort.Strings(names)
	return names, nil
}
