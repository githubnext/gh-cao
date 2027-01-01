package simulator

import "math/rand/v2"

type historySkill struct {
	name, source string
	success      bool
}

// historySkillCatalog is the set of agent skills a simulated fleet activates
// besides the baseline review skill. Real gh-aw sessions activate a handful of
// repository or plugin skills of unequal popularity; a single skill would make
// every skill ranking and per-workflow breakdown degenerate.
var historySkillCatalog = []struct {
	name, source string
	// per-run activation probability
	activation float64
}{
	{"agentic-workflows", "repository", 0.35},
	{"issue-triage", "repository", 0.20},
	{"code-search", "plugin", 0.12},
}

const historySkillFailure = 0.05

// historySessionSkills lists the skills one session activates, in order. The
// baseline review skill is always activated; catalog skills follow in catalog
// order. Failure is rare and independent per activation. The draw owns its
// stream so it never shifts request, tool or clock replay.
func historySessionSkills(run HistoricalRun, seed int64) []historySkill {
	rng := rand.New(rand.NewPCG(uint64(seed)^0x736b696c6c73, uint64(run.ID))) // #nosec G115,G404 -- reproducible simulation, not security.
	skills := []historySkill{{"synthetic-review", "repository", rng.Float64() >= historySkillFailure}}
	for _, entry := range historySkillCatalog {
		activated := rng.Float64() < entry.activation
		ok := rng.Float64() >= historySkillFailure
		if activated {
			skills = append(skills, historySkill{entry.name, entry.source, ok})
		}
	}
	return skills
}
