package collect

import (
	"testing"
	"time"
)

func TestNativeControlRetryPlacement(t *testing.T) {
	now := time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)
	future := now.Add(time.Hour)

	if stream, due := nativeControlRetryPlacement(Task{Attempt: 5, NotBefore: future}, 5, now); stream != nativeControlDead || !due.IsZero() {
		t.Fatalf("exhausted task placement = %q %v, want dead-letter with no due time", stream, due)
	}
	if stream, due := nativeControlRetryPlacement(Task{Attempt: 1, NotBefore: future}, 5, now); stream != nativeControlStream || !due.Equal(future) {
		t.Fatalf("scheduled task placement = %q %v, want its own NotBefore %v", stream, due, future)
	}

	for _, task := range []Task{{Attempt: 0}, {Attempt: 3, NotBefore: now}, {Attempt: 2, NotBefore: now.Add(-time.Minute)}} {
		stream, due := nativeControlRetryPlacement(task, 5, now)
		if stream != nativeControlStream {
			t.Fatalf("attempt %d placement = %q, want live stream", task.Attempt, stream)
		}
		base := time.Duration(1<<min(max(task.Attempt, 1), 6)) * time.Second
		if delay := due.Sub(now); delay < base || delay >= base+base/2 {
			t.Fatalf("attempt %d delay = %v, want in [%v, %v)", task.Attempt, delay, base, base+base/2)
		}
	}
}

func TestValidNativeControlEnvelopes(t *testing.T) {
	scope := &ScopeChange{Kind: IntentEnroll}
	cases := []struct {
		name string
		task Task
		want bool
	}{
		{"value refresh", Task{Repository: "octo/api", InstallationID: 7, ScopeEpoch: 1, ValueRefresh: true}, true},
		{"refresh without epoch", Task{Repository: "octo/api", InstallationID: 7, InventoryRefresh: true}, false},
		{"lifecycle", Task{Repository: "octo/api", InstallationID: 7, Lifecycle: "deleted"}, true},
		{"unknown lifecycle", Task{Repository: "octo/api", InstallationID: 7, Lifecycle: "paused"}, false},
		{"lifecycle mixed with refresh", Task{Repository: "octo/api", InstallationID: 7, Lifecycle: "active", ValueRefresh: true}, false},
		{"installation scope", Task{Repository: "installation/7", InstallationID: 7, Scope: scope}, true},
		{"scope for other installation", Task{Repository: "installation/8", InstallationID: 7, Scope: scope}, false},
		{"missing installation", Task{Repository: "octo/api", ScopeEpoch: 1, ValueRefresh: true}, false},
		{"erase", Task{Repository: "octo/api", InstallationID: 7, ScopeEpoch: 1, ValueRefresh: true, Erase: true}, false},
		{"non-canonical repository", Task{Repository: "Octo/API", InstallationID: 7, ScopeEpoch: 1, ValueRefresh: true}, false},
	}
	for _, tc := range cases {
		if got := validNativeControl(tc.task); got != tc.want {
			t.Errorf("%s: validNativeControl = %t, want %t", tc.name, got, tc.want)
		}
	}
}
