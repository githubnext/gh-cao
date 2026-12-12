package collect

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/githubnext/gh-cao/server/internal/mining"
)

func miningOutcome(t *testing.T) mining.Outcome {
	t.Helper()
	now := time.Now().UTC().Truncate(time.Second)
	return mining.Outcome{Repository: "octo/api", Number: 12, URL: "https://github.com/octo/api/issues/12",
		State: "closed", StateReason: "completed", CloseActor: "User", DispositionAt: &now,
		UpdatedAt: now, ObservedAt: now, Source: "github-webhook"}
}

func TestMinedEvidenceIsDurableOrderedAndErased(t *testing.T) {
	ctx := t.Context()
	lake := Lake{Directory: t.TempDir()}
	if err := lake.Prepare(); err != nil {
		t.Fatal(err)
	}
	newer := miningOutcome(t)
	older := newer
	older.State, older.StateReason, older.CloseActor, older.DispositionAt = "open", "", "", nil
	older.UpdatedAt = newer.UpdatedAt.Add(-time.Second)
	for _, observation := range []mining.Outcome{newer, older, newer} {
		if err := lake.recordMining(ctx, "octo/api", nil, &observation); err != nil {
			t.Fatal(err)
		}
	}
	packet, before, err := readMiningPacket(lake.miningPath("octo/api"))
	if err != nil || len(packet.Outcomes) != 1 || packet.Outcomes[0].State != "closed" {
		t.Fatalf("out-of-order observation replaced truth: %+v, %v", packet, err)
	}
	if err := lake.recordMining(ctx, "octo/api", nil, &newer); err != nil {
		t.Fatal(err)
	}
	_, after, err := readMiningPacket(lake.miningPath("octo/api"))
	if err != nil || string(before) != string(after) {
		t.Fatal("replay changed durable evidence")
	}
	conflict := newer
	conflict.StateReason = "not_planned"
	if err := lake.recordMining(ctx, "octo/api", nil, &conflict); err == nil {
		t.Fatal("conflicting same-time disposition was silently resolved")
	}
	if err := lake.ForgetContext(ctx, "octo/api"); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(lake.miningPath("octo/api")); !os.IsNotExist(err) {
		t.Fatalf("withdrawal retained mined evidence: %v", err)
	}
}

func TestEpisodeArtifactsAndCachedBackfillNeedRecordedIdentity(t *testing.T) {
	lake := Lake{Directory: t.TempDir()}
	if err := lake.Prepare(); err != nil {
		t.Fatal(err)
	}
	logs := t.TempDir()
	path := filepath.Join(lake.ShardDirectory(), lake.ShardPrefix("octo/api")+"1.jsonl")
	if err := os.WriteFile(path, []byte(`{"kind":"run","run":{"repository":"octo/api","run_id":42,"run_attempt":2}}`), 0o600); err != nil {
		t.Fatal(err)
	}
	artifact := `{"repository":"octo/api","run_id":42,"run_attempt":"2","context":{
		"episode_id":"root:1","hop_id":"hop:2","parent_hop_id":"hop:1","run_id":"41","repo":"octo/root"}}`
	if err := os.WriteFile(filepath.Join(logs, "aw_info.json"), []byte(artifact), 0o600); err != nil {
		t.Fatal(err)
	}
	for range 2 {
		if err := lake.mineDownloadedInfo(t.Context(), "octo/api", logs); err != nil {
			t.Fatal(err)
		}
	}
	cached := `{"kind":"run","run":{"repository":"octo/api","run_id":42,"run_attempt":2,"context":{"episode_id":"root:1","hop_id":"hop:2","parent_hop_id":"hop:1"}}}` + "\n" +
		`{"kind":"run","run":{"repository":"octo/api","run_id":43,"run_attempt":"1","aw_info":{"context":{"episode_id":"root:1","hop_id":"hop:3","parent_hop_id":"hop:2"}},` +
		`"episode_hops":[{"run_id":43,"repository":"octo/api","hop_id":"hop:4","parent_hop_id":"hop:3","caller_run_id":"43","caller_repository":"octo/api","evidence":["context.episode_id","context.hop_id"]}]}}`
	if err := os.WriteFile(path, []byte(cached), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := lake.mineCachedInfo(t.Context(), "octo/api"); err != nil {
		t.Fatal(err)
	}
	packet, _, err := readMiningPacket(lake.miningPath("octo/api"))
	if err != nil || len(packet.Episodes) != 3 || packet.Episodes[0].Context.EpisodeID != "root:1" ||
		packet.Episodes[0].Context.RunID != "41" || packet.Episodes[2].Context.HopID != "hop:4" {
		t.Fatalf("episode backfill = %+v, %v", packet, err)
	}
	conflict := strings.Replace(artifact, `"root:1"`, `"different-root"`, 1)
	if err := os.WriteFile(filepath.Join(logs, "aw_info.json"), []byte(conflict), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := lake.mineDownloadedInfo(t.Context(), "octo/api", logs); err == nil {
		t.Fatal("conflicting recorded lineage was accepted")
	}
}

func parseCachedRun(t *testing.T, raw string) cachedRun {
	t.Helper()
	var run cachedRun
	if err := json.Unmarshal([]byte(raw), &run); err != nil {
		t.Fatal(err)
	}
	return run
}

func TestCachedRunRecordedContext(t *testing.T) {
	none := parseCachedRun(t, `{"run_id":1,"context":{"episode_id":"  "}}`)
	if recorded, err := none.recordedContext(); recorded != nil || err != nil {
		t.Fatalf("blank episode = %+v, %v", recorded, err)
	}
	agreeing := parseCachedRun(t, `{"context":{"episode_id":"e","hop_id":"h"},"aw_info":{"context":{"episode_id":"e","hop_id":"h"}}}`)
	if recorded, err := agreeing.recordedContext(); err != nil || recorded == nil || recorded.EpisodeID != "e" {
		t.Fatalf("agreeing contexts = %+v, %v", recorded, err)
	}
	conflicting := parseCachedRun(t, `{"context":{"episode_id":"e"},"aw_info":{"context":{"episode_id":"other"}}}`)
	if _, err := conflicting.recordedContext(); err == nil {
		t.Fatal("conflicting recorded contexts were accepted")
	}
}

func TestCachedRunEpisodeContextsRequireRecordedHopIdentity(t *testing.T) {
	recorded := mining.Context{EpisodeID: "e", HopID: "h1", RootRepo: "octo/root"}
	run := parseCachedRun(t, `{"episode_hops":[
		{"run_id":"7","repository":"OCTO/api","hop_id":"h2","parent_hop_id":"h1","caller_run_id":"6","evidence":["context.episode_id"]},
		{"run_id":"7","hop_id":"unrecorded","evidence":["other"]},
		{"run_id":"7","hop_id":"","evidence":["context.episode_id"]}]}`)
	contexts, err := run.episodeContexts(recorded, "7", "octo/api")
	if err != nil || len(contexts) != 2 || contexts[1].HopID != "h2" || contexts[1].RootRepo != "octo/root" || contexts[1].RunID != "6" {
		t.Fatalf("contexts = %+v, %v", contexts, err)
	}
	if _, err := run.episodeContexts(recorded, "8", "octo/api"); err == nil {
		t.Fatal("hop from another run was accepted")
	}
	if _, err := run.episodeContexts(recorded, "7", "octo/other"); err == nil {
		t.Fatal("hop from another repository was accepted")
	}
}

func TestScanCachedMembershipsBoundaries(t *testing.T) {
	scan := func(content string) ([]mining.Membership, map[string]bool, error) {
		path := filepath.Join(t.TempDir(), "shard.jsonl")
		if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
			t.Fatal(err)
		}
		var memberships []mining.Membership
		identities := map[string]bool{}
		err := scanCachedMemberships(t.Context(), path, "octo/api", &memberships, identities)
		return memberships, identities, err
	}
	memberships, identities, err := scan("\n" + `{"kind":"other","run":{"run_id":1}}` + "\n" +
		`{"kind":"run","run":{"run_id":5,"run_attempt":1}}` + "\n")
	if err != nil || len(memberships) != 0 || !identities["5:1"] {
		t.Fatalf("unrecorded run = %+v, %v, %v", memberships, identities, err)
	}
	if _, _, err := scan(`{"kind":"run","run":{"run_id":5,"context":{"episode_id":"e"}}}`); err == nil {
		t.Fatal("recorded lineage without an attempt was accepted")
	}
	if _, _, err := scan(`{"kind":"run","run":{"run_id":"abc","run_attempt":1,"context":{"episode_id":"e"}}}`); err == nil {
		t.Fatal("recorded lineage with an invalid run identity was accepted")
	}
	if _, _, err := scan("not json"); err == nil {
		t.Fatal("malformed shard line was accepted")
	}
}
