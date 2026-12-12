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
	run := s.scenario.HistoricalRun(index-1, offset)
	if _, ok := run.exactAttempt(strconv.Itoa(identity.Attempt)); !ok {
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
	for _, artifact := range s.scenario.historyRunArtifacts(index, historical) {
		if _, _, expired := s.scenario.historyArtifactTimes(artifact.run); expired {
			continue
		}
		if err := visit(collectnative.TraceReference{Identity: run.Identity, Key: strconv.FormatInt(artifact.id, 10), Source: artifact.name}); err != nil {
			return err
		}
		if err := ctx.Err(); err != nil {
			return err
		}
	}
	return nil
}

func (s traceService) DownloadTrace(ctx context.Context, reference collectnative.TraceReference) (collectnative.TraceBundle, error) {
	if err := ctx.Err(); err != nil {
		return collectnative.TraceBundle{}, err
	}
	if _, _, err := s.run(reference.Identity); err != nil {
		return collectnative.TraceBundle{}, err
	}
	_, _, artifact, ok := s.scenario.historyArtifactByID(reference.Repository, reference.Key)
	if !ok || artifact.run.ID != reference.RunID || reference.Source != artifact.name {
		return collectnative.TraceBundle{}, collectnative.ErrIdentity
	}
	if _, _, expired := s.scenario.historyArtifactTimes(artifact.run); expired {
		return collectnative.TraceBundle{}, errHistoryArtifactExpired
	}
	var files map[string][]byte
	if artifact.kind != "" {
		files = artifact.receiptFiles(reference.Repository)
	} else {
		var err error
		if files, err = historyUsageFiles(reference.Repository, artifact.run, s.scenario.Seed); err != nil {
			return collectnative.TraceBundle{}, err
		}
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
