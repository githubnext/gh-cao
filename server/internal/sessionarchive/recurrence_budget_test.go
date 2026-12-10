package sessionarchive

import (
	"encoding/json"
	"os/exec"
	"strconv"
	"strings"
	"testing"
	"time"
)

func TestDuckDBRecurrenceComparisonBudget(t *testing.T) {
	c := testConfig(t)
	c.Policy.Events["trajectory.ir"] = []string{"events", "states"}
	a := openTestArchive(t, c, nil)
	now := time.Now().UTC()
	for _, n := range []int{3162, 3163, 4472, 4473} {
		// The extra non-visit must not consume a comparison.
		raw := trajectoryIR(`{"events":[],"states":[` + strings.Repeat(`"A",`, n) + `null]}`)
		p, err := Project(c.traceConfig(), c.Namespace, "octo/api", strconv.Itoa(n), now.Format(time.DateOnly), 1, []byte(raw), now)
		if err != nil {
			t.Fatal(err)
		}
		if err := a.Admit(t.Context(), p); err != nil {
			t.Fatal(err)
		}
	}
	if err := a.Flush(t.Context()); err != nil {
		t.Fatal(err)
	}
	s := pinTestArchive(t, a)
	// Measured by TRAJECTORY_GRADERS at f1f2e3ba with createTrajectoryWorkBudget()
	// reset for each (grader, trace). An absent pair is upstream value: null.
	measured := map[string]map[string]float64{
		"recurrence-determinism":   {"3162": 0.9999997999015916, "3163": 0.9999998000281161, "4472": 0.9999998999715519},
		"recurrence-laminarity":    {"3162": 0.9999997999015916},
		"recurrence-trapping-time": {"3162": 1581.5},
	}
	for _, id := range []string{"recurrence-determinism", "recurrence-laminarity", "recurrence-trapping-time"} {
		t.Run(id, func(t *testing.T) {
			raw, err := exec.CommandContext(t.Context(), "node", "../../../scripts/session-recurrence-query.mjs", id).Output() // #nosec G204 -- fixed reviewed grader IDs.
			if err != nil {
				t.Fatal(err)
			}
			var d Definition
			if err := json.Unmarshal(raw, &d); err != nil {
				t.Fatal(err)
			}
			out, err := s.Analytical(t.Context(), d)
			if err != nil || len(out.Rows) != 4 {
				t.Fatalf("missing budget results: %v (%d rows)", err, len(out.Rows))
			}
			for _, row := range out.Rows {
				want, ok := measured[id][row["RunId"].(string)]
				if !ok {
					if row["reason"] != "comparison-budget" || row["availability"] != "unavailable" || row["value"] != nil {
						t.Fatal(row)
					}
				} else {
					num, ok := row["value"].(json.Number)
					actual, err := num.Float64()
					if !ok || err != nil || actual != want || row["reason"] != "measured" || row["availability"] != "measured" {
						t.Fatal(row)
					}
				}
			}
		})
	}
}
