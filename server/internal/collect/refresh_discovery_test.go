package collect

import (
	"context"
	"errors"
	"reflect"
	"testing"

	"github.com/githubnext/gh-cao/server/internal/githubapp"
	"github.com/githubnext/gh-cao/server/internal/githubquota"
)

func TestActiveRepositoriesSkipsArchivedAndNormalizes(t *testing.T) {
	names, ids, skipped := activeRepositories([]githubapp.Repository{
		{ID: 1, FullName: "Octo/API"},
		{ID: 2, FullName: "octo/old", Archived: true},
		{ID: 3, FullName: " octo/Web "},
	})
	if len(skipped) != 0 {
		t.Fatalf("unexpected skipped names: %v", skipped)
	}
	if want := []string{"octo/api", "octo/web"}; !reflect.DeepEqual(names, want) {
		t.Fatalf("names = %v, want %v", names, want)
	}
	if want := []int64{1, 3}; !reflect.DeepEqual(ids, want) {
		t.Fatalf("ids = %v, want %v", ids, want)
	}
}

func TestActiveRepositoriesSkipsInvalidNames(t *testing.T) {
	names, ids, skipped := activeRepositories([]githubapp.Repository{
		{ID: 1, FullName: "octo/api"},
		{ID: 2, FullName: " Octo/.hidden "},
		{ID: 3, FullName: "octo/-dash"},
		{ID: 4, FullName: "not-a-repository"},
		{ID: 5, FullName: "octo/web"},
		{ID: 6, FullName: "octo/.archived", Archived: true},
	})
	if !reflect.DeepEqual(names, []string{"octo/api", "octo/web"}) || !reflect.DeepEqual(ids, []int64{1, 5}) {
		t.Fatalf("active repositories = %v %v", names, ids)
	}
	if want := []string{"octo/.hidden", "octo/-dash", "not-a-repository", "octo/.archived"}; !reflect.DeepEqual(skipped, want) {
		t.Fatalf("skipped = %v, want %v", skipped, want)
	}
	removed, _ := diffRepositories([]string{"octo/.hidden", "octo/-dash", "octo/.archived", "octo/gone"}, append(names, skipped...))
	if !reflect.DeepEqual(removed, []string{"octo/gone"}) {
		t.Fatalf("skipped names counted as removals: %v", removed)
	}
}

func TestActiveRepositoriesEmpty(t *testing.T) {
	names, ids, skipped := activeRepositories(nil)
	if len(skipped) != 0 || len(names) != 0 || len(ids) != 0 {
		t.Fatalf("got %v %v %v, want empty", names, ids, skipped)
	}
}

type refreshPageFixture struct {
	nativeScopeFixture
	next int
	err  error
}

func (f refreshPageFixture) ListRepositoriesPage(ctx context.Context, installation int64, page int) ([]githubapp.Repository, int, githubquota.ResponseQuota, error) {
	if page == 1 {
		items, _, quota, err := f.nativeScopeFixture.ListRepositoriesPage(ctx, installation, page)
		return items, f.next, quota, err
	}
	return []githubapp.Repository{{ID: 5, FullName: "octo/web"}}, 0, githubquota.ResponseQuota{}, f.err
}

func TestScopeDiscoverySkipsInvalidNamesWithoutRemovingThem(t *testing.T) {
	b := volatileBackfill(t)
	ctx := t.Context()
	if err := b.Queue.Ensure(ctx); err != nil {
		t.Fatal(err)
	}
	if err := b.Enrollment.AddRepositories(ctx, 7, []string{"octo/api"}); err != nil {
		t.Fatal(err)
	}
	// Preserve a previously recorded reference even if current validation rejects it.
	if _, err := b.Enrollment.Metadata.AddMembers(ctx, installationRepositoriesKey(7), "octo/.hidden"); err != nil {
		t.Fatal(err)
	}
	client := refreshPageFixture{nativeScopeFixture: nativeScopeFixture{
		repositories: map[int64][]githubapp.Repository{7: {
			{ID: 1, FullName: "Octo/API"}, {ID: 2, FullName: "octo/.hidden"},
			{ID: 3, FullName: "octo/-dash"}, {ID: 4, FullName: "octo/old", Archived: true},
		}},
	}, next: 2}
	refresher := ScopeRefresher{Client: client, Quota: &fakeRunQuota{known: true}, QuotaApp: "github-app-123"}
	if err := refresher.discover(ctx, b.Enrollment, b.Queue, nil, 7); err != nil {
		t.Fatal(err)
	}
	repositories, err := b.Enrollment.RepositoriesForInstallation(ctx, 7)
	if err != nil || !reflect.DeepEqual(repositories, []string{"octo/.hidden", "octo/api", "octo/web"}) {
		t.Fatalf("enrollment = %v, %v", repositories, err)
	}
	leases, err := b.Queue.Lease(ctx, "discovery-test", 10, 0)
	if err != nil || len(leases) != 1 || leases[0].Task.Repository != "octo/web" || leases[0].Task.Erase {
		t.Fatalf("unexpected collection or erasure work: %+v, %v", leases, err)
	}
}

func TestScopeDiscoveryFailureDoesNotPublishPartialEnumeration(t *testing.T) {
	for _, failure := range []string{"transport", "non-advancing page", "bound"} {
		t.Run(failure, func(t *testing.T) {
			b := volatileBackfill(t)
			ctx := t.Context()
			if err := b.Queue.Ensure(ctx); err != nil {
				t.Fatal(err)
			}
			if err := b.Enrollment.AddRepositories(ctx, 7, []string{"octo/kept"}); err != nil {
				t.Fatal(err)
			}
			client := refreshPageFixture{nativeScopeFixture: nativeScopeFixture{
				repositories: map[int64][]githubapp.Repository{7: {
					{ID: 1, FullName: "octo/new"}, {ID: 2, FullName: "octo/.hidden"},
				}},
			}, next: 2}
			refresher := ScopeRefresher{Quota: &fakeRunQuota{known: true}, QuotaApp: "github-app-123"}
			switch failure {
			case "transport":
				client.err = errors.New("page request failed")
			case "non-advancing page":
				client.next = 1
			case "bound":
				refresher.RepositoryLimit = 2
			}
			refresher.Client = client
			if err := refresher.discover(ctx, b.Enrollment, b.Queue, nil, 7); err == nil {
				t.Fatal("expected enumeration failure")
			}
			repositories, err := b.Enrollment.RepositoriesForInstallation(ctx, 7)
			if err != nil || !reflect.DeepEqual(repositories, []string{"octo/kept"}) {
				t.Fatalf("partial enumeration changed enrollment: %v, %v", repositories, err)
			}
			if depth, err := b.Queue.Depth(ctx); err != nil || depth != 0 {
				t.Fatalf("partial enumeration queued work: %d, %v", depth, err)
			}
		})
	}
}

func TestDiffRepositories(t *testing.T) {
	for _, tc := range []struct {
		name              string
		previous, current []string
		wantRemoved       []string
		wantPrevious      []string
	}{
		{"none previous", nil, []string{"octo/api"}, nil, nil},
		{"unchanged", []string{"octo/api"}, []string{"octo/api"}, nil, []string{"octo/api"}},
		{"removed keeps previous order", []string{"octo/b", "octo/a", "octo/c"}, []string{"octo/a"},
			[]string{"octo/b", "octo/c"}, []string{"octo/a", "octo/b", "octo/c"}},
		{"added only", []string{"octo/a"}, []string{"octo/a", "octo/new"}, nil, []string{"octo/a"}},
		{"all removed", []string{"octo/a"}, nil, []string{"octo/a"}, []string{"octo/a"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			removed, previousSet := diffRepositories(tc.previous, tc.current)
			if !reflect.DeepEqual(removed, tc.wantRemoved) {
				t.Fatalf("removed = %v, want %v", removed, tc.wantRemoved)
			}
			if len(previousSet) != len(tc.wantPrevious) {
				t.Fatalf("previous set = %v, want %v", previousSet, tc.wantPrevious)
			}
			for _, name := range tc.wantPrevious {
				if !previousSet[name] {
					t.Fatalf("previous set missing %q: %v", name, previousSet)
				}
			}
		})
	}
}
