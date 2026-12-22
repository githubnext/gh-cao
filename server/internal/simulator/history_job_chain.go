package simulator

import (
	"math"
	"math/rand/v2"
	"time"
)

// Slots of the non-agent runner jobs of a gh-aw compiled workflow run.
const (
	historyChainPre = iota
	historyChainActivation
	historyChainPrefilter
	historyChainDetection
	historyChainSafeOutputs
	historyChainEvals
	historyChainPush
	historyChainConclusion
	historyChainSlots
)

var historyChainNames = [historyChainSlots]string{
	"pre_activation", "activation", "prefilter", "detection", "safe_outputs", "evals", "push_evals_state", "conclusion",
}

// Job IDs of non-agent jobs add slot*stride+1 to the attempt resource ID, which
// stays below the stride (run IDs, second-attempt IDs and receipts are disjoint).
const historyChainJobIDStride = 40_000_000

// Segment quantile tables (p0/p5/p25/p50/p75/p95/p100) in milliseconds. Job
// durations (started to completed) pool 40 job inventories of completed
// gh-aw attempts from one public upstream, 2026-12-21 to 2026-12-22 UTC
// (13 of them with the prefilter job, 14 with evals only, 13 base), with 41
// successful attempts of 2026-12-20, weighted by sample size. Pickup (created
// to started), the gap between a job completing and its dependent being
// created, and the queue before the first job come from the newer inventories
// only. Whole-second observations are interpolated and later truncated, as in
// the Actions API. The pickup of a runner-starved conclusion job (two of 22
// observations above 240 s) is capped at 20 s; the residual of a long run goes
// to the activation and conclusion jobs instead.
var (
	historyChainDuration = [historyChainSlots][7]int{
		historyChainPre:         {15963, 18420, 19975, 22210, 25938, 39370, 48963},
		historyChainActivation:  {47963, 50975, 59358, 70395, 86827, 110346, 141469},
		historyChainPrefilter:   {36556, 36989, 46222, 50944, 54667, 65900, 66333},
		historyChainDetection:   {84519, 88395, 92728, 98988, 103593, 116617, 121000},
		historyChainSafeOutputs: {19607, 20721, 24607, 29536, 34464, 44071, 45464}, // base shape
		historyChainEvals:       {15143, 16686, 19000, 23619, 26762, 28686, 29524},
		historyChainPush:        {25905, 26524, 32733, 36762, 39933, 51095, 54048},
		historyChainConclusion:  {25397, 28863, 33562, 39365, 44613, 60127, 149508},
	}
	// The safe_outputs job runs a little longer beside the evals jobs.
	historyChainSafeOutputsEvals = [7]int{16981, 19643, 24745, 30057, 31802, 44679, 47132}
	historyChainPickup           = [historyChainSlots][7]int{
		historyChainPre:         {2000, 3000, 3000, 4000, 6000, 14000, 17000},
		historyChainActivation:  {2000, 2000, 3000, 3000, 5000, 8000, 23000},
		historyChainPrefilter:   {5000, 5000, 6000, 6000, 7000, 14000, 22000},
		historyChainDetection:   {5000, 6000, 6000, 7000, 17000, 22000, 23000},
		historyChainSafeOutputs: {2000, 2000, 3000, 3000, 4000, 8000, 10000},
		historyChainEvals:       {5000, 6000, 6000, 7000, 7000, 11000, 22000},
		historyChainPush:        {2000, 2000, 3000, 3000, 5000, 9000, 11000},
		historyChainConclusion:  {2000, 2000, 3000, 4000, 6000, 10000, 20000},
	}
	historyChainGapMs   = [7]int{0, 0, 0, 0, 1000, 1000, 2000}
	historyChainQueueMs = [7]int{0, 0, 1000, 1000, 1000, 2000, 7000}
	historyChainEndMs   = [7]int{0, 0, 1000, 1000, 1000, 1000, 1000}
)

// Topology shares from 81 attempts (28 base six-job, 35 evals eight-job, 18
// prefilter nine-job chains). The shape also shifts the surrounding windows:
// in 22 successful attempts the run-start-to-agent-job time is log-normal with
// median 210 s (n=8) when a prefilter job runs and 122 s (n=14) when not, and
// the agent-to-run-end time has median 218 s (n=6) for the base shape and 280 s
// (n=16) with evals jobs. These samples are small, so the log-scale spreads
// (0.17 to 0.32 observed) are regularized to 0.30. The topology is drawn from
// its posterior given both windows so the scaling needed to fit a window stays
// small.
const (
	historyChainBaseShare     = 28.0 / 81
	historyChainEvalsShare    = 35.0 / 81
	historyChainPrefilterMu   = 5.345
	historyChainPrefilterSD   = 0.30
	historyChainNoPrefilterMu = 4.805
	historyChainNoPrefilterSD = 0.30
	historyChainBasePostMu    = 5.386
	historyChainBasePostSD    = 0.30
	historyChainEvalsPostMu   = 5.635
	historyChainEvalsPostSD   = 0.30
	// The scaled durations may stretch or shrink only this far from the draw;
	// the rest of a long window goes to the activation or conclusion job.
	historyChainScaleMin = 0.5
	historyChainScaleMax = 1.6
	historyChainMinTail  = 10 * time.Second
)

// historyChainJob is one non-agent runner job with millisecond clocks.
type historyChainJob struct {
	slot                        int
	id                          int64
	name                        string
	created, started, completed time.Time
}

type historyChainDraw struct {
	present  [historyChainSlots]bool
	pickup   [historyChainSlots]time.Duration
	duration [historyChainSlots]time.Duration
	// gap is the delay between a job completing and its dependent being created:
	// after the job for the pre-agent jobs, and for the post-agent jobs before
	// detection, safe_outputs (after detection), push_evals_state (after evals)
	// and conclusion (after the slower branch, drawn as the push slot).
	gap   [historyChainSlots]time.Duration
	queue time.Duration
	end   time.Duration
}

func historyChainID(run HistoricalRun, slot int) int64 {
	return run.attemptResourceID() + int64(slot+1)*historyChainJobIDStride
}

func historyLogNormalDensity(x, mu, sd float64) float64 {
	z := (math.Log(x) - mu) / sd
	return math.Exp(-z*z/2) / sd
}

// historyChainShape draws the topology (0 base, 1 evals, 2 prefilter and evals)
// from its posterior given the two surrounding windows.
func historyChainShape(rank float64, pre, post time.Duration) int {
	preSeconds, postSeconds := max(pre.Seconds(), 1), max(post.Seconds(), 1)
	noPrefilter := historyLogNormalDensity(preSeconds, historyChainNoPrefilterMu, historyChainNoPrefilterSD)
	weights := [3]float64{
		historyChainBaseShare * noPrefilter * historyLogNormalDensity(postSeconds, historyChainBasePostMu, historyChainBasePostSD),
		historyChainEvalsShare * noPrefilter * historyLogNormalDensity(postSeconds, historyChainEvalsPostMu, historyChainEvalsPostSD),
		(1 - historyChainBaseShare - historyChainEvalsShare) * historyLogNormalDensity(preSeconds, historyChainPrefilterMu, historyChainPrefilterSD) *
			historyLogNormalDensity(postSeconds, historyChainEvalsPostMu, historyChainEvalsPostSD),
	}
	total := weights[0] + weights[1] + weights[2]
	if total <= 0 || math.IsNaN(total) {
		return 1
	}
	switch target := rank * total; {
	case target < weights[0]:
		return 0
	case target < weights[0]+weights[1]:
		return 1
	}
	return 2
}

func historyDrawChain(run HistoricalRun, seed int64, pre, post time.Duration) historyChainDraw {
	// A separate stream keeps every other draw unchanged.
	rng := rand.New(rand.NewPCG(uint64(run.sessionSeed(seed))^0x6a6f62636861, uint64(run.ID))) // #nosec G115,G404 -- reproducible simulation, not security.
	var d historyChainDraw
	for slot := range historyChainSlots {
		d.present[slot] = true
	}
	switch historyChainShape(rng.Float64(), pre, post) {
	case 0:
		d.present[historyChainPrefilter], d.present[historyChainEvals], d.present[historyChainPush] = false, false, false
	case 1:
		d.present[historyChainPrefilter] = false
	}
	d.queue = time.Duration(historyClockQuantile(rng.Float64(), historyChainQueueMs)) * time.Millisecond
	d.end = time.Duration(historyClockQuantile(rng.Float64(), historyChainEndMs)) * time.Millisecond
	for slot := range historyChainSlots {
		// Draw every slot in fixed order so topology does not shift later draws.
		table := historyChainDuration[slot]
		if slot == historyChainSafeOutputs && d.present[historyChainEvals] {
			table = historyChainSafeOutputsEvals
		}
		d.duration[slot] = time.Duration(historyClockQuantile(rng.Float64(), table)) * time.Millisecond
		d.pickup[slot] = time.Duration(historyClockQuantile(rng.Float64(), historyChainPickup[slot])) * time.Millisecond
		d.gap[slot] = time.Duration(historyClockQuantile(rng.Float64(), historyChainGapMs)) * time.Millisecond
	}
	return d
}

func (d historyChainDraw) scaled(slot int, factor float64) time.Duration {
	return time.Duration(float64(d.duration[slot]) * factor)
}

// before places the jobs that precede the agent job from the run start and
// returns the end of the last gap, which must equal the agent job creation.
// extra stretches the activation job.
func (d historyChainDraw) before(origin time.Time, factor float64, extra time.Duration, jobs *[]historyChainJob) time.Time {
	cursor := origin.Add(d.queue)
	for _, slot := range [...]int{historyChainPre, historyChainActivation, historyChainPrefilter} {
		if !d.present[slot] {
			continue
		}
		duration := d.scaled(slot, factor)
		if slot == historyChainActivation {
			duration += extra
		}
		started := cursor.Add(d.pickup[slot])
		if jobs != nil {
			*jobs = append(*jobs, historyChainJob{slot: slot, created: cursor, started: started, completed: started.Add(duration)})
		}
		cursor = started.Add(duration).Add(d.gap[slot])
	}
	return cursor
}

// after places detection, safe_outputs, the parallel evals branch and
// conclusion after the agent job and returns the run completion. extra
// stretches the conclusion job.
func (d historyChainDraw) after(origin time.Time, factor float64, extra time.Duration, jobs *[]historyChainJob) time.Time {
	place := func(slot int, created time.Time, add time.Duration) time.Time {
		started := created.Add(d.pickup[slot])
		completed := started.Add(d.scaled(slot, factor) + add)
		if jobs != nil {
			*jobs = append(*jobs, historyChainJob{slot: slot, created: created, started: started, completed: completed})
		}
		return completed
	}
	detected := place(historyChainDetection, origin.Add(d.gap[historyChainDetection]), 0)
	branch := detected.Add(d.gap[historyChainSafeOutputs])
	last := place(historyChainSafeOutputs, branch, 0)
	if d.present[historyChainEvals] {
		evals := place(historyChainEvals, branch, 0)
		pushed := place(historyChainPush, evals.Add(d.gap[historyChainEvals]), 0)
		if pushed.After(last) {
			last = pushed
		}
	}
	done := place(historyChainConclusion, last.Add(d.gap[historyChainPush]), extra)
	return done.Add(d.end)
}

// fit finds the scale that makes the chain span exactly the window. It returns
// false when the window is too short to hold the drawn chain.
func historyFitChain(window time.Duration, place func(factor float64, extra time.Duration) time.Duration) (float64, time.Duration, bool) {
	base, unit := place(0, 0), place(1, 0)
	if unit <= base {
		return 0, 0, false
	}
	factor := float64(window-base) / float64(unit-base)
	if factor < historyChainScaleMin {
		return 0, 0, false
	}
	factor = min(factor, historyChainScaleMax)
	// Branch dominance may change with scale; settle any remainder on one job.
	extra := window - place(factor, 0)
	return factor, extra, true
}

// historyAttemptChain returns the non-agent jobs of a successful attempt in
// creation order, anchored to the agent job window and the run clocks so that
// the run, agent job and chain share one timeline. It returns false when the
// agent job has no modeled window or the surrounding gaps cannot hold the
// drawn jobs; callers then leave the attempt with the agent job only.
func historyAttemptChain(run HistoricalRun, seed int64, agent historyJobWindow) ([]historyChainJob, bool) {
	_, times, err := buildHistorySession("", run, seed, false)
	if err != nil {
		return nil, false
	}
	preWindow, postWindow := agent.created.Sub(run.startedAt()), times.completion.Sub(agent.completed)
	draw := historyDrawChain(run, seed, preWindow, postWindow)
	var jobs []historyChainJob
	beforeFactor, beforeExtra, ok := historyFitChain(preWindow, func(factor float64, extra time.Duration) time.Duration {
		return draw.before(run.startedAt(), factor, extra, nil).Sub(run.startedAt())
	})
	if !ok {
		return nil, false
	}
	afterFactor, afterExtra, ok := historyFitChain(postWindow, func(factor float64, extra time.Duration) time.Duration {
		return draw.after(agent.completed, factor, extra, nil).Sub(agent.completed)
	})
	if !ok || afterExtra < -historyChainMinTail {
		return nil, false
	}
	draw.before(run.startedAt(), beforeFactor, beforeExtra, &jobs)
	draw.after(agent.completed, afterFactor, afterExtra, &jobs)
	for i := range jobs {
		jobs[i].id = historyChainID(run, jobs[i].slot)
		jobs[i].name = historyChainNames[jobs[i].slot]
	}
	// The listing order is the order GitHub queued the jobs.
	order := func(a, b historyChainJob) int {
		switch {
		case a.created.Before(b.created):
			return -1
		case a.created.After(b.created):
			return 1
		}
		return a.slot - b.slot
	}
	for i := 1; i < len(jobs); i++ {
		for j := i; j > 0 && order(jobs[j], jobs[j-1]) < 0; j-- {
			jobs[j], jobs[j-1] = jobs[j-1], jobs[j]
		}
	}
	return jobs, true
}
