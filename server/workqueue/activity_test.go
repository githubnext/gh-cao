package workqueue

import (
	"strings"
	"testing"
)

func TestElapsedTimeUsesCompletingClaim(t *testing.T) {
	const ledger = `{"version":6,"id":"a","at":1000,"operations":[{"kind":"Work","work_id":"w"}]}
{"version":6,"id":"b","previous":"a","at":2000,"operations":[{"kind":"Claim","work_id":"w","claim_id":"c"},{"kind":"ClaimCancellation","work_id":"w","claim_id":"c"}]}
{"version":6,"id":"c","previous":"b","at":4250,"operations":[{"kind":"Claim","work_id":"w","claim_id":"retry"}]}
{"version":6,"id":"d","previous":"c","at":6750,"operations":[{"kind":"Completion","work_id":"w","claim_id":"retry"}]}`
	got, err := Read("octo/api", []byte(ledger))
	if err != nil || got != (Activity{Items: 1, Claims: 2, Finished: 1, Timed: 1, WaitSeconds: 3.25, ProcessingSeconds: 2.5}) {
		t.Fatalf("retry timing: %+v, %v", got, err)
	}
	got, err = Read("octo/api", []byte(strings.Replace(ledger, "6750", "4100", 1)))
	if err != nil || got.Timed != 0 || got.Finished != 1 {
		t.Fatalf("reversed clocks: %+v, %v", got, err)
	}
	stale := strings.Replace(ledger, `"kind":"Completion","work_id":"w","claim_id":"retry"`, `"kind":"Completion","work_id":"w","claim_id":"c"`, 1)
	if _, err := Read("octo/api", []byte(stale)); err == nil {
		t.Fatal("cancelled claim completed a retry")
	}
}

func TestReleasedCheckpointClaim(t *testing.T) {
	const released = `{"version":6,"id":"a","previous":null,"operations":[{"kind":"Checkpoint","state":{"repository":"octo/api","works":{"w":{"state":"claimed","claim_id":"c","admitted_at":1000}},"claims":{"c":{"work_id":"w","dispatch_id":"d"}}}}]}
{"version":6,"id":"b","previous":"a","at":2000,"operations":[{"kind":"Release","dispatch_id":"d"}]}`
	if _, err := Read("octo/api", []byte(released+`
{"version":6,"id":"c","previous":"b","at":3000,"operations":[{"kind":"Completion","work_id":"w","claim_id":"c","dispatch_id":"d"}]}`)); err == nil {
		t.Fatal("released dispatch completed work")
	}
	got, err := Read("octo/api", []byte(released+`
{"version":6,"id":"c","previous":"b","at":3000,"operations":[{"kind":"Claim","work_id":"w","claim_id":"retry","dispatch_id":"d2"}]}
{"version":6,"id":"d","previous":"c","at":4500,"operations":[{"kind":"Completion","work_id":"w","claim_id":"retry","dispatch_id":"d2"}]}`))
	if err != nil || got != (Activity{Items: 1, Claims: 2, Finished: 1, Timed: 1, WaitSeconds: 2, ProcessingSeconds: 1.5}) {
		t.Fatalf("released checkpoint retry: %+v, %v", got, err)
	}
}

func TestActivity(t *testing.T) {
	const checkpoint = `{"version":6,"id":"a","previous":null,"operations":[{"kind":"Checkpoint","state":{"repository":"octo/api","works":{"old":{"state":"completed"}},"claims":{"first":{"work_id":"old"}}}}]}`
	const ledger = checkpoint + `
{"version":6,"id":"b","previous":"a","operations":[{"kind":"Work","work_id":"new"},{"kind":"Work","work_id":"other"}]}
{"version":6,"id":"c","previous":"b","operations":[{"kind":"Claim","work_id":"new","claim_id":"second"},{"kind":"ClaimCancellation","claim_id":"second","work_id":"new"},{"kind":"Claim","work_id":"new","claim_id":"retry"},{"kind":"Completion","claim_id":"retry","work_id":"new"},{"kind":"WorkCancellation","work_id":"other"}]}`
	got, err := Read("Octo/API", []byte(ledger))
	if err != nil || got != (Activity{Items: 3, Claims: 3, Finished: 2}) {
		t.Fatalf("retained activity: %+v, %v", got, err)
	}
	for _, invalid := range []string{"", "{}", ledger + "\n{", strings.Replace(ledger, "octo/api", "other/api", 1),
		strings.Replace(ledger, `"previous":"b"`, `"previous":"a"`, 1),
		strings.Replace(ledger, `"version":6`, `"version":7`, 1),
		strings.Replace(ledger, `"Completion"`, `"Unknown"`, 1),
		strings.Replace(ledger, `"claim_id":"retry"`, `"claim_id":"second"`, 1)} {
		if _, err := Read("octo/api", []byte(invalid)); err == nil {
			t.Error("accepted malformed or unrelated ledger")
		}
	}
}
