package workqueue

import (
	"context"
	"errors"
	"time"
	"unicode/utf8"

	"github.com/githubnext/gh-cao/server/internal/githubapp"
	"github.com/githubnext/gh-cao/server/internal/workqueue/declaration"
)

const (
	workQueueLedgerPath = "work-queue.jsonl"
	maxLedgerBytes      = 8 << 20
)

type Ledger struct {
	Commit  string `json:"commit"`
	Content string `json:"content"`
}

type Snapshot struct {
	Repository  string  `json:"repository"`
	Declaration string  `json:"declaration"`
	Ledger      *Ledger `json:"ledger"`
}

type GitSource interface {
	ResolveRef(context.Context, int64, string, string, string) (string, githubapp.APIResponse, error)
	Tree(context.Context, int64, string, string) ([]githubapp.GitTreeEntry, githubapp.APIResponse, error)
	Blob(context.Context, int64, string, string) ([]byte, githubapp.APIResponse, error)
}

type ReadBudget interface {
	Reserve(context.Context, int64) error
	Observe(context.Context, int64, githubapp.APIResponse, error) error
}

type Resolver struct {
	InstallationFor   func(context.Context, string) (int64, error)
	Source            GitSource
	Budget            ReadBudget
	ControlRepository string
}

// Read returns only the native gh-aw declaration and Git-backed queue ledger.
func (r *Resolver) Read(ctx context.Context, repository string) (*Snapshot, error) {
	ctx, cancel := context.WithTimeout(ctx, 90*time.Second)
	defer cancel()
	if repository == "" {
		repository = r.ControlRepository
	}
	installation, err := r.InstallationFor(ctx, repository)
	if err != nil || installation <= 0 {
		return nil, errors.New("repository GitHub App installation is unavailable")
	}
	config, err := r.readQueueFile(ctx, installation, repository, "HEAD", declaration.Path, declaration.MaxBytes)
	if err != nil || config == nil {
		return nil, err
	}
	settings, err := declaration.Read(config)
	if err != nil || settings == "" {
		return nil, err
	}
	result := &Snapshot{Repository: repository, Declaration: settings}
	if err := r.Budget.Reserve(ctx, installation); err != nil {
		return nil, err
	}
	commit, response, err := r.Source.ResolveRef(ctx, installation, repository, "heads/work-queue", "")
	if err = r.Budget.Observe(ctx, installation, response, err); errors.Is(err, githubapp.ErrNotFound) {
		return result, nil
	} else if err != nil {
		return nil, err
	}
	ledger, err := r.readQueueFile(ctx, installation, repository, commit, workQueueLedgerPath, maxLedgerBytes)
	if err != nil {
		return nil, err
	}
	if ledger == nil {
		return nil, errors.New("the work-queue branch has no ledger")
	}
	result.Ledger = &Ledger{Commit: commit, Content: string(ledger)}
	return result, nil
}

func (r *Resolver) readQueueFile(ctx context.Context, installation int64, repository, ref, path string, maxBytes int64) ([]byte, error) {
	if err := r.Budget.Reserve(ctx, installation); err != nil {
		return nil, err
	}
	entries, response, err := r.Source.Tree(ctx, installation, repository, ref)
	if err = r.Budget.Observe(ctx, installation, response, err); err != nil {
		return nil, err
	}
	for _, entry := range entries {
		if entry.Path != path {
			continue
		}
		if entry.Type != "blob" || (entry.Mode != "100644" && entry.Mode != "100755") ||
			entry.OID == "" || entry.Size < 0 || entry.Size > maxBytes {
			return nil, errors.New("work queue file is not a supported bounded text blob")
		}
		if err := r.Budget.Reserve(ctx, installation); err != nil {
			return nil, err
		}
		content, response, err := r.Source.Blob(ctx, installation, repository, entry.OID)
		if err = r.Budget.Observe(ctx, installation, response, err); err != nil {
			return nil, err
		}
		if int64(len(content)) != entry.Size || !utf8.Valid(content) {
			return nil, errors.New("work queue file failed size or UTF-8 validation")
		}
		// A zero-byte file is still present.
		if content == nil {
			content = []byte{}
		}
		return content, nil
	}
	if response.Truncated {
		return nil, errors.New("work queue file could not be located in the truncated Git tree")
	}
	return nil, nil
}
