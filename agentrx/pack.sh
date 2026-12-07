#!/usr/bin/env bash
# Build the AgentRx evidence pack for one selected run, and install the
# `agentrx` command. Shared by the CAO workers (agentrx-diagnose, agentrx-cost).
#
#   SOURCE_REPO=owner/repo RUN_ID=<id|none> GH_TOKEN=... bash agentrx/pack.sh
#
# Same steps as the standalone analyzer: the specification is the workflow
# source AT THE COMMIT THAT RAN, read from the session's workflow.info event.
set -uo pipefail
W=/tmp/gh-aw/agent/agentrx
R=$W/raw
mkdir -p "$R"

if gh api "repos/$SOURCE_REPO" --jq .full_name > "$R/preflight.txt" 2>&1; then
  echo "reachable" >> "$R/preflight.txt"
else
  echo "UNREACHABLE" >> "$R/preflight.txt"
fi
echo "${RUN_ID:-none}" > "$R/run_id.txt"

if [ -n "${RUN_ID:-}" ] && [ "$RUN_ID" != "none" ]; then
  gh run download "$RUN_ID" --repo "$SOURCE_REPO" --name usage --dir "$R/usage" 2>>"$R/download.err" || true
  gh run download "$RUN_ID" --repo "$SOURCE_REPO" --name agent --dir "$R/agent" 2>>"$R/download.err" || true
  gh api "repos/$SOURCE_REPO/actions/runs/$RUN_ID/jobs?per_page=100" > "$R/jobs.json" 2>/dev/null || echo '{}' > "$R/jobs.json"
else
  echo '{}' > "$R/jobs.json"
fi

SESSION=$(find "$R/usage" -name aw_session.jsonl 2>/dev/null | head -1)
if [ -n "$SESSION" ]; then
  read -r SRC_PATH SRC_SHA < <(node -e '
    const fs = require("fs");
    for (const l of fs.readFileSync(process.argv[1], "utf8").split("\n")) {
      try { const e = JSON.parse(l);
        if (e.type === "workflow.info") {
          const ref = (e.data.workflowRef || "").split("@")[0];
          const p = ref.split("/").slice(2).join("/").replace(/\.lock\.yml$/, ".md");
          console.log(p + " " + (e.data.sha || "")); process.exit(0); }
      } catch {}
    }' "$SESSION")
  if [ -n "${SRC_PATH:-}" ]; then
    gh api "repos/$SOURCE_REPO/contents/$SRC_PATH?ref=$SRC_SHA" --jq .content 2>/dev/null \
      | base64 -d > "$R/source.md" 2>/dev/null || rm -f "$R/source.md"
  fi
fi

node agentrx/prepare.cjs --session "$R/usage" --agent-dir "$R/agent" \
  --jobs "$R/jobs.json" --source "$R/source.md" --out "$W"
cat "$R/preflight.txt"
ls -la "$W"

# The raw downloads still contain the failed agent's stated reason unredacted.
# The pack above is the redacted copy the worker reads, so close the raw
# directories to it. Permissions only; nothing is deleted.
for d in "$R/usage" "$R/agent" "$R/probe"; do
  if [ -d "$d" ]; then chmod 000 "$d"; fi
done
# The checker the worker runs must stay the one that was installed.
chmod a-w "$W"/*.cjs "$W/sealed" "$W/sealed"/* 2>/dev/null || true

# Recurrence evidence: earlier runs of the same workflow, replayed offline by
# `agentrx recur` once the constraints are final. Download only; nothing is deleted.
if [ -n "${RUN_ID:-}" ] && [ "$RUN_ID" != "none" ]; then
  node agentrx/history.cjs --repo "$SOURCE_REPO" --run "$RUN_ID" --dir "$W/history" --n "${HISTORY_N:-20}" || echo "history unavailable"
  # Earlier findings: constraints of earlier AgentRx issues about the same workflow,
  # re-checked on this run by `agentrx prior`. Download only; nothing is deleted.
  WF_NAME=$(node -e 'try { const s = require(process.argv[1]); console.log((s.chosen && s.chosen.name) || ""); } catch {}' "$R/selection.json")
  if [ -n "$WF_NAME" ] && [ -n "${OUT_REPO:-}" ]; then
    node agentrx/prior.cjs fetch --out-repo "$OUT_REPO" --name "$WF_NAME" --dir "$W/prior" --max 5 || echo "prior findings unavailable"
  fi
fi

# One command, `agentrx`, so the bash allowlist can name it like `cat`.
echo '#!/bin/sh' | sudo tee /usr/local/bin/agentrx > /dev/null
echo 'exec node /tmp/gh-aw/agent/agentrx/check.cjs "$@"' | sudo tee -a /usr/local/bin/agentrx > /dev/null
sudo chmod 755 /usr/local/bin/agentrx
command -v agentrx
