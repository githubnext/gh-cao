package admission

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func readinessSnapshot(now time.Time) Snapshot {
	snapshot := validSnapshot()
	usage := &snapshot.Repositories[0].Usage
	usage.ObservedAt = now.Add(-time.Minute)
	usage.WindowStart = now.Add(-time.Hour)
	usage.WindowEnd = now.Add(time.Hour)
	return snapshot
}

func TestReadinessIdentityUsesFirstAdmittedValues(t *testing.T) {
	entry := validSnapshot().Repositories[0]
	entry.Subjects = []string{"repo:octo/repo", "repo:octo/other"}
	policy := entry.Workflows[0]
	policy.Events = []string{"push", "schedule"}
	policy.ActorIDs = []string{"3003", "4004"}

	got := readinessIdentity(entry, policy)

	want := Identity{
		Repository: "octo/repo", RepositoryID: "1001", OwnerID: "2002",
		Subject: "repo:octo/repo", WorkflowRef: policy.WorkflowRef, WorkflowSHA: policy.WorkflowSHA,
		Event: "push", ActorID: "3003",
	}
	if got != want {
		t.Fatalf("identity = %+v, want %+v", got, want)
	}
}

func TestValidateReadiness(t *testing.T) {
	now := time.Date(2026, 1, 2, 12, 0, 0, 0, time.UTC)
	tests := []struct {
		name   string
		mutate func(*Snapshot)
		want   error
	}{
		{"enabled fresh workflow", func(*Snapshot) {}, nil},
		{"no enrollments", func(s *Snapshot) { s.Repositories = nil }, ErrDenied},
		{"only disabled enrollments", func(s *Snapshot) { s.Repositories[0].Enabled = false }, ErrDenied},
		{"enabled enrollment without workflows", func(s *Snapshot) { s.Repositories[0].Workflows = nil }, ErrDenied},
		{"stale usage observation", func(s *Snapshot) {
			s.Repositories[0].Usage.ObservedAt = now.Add(-3 * time.Minute)
		}, ErrUnavailable},
		{"exhausted budget", func(s *Snapshot) {
			limit := s.Repositories[0].Usage.Limit
			s.Repositories[0].Usage.Used = &limit
		}, ErrDenied},
		{"disabled enrollment is skipped even with stale usage", func(s *Snapshot) {
			disabled := s.Repositories[0]
			disabled.RepositoryID = "1002"
			disabled.Enabled = false
			disabled.Usage.ObservedAt = now.Add(-time.Hour)
			s.Repositories = append(s.Repositories, disabled)
		}, nil},
		{"second enabled enrollment is also checked", func(s *Snapshot) {
			second := s.Repositories[0]
			second.RepositoryID = "1002"
			second.Usage.ObservedAt = now.Add(-time.Hour)
			s.Repositories = append(s.Repositories, second)
		}, ErrUnavailable},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			snapshot := readinessSnapshot(now)
			test.mutate(&snapshot)
			err := validateReadiness(context.Background(), snapshot, now)
			if !errors.Is(err, test.want) || (test.want == nil && err != nil) {
				t.Fatalf("validateReadiness error = %v, want %v", err, test.want)
			}
		})
	}
}

func TestValidateReadinessStopsOnCanceledContext(t *testing.T) {
	now := time.Date(2026, 1, 2, 12, 0, 0, 0, time.UTC)
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if err := validateReadiness(ctx, readinessSnapshot(now), now); !errors.Is(err, ErrUnavailable) {
		t.Fatalf("validateReadiness error = %v, want ErrUnavailable", err)
	}
}

func TestEvaluateSnapshotAtUsesSuppliedClock(t *testing.T) {
	now := time.Date(2026, 1, 2, 12, 0, 0, 0, time.UTC)
	snapshot := readinessSnapshot(now)
	identity := readinessIdentity(snapshot.Repositories[0], snapshot.Repositories[0].Workflows[0])

	allowances, err := evaluateSnapshotAt(context.Background(), snapshot, identity, now)
	if err != nil || allowances.Primary != 5 {
		t.Fatalf("allowances = %+v, error = %v", allowances, err)
	}
	if _, err := evaluateSnapshotAt(context.Background(), snapshot, identity, now.Add(24*time.Hour)); !errors.Is(err, ErrUnavailable) {
		t.Fatalf("later clock error = %v, want ErrUnavailable", err)
	}
}

func TestFilePolicyValidateCurrentReadsSnapshotFile(t *testing.T) {
	missing := FilePolicy{Path: filepath.Join(t.TempDir(), "missing.json")}
	if err := missing.ValidateCurrent(context.Background()); !errors.Is(err, ErrUnavailable) {
		t.Fatalf("missing file error = %v, want ErrUnavailable", err)
	}

	path := filepath.Join(t.TempDir(), "snapshot.json")
	if err := os.WriteFile(path, []byte(`{"version":1,"repositories":[]}`), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := (FilePolicy{Path: path}).ValidateCurrent(context.Background()); !errors.Is(err, ErrDenied) {
		t.Fatalf("empty snapshot error = %v, want ErrDenied", err)
	}

	invalid := filepath.Join(t.TempDir(), "invalid.json")
	if err := os.WriteFile(invalid, []byte(strings.Repeat("x", 8)), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := (FilePolicy{Path: invalid}).ValidateCurrent(context.Background()); !errors.Is(err, ErrUnavailable) {
		t.Fatalf("invalid JSON error = %v, want ErrUnavailable", err)
	}
}
