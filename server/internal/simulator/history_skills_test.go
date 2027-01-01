package simulator

import (
	"reflect"
	"testing"
)

func TestHistorySessionSkillsAreDeterministicAndVaried(t *testing.T) {
	counts := map[string]int{}
	failed := 0
	const runs = 400
	for id := int64(1); id <= runs; id++ {
		run := HistoricalRun{ID: id}
		skills := historySessionSkills(run, 7)
		if again := historySessionSkills(run, 7); !reflect.DeepEqual(skills, again) {
			t.Fatalf("run %d: skills changed between draws: %v vs %v", id, skills, again)
		}
		if skills[0].name != "synthetic-review" {
			t.Fatalf("run %d: baseline skill missing: %v", id, skills)
		}
		seen := map[string]bool{}
		for _, skill := range skills {
			if seen[skill.name] || skill.source == "" {
				t.Fatalf("run %d: duplicate or sourceless skill: %v", id, skills)
			}
			seen[skill.name] = true
			counts[skill.name]++
			if !skill.success {
				failed++
			}
		}
	}
	if len(counts) != 1+len(historySkillCatalog) {
		t.Fatalf("not every skill was activated: %v", counts)
	}
	if counts["synthetic-review"] != runs || counts["agentic-workflows"] <= counts["code-search"] {
		t.Fatalf("skill popularity is not ranked: %v", counts)
	}
	if failed == 0 || failed > runs/5 {
		t.Fatalf("skill failures should be rare but present: %d", failed)
	}
}
