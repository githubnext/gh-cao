package collect

import (
	"bytes"
	"context"
	"errors"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/githubnext/gh-cao/internal/valueprocedure"
)

const (
	valueProcedureTreeRows   = 200000
	valueProcedureBlobBytes  = 32 << 20
	valueProcedureHistoryLag = 30 * 24 * time.Hour
)

type valueProcedureCommit struct {
	sha     string
	parent  string
	at      int64
	subject string
}

// valueProcedureGit is the reviewed immutable Git transport for gh-aw-value
// procedures. First-parent history is read from a commit-only clone; trees and
// selected blobs come from a separate blob-filtered clone so shallow tree
// fetches never truncate the history used to choose cutoff commits.
type valueProcedureGit struct {
	history *nativeFileDietGit
	objects *nativeFileDietGit
	commits []valueProcedureCommit
	trees   map[string]bool
	blobs   map[string]bool
}

var (
	_                       valueprocedure.Source     = (*valueProcedureGit)(nil)
	_                       valueprocedure.History    = (*valueProcedureGit)(nil)
	_                       valueprocedure.Prefetcher = (*valueProcedureGit)(nil)
	valueProcedurePRSubject                           = regexp.MustCompile(`(?i)(?:pull request #|\(#)([0-9]+)\)?(?:\s|$)`)
)

func newValueProcedureGit(ctx context.Context, workspace, repository string) (*valueProcedureGit, error) {
	if repository != dailyFileDietRepository {
		return nil, errors.New("unreviewed value procedure Git repository")
	}
	history, err := initReviewedGit(ctx, filepath.Join(workspace, "history"), repository)
	if err != nil {
		return nil, err
	}
	objects, err := initReviewedGit(ctx, filepath.Join(workspace, "objects"), repository)
	if err != nil {
		return nil, err
	}
	return &valueProcedureGit{history: history, objects: objects, trees: map[string]bool{}, blobs: map[string]bool{}}, nil
}

// Tip resolves the remote default branch to an immutable commit.
func (g *valueProcedureGit) Tip(ctx context.Context) (string, error) {
	output, err := g.history.run(ctx, nil, "ls-remote", "origin", "HEAD")
	if err != nil {
		return "", err
	}
	sha, _, _ := strings.Cut(strings.TrimSpace(string(output)), "\t")
	if !validFileDietSHA(sha) {
		return "", errors.New("value procedure default branch lacks an immutable tip")
	}
	return sha, nil
}

// LoadHistory reads first-parent commits of tip back past start.
func (g *valueProcedureGit) LoadHistory(ctx context.Context, tip string, start time.Time) error {
	if !validFileDietSHA(tip) {
		return errors.New("invalid immutable value procedure tip")
	}
	since := start.Add(-valueProcedureHistoryLag).UTC().Format(time.RFC3339)
	if _, err := g.history.run(ctx, nil, "fetch", "--quiet", "--no-tags", "--no-write-fetch-head",
		"--filter=tree:0", "--shallow-since="+since, "origin", tip); err != nil {
		return err
	}
	if err := fileDietGitWorkspaceWithinBudget(g.history.dir); err != nil {
		return err
	}
	output, err := g.history.run(ctx, nil, "log", "--first-parent", "--format=%H%x20%P%x20%ct%x20%s", tip)
	if err != nil {
		return err
	}
	commits := []valueProcedureCommit{}
	for line := range strings.SplitSeq(strings.TrimSpace(string(output)), "\n") {
		fields := strings.SplitN(line, " ", 4)
		if len(fields) != 4 || !validFileDietSHA(fields[0]) {
			return errors.New("invalid value procedure first-parent history")
		}
		seconds, parseErr := strconv.ParseInt(fields[2], 10, 64)
		if parseErr != nil {
			return errors.New("invalid value procedure first-parent history")
		}
		parent := ""
		if parents := strings.Fields(fields[1]); len(parents) > 0 {
			if !validFileDietSHA(parents[0]) {
				return errors.New("invalid value procedure first-parent parent")
			}
			parent = parents[0]
		}
		commits = append(commits, valueProcedureCommit{
			sha: fields[0], parent: parent, at: seconds, subject: fields[3],
		})
	}
	if len(commits) == 0 || commits[0].sha != tip {
		return errors.New("value procedure history does not start at its tip")
	}
	g.commits = commits
	return nil
}

// PullRequestMerge resolves a PR only when exactly one loaded first-parent
// commit names its number. The returned parent is the merge's actual first
// parent, not the PR's potentially stale base-branch field.
func (g *valueProcedureGit) PullRequestMerge(number int64) (valueProcedureCommit, bool) {
	var match valueProcedureCommit
	count := 0
	for _, commit := range g.commits {
		parts := valueProcedurePRSubject.FindStringSubmatch(commit.subject)
		if len(parts) != 2 || parts[1] != strconv.FormatInt(number, 10) || commit.parent == "" {
			continue
		}
		match = commit
		count++
	}
	return match, count == 1
}

// FirstParentBefore mirrors `git rev-list --first-parent -1 --before=at tip`
// over the loaded history.
func (g *valueProcedureGit) FirstParentBefore(_ context.Context, tip string, at time.Time) (string, error) {
	if len(g.commits) == 0 || g.commits[0].sha != tip {
		return "", errors.New("value procedure history is not loaded for this tip")
	}
	for _, commit := range g.commits {
		if commit.at <= at.Unix() {
			return commit.sha, nil
		}
	}
	return "", nil
}

func (g *valueProcedureGit) Tree(ctx context.Context, commit string, prefixes ...string) ([]valueprocedure.TreeEntry, error) {
	if !validFileDietSHA(commit) || len(prefixes) > 8 {
		return nil, errors.New("unreviewed value procedure Git tree scope")
	}
	if !g.trees[commit] {
		if err := g.objects.fetch(ctx, []string{commit}, false); err != nil {
			return nil, err
		}
		g.trees[commit] = true
	}
	args := []string{"ls-tree", "-r", "-z", commit}
	if len(prefixes) > 0 {
		args = append(args, "--")
		for _, prefix := range prefixes {
			if prefix == "" || strings.HasPrefix(prefix, "/") || strings.Contains(prefix, "..") || strings.ContainsRune(prefix, 0) {
				return nil, errors.New("unreviewed value procedure Git path")
			}
			args = append(args, ":(literal)"+prefix)
		}
	}
	output, err := g.objects.run(ctx, nil, args...)
	if err != nil {
		return nil, err
	}
	rows, err := parseFileDietTree(output, "", valueProcedureTreeRows)
	if err != nil {
		return nil, err
	}
	entries := make([]valueprocedure.TreeEntry, 0, len(rows))
	for _, row := range rows {
		if len(prefixes) > 0 && !underValueProcedurePrefix(row.path, prefixes) {
			return nil, errors.New("out-of-scope value procedure Git tree")
		}
		entries = append(entries, valueprocedure.TreeEntry{Path: row.path, Mode: row.mode, Kind: row.kind, SHA: row.sha})
	}
	return entries, nil
}

func underValueProcedurePrefix(path string, prefixes []string) bool {
	for _, prefix := range prefixes {
		if path == prefix || strings.HasPrefix(path, prefix+"/") {
			return true
		}
	}
	return false
}

func (g *valueProcedureGit) Prefetch(ctx context.Context, shas []string) error {
	var missing []string
	for _, sha := range shas {
		if !g.blobs[sha] {
			missing = append(missing, sha)
		}
	}
	if len(missing) == 0 {
		return nil
	}
	if err := g.objects.fetch(ctx, missing, true); err != nil {
		return err
	}
	for _, sha := range missing {
		g.blobs[sha] = true
	}
	return nil
}

func (g *valueProcedureGit) Blob(ctx context.Context, sha string) ([]byte, error) {
	if err := g.Prefetch(ctx, []string{sha}); err != nil {
		return nil, err
	}
	content, err := g.objects.blob(ctx, sha, valueProcedureBlobBytes)
	if err != nil {
		return nil, err
	}
	return bytes.Clone(content), nil
}

func valueProcedureGitWorkspace(root string) (string, error) {
	if root == "" {
		return "", errors.New("value procedure requires a private catalog workspace")
	}
	info, err := os.Lstat(root)
	if err != nil || !info.IsDir() || info.Mode()&os.ModeSymlink != 0 {
		return "", errors.New("value procedure catalog workspace is unsafe")
	}
	return os.MkdirTemp(root, ".cao-value-procedure-")
}
