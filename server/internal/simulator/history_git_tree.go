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

	// All commits in this history share the existing lock-file snapshot. Its
	// ancestors are themselves addressable tree objects. No history scan or
	// new draw is needed to serve any of these objects.
	path := strings.Split(historyWorkflowPath, "/")
	source := historyWorkflowSource(index)
	trees := []string{historyCommitTreeSHA(index)}
	for i := 1; i < len(path); i++ {
		trees = append(trees, historyGitSubtreeSHA(strings.Join(path[:i], "/"), source))
	}
	// GitHub resolves a ref name in place of a tree SHA. The synthetic history
	// has one branch, so only HEAD and that branch name address its root tree;
	// no other selector is invented.
	sha := parts[0]
	if sha == "HEAD" || sha == historyDefaultBranch {
		sha = trees[0]
	}
	depth := slices.Index(trees, sha)
	if depth < 0 {
		writeNotFound(writer)
		return
	}

	// GitHub enables recursion by the presence of the parameter, including
	// recursive=0. Without it paths are direct children of the selected tree.
	end := depth + 1
	if request.URL.Query().Has("recursive") {
		end = len(path)
	}
	base := "https://api.github.com/repos/" + repository + "/git/"
	entries := make([]historyGitTreeEntry, 0, end-depth)
	for i := depth; i < end; i++ {
		entry := historyGitTreeEntry{Path: strings.Join(path[depth:i+1], "/")}
		if i+1 < len(path) {
			entry.Mode, entry.Type, entry.SHA = "040000", "tree", trees[i+1]
			entry.URL = base + "trees/" + entry.SHA
		} else {
			entry.Mode, entry.Type = "100644", "blob"
			entry.SHA = historyBlobSHA(source)
			entry.Size = new(len(source))
			entry.URL = base + "blobs/" + entry.SHA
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
	return historyGitObjectSHA("history-tree", historyWorkflowPath, historyWorkflowSource(index))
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
