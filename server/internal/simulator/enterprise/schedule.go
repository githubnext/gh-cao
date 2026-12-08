package enterprise

import (
	"fmt"
	"math"
	"sort"
	"time"
)

const batchRuns = 100

type slot struct {
	index, day    int
	weight        float64
	count         int
	firstRunID    int
	blockedDomain string
}

type member struct {
	coordinate int
	repository string
	workflows  []workflow
	behaviors  []profile
	slots      []*slot
	weight     float64
	count      int
	slot       int
	ordinal    int
	remaining  int
}

type allocation interface {
	allocationWeight() float64
	setCount(int)
	addCount()
}

func (s *slot) allocationWeight() float64   { return s.weight }
func (s *slot) setCount(count int)          { s.count = count }
func (s *slot) addCount()                   { s.count++ }
func (m *member) allocationWeight() float64 { return m.weight }
func (m *member) setCount(count int)        { m.count = count }
func (m *member) addCount()                 { m.count++ }

// allocateRuns distributes total proportionally using the largest-remainder method.
func allocateRuns[T allocation](items []T, total int) error {
	weight := 0.0
	for _, item := range items {
		weight += item.allocationWeight()
	}
	if weight == 0 {
		return SimulationError{Message: "Synthetic activity schedule has no eligible run slots."}
	}
	assigned := 0
	for _, item := range items {
		count := int(math.Floor(float64(total) * item.allocationWeight() / weight))
		item.setCount(count)
		assigned += count
	}
	ranked := append([]T(nil), items...)
	sort.SliceStable(ranked, func(left, right int) bool {
		return math.Mod(float64(total)*ranked[left].allocationWeight(), weight) >
			math.Mod(float64(total)*ranked[right].allocationWeight(), weight)
	})
	for index := 0; index < total-assigned; index++ {
		ranked[index].addCount()
	}
	return nil
}

func shuffle[T any](values []T, key string) []T {
	distributionFor(key).shuffle(len(values), func(i, j int) { values[i], values[j] = values[j], values[i] })
	return values
}

func isSafeInteger(value float64) bool {
	return value == math.Trunc(value) && math.Abs(value) <= 9_007_199_254_740_991
}

func activitySchedule(now float64, totalRuns, repositories int) ([]*member, error) {
	fleet := make([]*member, 0, repositories)
	for coordinate := range repositories {
		repository := repositoryName(uint32(coordinate))
		base := repositoryProfile(repository, departments[coordinate/3%4], services[coordinate%3])
		installed := workflowsFor(repository)
		behaviors := make([]profile, len(workflows))
		for index, definition := range workflows {
			behaviors[index] = workflowProfile(repository, definition, base)
		}
		slots := make([]*slot, 0, runHistoryDays*len(workflows))
		for index, definition := range workflows {
			for day := range runHistoryDays {
				sample := distributionFor(fmt.Sprintf("%s:%s:%d:cadence", repository, definition.ID, day))
				date := math.Floor(now/dayMs)*dayMs - float64(day)*dayMs
				weekdayWeight := 1.2
				if weekday := time.UnixMilli(int64(date)).UTC().Weekday(); weekday == time.Sunday || weekday == time.Saturday {
					weekdayWeight = 0.3
				}
				partialDay := 1.0
				if day == 0 {
					partialDay = (now - date) / dayMs
				}
				rate := behaviors[index].activity * math.Min(3, sample.lognormal(1, 0.5)) * weekdayWeight *
					(0.85 + 0.5*float64(runHistoryDays-1-day)/float64(runHistoryDays-1)) * partialDay
				slots = append(slots, &slot{index: index, day: day, weight: float64(sample.poisson(rate)) + rate*0.1})
			}
		}
		fleet = append(fleet, &member{coordinate: coordinate, repository: repository, workflows: installed,
			behaviors: behaviors, slots: slots, weight: base.activity})
	}
	// Reserve fleet coverage when the budget permits, then preserve log-normal activity shares.
	minimum := 0
	if totalRuns >= repositories {
		minimum = 1
	}
	if err := allocateRuns(fleet, totalRuns-minimum*repositories); err != nil {
		return nil, err
	}
	firstRunID := 1
	for _, fleetMember := range fleet {
		var coverage *slot
		if minimum == 1 && fleetMember.coordinate < len(blockedDomains) {
			for _, candidate := range fleetMember.slots {
				if candidate.day == 3 && candidate.index == fleetMember.coordinate%len(workflows) {
					coverage = candidate
					break
				}
			}
		}
		budget := fleetMember.count + minimum
		if coverage != nil {
			budget--
		}
		if err := allocateRuns(fleetMember.slots, budget); err != nil {
			return nil, err
		}
		if coverage != nil {
			coverage.count++
			coverage.blockedDomain = blockedDomains[fleetMember.coordinate]
		}
		for _, item := range fleetMember.slots {
			item.firstRunID = firstRunID
			firstRunID += item.count
		}
		shuffle(fleetMember.slots, fleetMember.repository+":ingestion-order")
	}
	return shuffle(fleet, "fleet-ingestion-order"), nil
}

// ActivityOptions selects the fleet window and run budget.
type ActivityOptions struct {
	Start        *float64 `json:"start"`
	Repositories *float64 `json:"repositories"`
	Count        *float64 `json:"count"`
	Runs         *float64 `json:"runs"`
}

// Plan summarizes the scheduled activity before records are produced.
type Plan struct {
	Repositories int `json:"repositories"`
	Covered      int `json:"covered"`
	Runs         int `json:"runs"`
}

// Batch is one ingestion unit of raw activity records.
type Batch struct {
	Records []any `json:"records"`
	Runs    int   `json:"runs"`
}

// Activity streams the fleet's raw run evidence, then its value evidence.
type Activity struct {
	now       float64
	plan      Plan
	fleet     []*member
	coverage  []*member
	reserved  map[int]bool
	available int
	covered   int
	emitted   int
	sampler   *distribution
	pending   []any
	member    int
	workflow  int
	done      bool
}

// NewActivity schedules the requested fleet window.
func NewActivity(now float64, options ActivityOptions) (*Activity, error) {
	value := func(field *float64, fallback float64) float64 {
		if field == nil {
			return fallback
		}
		return *field
	}
	repositories := value(options.Repositories, Repositories)
	start := value(options.Start, 0)
	count := value(options.Count, repositories-start)
	runs := value(options.Runs, Runs)
	if !isSafeInteger(runs) || runs < 0 {
		return nil, TypeError{"Synthetic run count must be a non-negative safe integer."}
	}
	if !isSafeInteger(repositories) || repositories < 1 || repositories > Repositories {
		return nil, TypeError{"Synthetic repository count must be within the demo fleet."}
	}
	schedule, err := activitySchedule(now, int(runs), int(repositories))
	if err != nil {
		return nil, err
	}
	activity := &Activity{now: now, sampler: distributionFor("fleet-ingestion-sampling")}
	total := 0
	for _, candidate := range schedule {
		if float64(candidate.coordinate) < start || float64(candidate.coordinate) >= start+count {
			continue
		}
		for _, item := range candidate.slots {
			candidate.remaining += item.count
		}
		total += candidate.remaining
		activity.fleet = append(activity.fleet, candidate)
		if candidate.remaining > 0 {
			activity.coverage = append(activity.coverage, candidate)
		}
	}
	activity.plan = Plan{Repositories: len(activity.fleet), Covered: len(activity.coverage), Runs: total}
	window := make([]int, min(total, len(activity.coverage)*3))
	for index := range window {
		window[index] = index
	}
	activity.reserved = map[int]bool{}
	for _, index := range shuffle(window, "fleet-ingestion-coverage")[:len(activity.coverage)] {
		activity.reserved[index] = true
	}
	for _, candidate := range activity.coverage {
		candidate.remaining--
	}
	activity.available = total - len(activity.coverage)
	return activity, nil
}

// Plan reports the scheduled repositories, covered repositories and runs.
func (a *Activity) Plan() Plan { return a.plan }

// Next returns the next batch, or nil when the activity is exhausted.
func (a *Activity) Next() (*Batch, error) {
	if a.done {
		return nil, nil //nolint:nilnil // nil marks the end of the activity stream.
	}
	if a.emitted < a.plan.Runs {
		return a.nextRuns()
	}
	return a.nextValues(), nil
}

func (a *Activity) nextRuns() (*Batch, error) {
	batch := &Batch{Records: []any{}}
	for ; a.emitted < a.plan.Runs && batch.Runs < batchRuns; a.emitted++ {
		var selected *member
		if a.reserved[a.emitted] {
			selected = a.coverage[a.covered]
			a.covered++
		} else {
			draw := a.sampler.random() * float64(a.available)
			for _, candidate := range a.fleet {
				draw -= float64(candidate.remaining)
				if draw < 0 {
					selected = candidate
					break
				}
			}
			if selected == nil {
				a.done = true
				return nil, SimulationError{Message: fmt.Sprintf("Synthetic activity sampler exhausted its run allocation (emitted %d of %d).", a.emitted, a.plan.Runs)}
			}
			selected.remaining--
			a.available--
		}
		for selected.slot < len(selected.slots) && selected.ordinal >= selected.slots[selected.slot].count {
			selected.slot++
			selected.ordinal = 0
		}
		current := selected.slots[selected.slot]
		ordinal := selected.ordinal
		selected.ordinal++
		coverageDomain := ""
		if ordinal == 0 {
			coverageDomain = current.blockedDomain
		}
		run := runSample(runInput{repository: selected.repository, workflow: selected.workflows[current.index],
			workflowIndex: current.index, runID: current.firstRunID + ordinal, day: current.day, ordinal: ordinal,
			now: a.now, profile: selected.behaviors[current.index], coverageDomain: coverageDomain})
		batch.Records = append(batch.Records, map[string]any{"schema_version": 2, "kind": "run", "run": run, "session": run.Session})
		for _, output := range run.SafeOutputs {
			batch.Records = append(batch.Records, map[string]any{"schema_version": 2, "kind": "safe_output_item",
				"safe_output": safeOutputItem{output, run.ID}})
		}
		batch.Runs++
	}
	return batch, nil
}

type safeOutputItem struct {
	SafeOutput
	RunID int `json:"run_id"`
}

func (a *Activity) nextValues() *Batch {
	batch := &Batch{Records: []any{}}
	for len(a.pending) > 0 || a.member < len(a.fleet) {
		if len(a.pending) == 0 {
			current := a.fleet[a.member]
			definition := current.workflows[a.workflow]
			workflowRuns := 0
			for _, item := range current.slots {
				if item.index == a.workflow {
					workflowRuns += item.count
				}
			}
			behavior := current.behaviors[a.workflow]
			behavior.activity = float64(workflowRuns) / runHistoryDays
			for _, record := range valueSample(current.repository, definition, a.now, behavior) {
				a.pending = append(a.pending, record)
			}
			if a.workflow++; a.workflow == len(current.workflows) {
				a.workflow = 0
				a.member++
			}
		}
		if len(batch.Records) > 0 && len(batch.Records)+len(a.pending) > batchRuns {
			return batch
		}
		batch.Records = append(batch.Records, a.pending...)
		a.pending = nil
	}
	a.done = true
	if len(batch.Records) == 0 {
		return nil
	}
	return batch
}
