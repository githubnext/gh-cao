package simulator

import (
	"context"
	"strconv"
	"strings"

	"github.com/githubnext/gh-cao/server/internal/collectnative"
)

type traceService struct{ scenario Scenario }

// NewTraceService selects in-process synthetic UAS acquisition. It shares the
// fake REST API's generator but performs no HTTP, credential or quota operations.
func NewTraceService(scenario Scenario) (collectnative.TraceService, error) {
	scenario.defaults()
	if err := scenario.Validate(); err != nil {
		return nil, err
	}
	if scenario.History == nil {
		return nil, collectnative.ErrUnsupported
	}
	return traceService{scenario: scenario}, nil
}

func (s traceService) run(identity collectnative.Identity) (int, HistoricalRun, error) {
	name, found := strings.CutPrefix(identity.Repository, "simulator/repo-")
	if !found || identity.Validate() != nil {
		return 0, HistoricalRun{}, collectnative.ErrIdentity
	}
	index, err := s.scenario.historyRepository(name)
	if err != nil || identity.Repository != repositoryName(index-1) ||
		index == 1 && (s.scenario.DeleteRepositories || s.scenario.RemoveRepositories || s.scenario.RenameRepositories) {
		return 0, HistoricalRun{}, collectnative.ErrIdentity
	}
	offset, ok := historyRunOffset(strconv.FormatInt(identity.RunID, 10), index,
		s.scenario.History.Days*s.scenario.History.RunsPerDay)
	if !ok {
		return 0, HistoricalRun{}, collectnative.ErrIdentity
	}
	run, ok := s.scenario.HistoricalRun(index-1, offset).exactAttempt(strconv.Itoa(identity.Attempt))
	if !ok {
		return 0, HistoricalRun{}, collectnative.ErrIdentity
	}
	return index, run, nil
}

func (s traceService) DiscoverTraces(ctx context.Context, run collectnative.Run, visit func(collectnative.TraceReference) error) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	index, historical, err := s.run(run.Identity)
	if err != nil {
		return err
	}
	// Match REST's run-scoped artifact listing. The collector, not the
	// transport, verifies the producing attempt from aw_info.json.
	if _, _, expired := s.scenario.historyArtifactTimes(historical.firstAttempt()); expired {
		return nil
	}
	if err := visit(collectnative.TraceReference{Identity: run.Identity, Key: strconv.FormatInt(run.RunID, 10), Source: "usage"}); err != nil {
		return err
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	if receipt, exists := s.scenario.historyReceiptArtifact(index, historical); exists {
		return visit(collectnative.TraceReference{Identity: run.Identity, Key: strconv.FormatInt(receipt.id, 10), Source: receipt.name})
	}
	return nil
}

func (s traceService) DownloadTrace(ctx context.Context, reference collectnative.TraceReference) (collectnative.TraceBundle, error) {
	if err := ctx.Err(); err != nil {
		return collectnative.TraceBundle{}, err
	}
	index, run, err := s.run(reference.Identity)
	if err != nil {
		return collectnative.TraceBundle{}, err
	}
	artifact := usageHistoryArtifact(run)
	if reference.Source == historyReceiptName {
		var exists bool
		if artifact, exists = s.scenario.historyReceiptArtifact(index, run); !exists {
			return collectnative.TraceBundle{}, collectnative.ErrIdentity
		}
	}
	if reference.Source != artifact.name || reference.Key != strconv.FormatInt(artifact.id, 10) {
		return collectnative.TraceBundle{}, collectnative.ErrIdentity
	}
	if _, _, expired := s.scenario.historyArtifactTimes(run.firstAttempt()); expired {
		return collectnative.TraceBundle{}, errHistoryArtifactExpired
	}
	var files map[string][]byte
	if artifact.kind != "" {
		files = artifact.receiptFiles(reference.Repository, run)
	} else if files, err = historyUsageFiles(reference.Repository, run.firstAttempt(), s.scenario.Seed); err != nil {
		return collectnative.TraceBundle{}, err
	}
	size := 0
	for _, content := range files {
		size += len(content)
	}
	if err := ctx.Err(); err != nil {
		return collectnative.TraceBundle{}, err
	}
	return collectnative.TraceBundle{Reference: reference, Files: files, AcquiredBytes: size}, nil
}
