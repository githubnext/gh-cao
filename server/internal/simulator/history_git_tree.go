package simulator

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"net/http"
	"slices"
	"strings"
)

type historyGitTreeEntry struct {
	Path string `json:"path"`
	Mode string `json:"mode"`
	Type string `json:"type"`
	SHA  string `json:"sha"`
	Size *int   `json:"size,omitempty"`
	URL  string `json:"url"`
}

func (s Scenario) serveHistoryGitTree(writer http.ResponseWriter, request *http.Request, repository string, parts []string) {
	writer.Header().Set("Content-Type", "application/json")
	index, ok := s.historyGitRepository(repository)
	if len(parts) != 1 || !ok {
		writeNotFound(writer)
		return
	}
	if request.Method != http.MethodGet {
		writer.Header().Set("Allow", http.MethodGet)
		writeHistoryRunsError(writer, http.StatusMethodNotAllowed, "Method Not Allowed")
		return
	}

	base := "https://api.github.com/repos/" + repository + "/git/"
	// GitHub resolves a commit SHA in place of a tree SHA. Only the
	// work-queue branch and the control repository's memory branches are side
	// branches; their commits address trees holding the published files.
	for _, campaign := range historyMemoryCampaigns {
		if files, commit := s.historyMemoryBranch(index, campaign); files != nil && parts[0] == commit {
			s.writeHistoryGitTree(writer, request, base, s.historyMemoryTreeSHA(index, campaign), historyMemoryNodes(files), "", true)
			return
		}
	}

	if ledger, commit := s.historyWorkQueueBranch(index); ledger != nil && parts[0] == commit {
		s.writeHistoryGitTree(writer, request, base, historyWorkQueueTreeSHA(index), []historyGitNode{{
			path: historyWorkQueueLedger, sha: historyBlobSHA(string(ledger)), size: len(ledger)}}, "", true)
		return
	}

	// All commits in this history share the existing lock-file snapshot and
	// aw.json. Their ancestors are themselves addressable tree objects. No
	// history scan or new draw is needed to serve any of these objects.
	path := strings.Split(historyWorkflowPath, "/")
	snapshot := historyTreeSnapshot(index)
	trees := []string{historyCommitTreeSHA(index)}
	for i := 1; i < len(path); i++ {
		trees = append(trees, historyGitSubtreeSHA(strings.Join(path[:i], "/"), snapshot))
	}
	// GitHub resolves a ref name in place of a tree SHA. The synthetic history
	// has one default branch, so only HEAD and that branch name address its
	// root tree; no other selector is invented.
	sha := parts[0]
	if sha == "HEAD" || sha == historyDefaultBranch {
		sha = trees[0]
	}
	depth := slices.Index(trees, sha)
	if depth < 0 {
		writeNotFound(writer)
		return
	}

	nodes := make([]historyGitNode, 0, len(path)+1)
	for i := 1; i < len(path); i++ {
		nodes = append(nodes, historyGitNode{path: strings.Join(path[:i], "/"), sha: trees[i], dir: true})
	}
	source, config := historyWorkflowSource(index), string(historyAwConfig(index))
	nodes = append(nodes,
		historyGitNode{path: historyWorkflowPath, sha: historyBlobSHA(source), size: len(source)},
		historyGitNode{path: historyAwConfigPath, sha: historyBlobSHA(config), size: len(config)})
	// GitHub enables recursion by the presence of the parameter, including
	// recursive=0. Without it paths are direct children of the selected tree.
	s.writeHistoryGitTree(writer, request, base, sha, nodes, strings.Join(path[:depth], "/"), request.URL.Query().Has("recursive"))
}

// historyGitNode is one object of the synthetic snapshot addressed by its full
// path from the root tree.
type historyGitNode struct {
	path string
	sha  string
	size int
	dir  bool
}

// writeHistoryGitTree lists the nodes under prefix, relative to it, either as
// direct children or recursively.
func (s Scenario) writeHistoryGitTree(writer http.ResponseWriter, request *http.Request, base, sha string, nodes []historyGitNode, prefix string, recursive bool) {
	entries := make([]historyGitTreeEntry, 0, len(nodes))
	for _, node := range nodes {
		relative := node.path
		if prefix != "" {
			var under bool
			if relative, under = strings.CutPrefix(node.path, prefix+"/"); !under {
				continue
			}
		}
		if !recursive && strings.Contains(relative, "/") {
			continue
		}
		entry := historyGitTreeEntry{Path: relative, SHA: node.sha}
		if node.dir {
			entry.Mode, entry.Type, entry.URL = "040000", "tree", base+"trees/"+node.sha
		} else {
			entry.Mode, entry.Type, entry.URL, entry.Size = "100644", "blob", base+"blobs/"+node.sha, new(node.size)
		}
		entries = append(entries, entry)
	}
	body, err := json.Marshal(struct {
		SHA       string                `json:"sha"`
		URL       string                `json:"url"`
		Tree      []historyGitTreeEntry `json:"tree"`
		Truncated bool                  `json:"truncated"`
	}{SHA: sha, URL: base + "trees/" + sha, Tree: entries})
	if err != nil {
		writeHistoryRunsError(writer, http.StatusInternalServerError, "Invalid synthetic Git tree")
		return
	}
	writeConditionalJSON(writer, request, body)
}

// Preserve the fixture identity returned by the Git commit route. These are
// synthetic object IDs rather than Git wire-format hashes.
func historyCommitTreeSHA(index int) string {
	return historyGitObjectSHA("history-tree", historyWorkflowPath, historyTreeSnapshot(index))
}

// historyTreeSnapshot is the content every default-branch tree identity covers:
// the compiled lock file and the aw.json beside it.
func historyTreeSnapshot(index int) string {
	return historyWorkflowSource(index) + "\x00" + string(historyAwConfig(index))
}

func historyGitSubtreeSHA(path, source string) string {
	return historyGitObjectSHA("history-subtree", path, source)
}

func historyBlobSHA(source string) string {
	return historyGitObjectSHA("history-blob", "", source)
}

func historyGitObjectSHA(kind, path, content string) string {
	sum := sha256.Sum256([]byte(kind + "\x00" + path + "\x00" + content))
	return hex.EncodeToString(sum[:20])
}
