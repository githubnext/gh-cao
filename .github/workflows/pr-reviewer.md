---
description: "Reviews pull requests that change workflow contracts by compiling and validating all agentic workflow validators."
name: "Workflow PR Validator"
on:
  pull_request:
    types: [ready_for_review]
    paths:
      - ".github/workflows/*.md"
  workflow_dispatch:
max-ai-credits: 350
max-daily-ai-credits: -1
timeout-minutes: 45
run-name: "PR workflow review · #${{ github.event.pull_request.number || github.run_number }}"
concurrency:
  group: "${{ github.workflow }}-${{ github.event.pull_request.number || github.ref }}"
  cancel-in-progress: true
permissions:
  contents: read
  pull-requests: read
  actions: read
  copilot-requests: write
strict: true
tools:
  github:
    mode: remote
    min-integrity: approved
    toolsets: [pull_requests, repos]
  agentic-workflows: true
  cli-proxy: true
network:
  allowed:
    - defaults
    - github
    - node
# The validator commands need the environment CI gives them: a Postgres with
# partition-heavy fixtures, the dashboard site dependencies, a native dashboard
# build and the pinned gh-aw compiler.
services:
  postgres:
    image: postgres:16-alpine@sha256:721873c34ceb9f8d8fc265984940dc982404c105f19ad51be9fdc5970a6080ea
    env:
      POSTGRES_DB: cao_contracts
      POSTGRES_HOST_AUTH_METHOD: trust
    # No published port: only the runner steps below use it, through the
    # container's bridge address; the agent never reaches it.
    options: >-
      --health-cmd "pg_isready -U postgres -d cao_contracts"
      --health-interval 2s
      --health-timeout 2s
      --health-retries 30
steps:
  - name: Checkout repository
    uses: actions/checkout@3d3c42e5aac5ba805825da76410c181273ba90b1  # v7.0.1
    with:
      persist-credentials: false
  - name: Setup Node.js
    uses: actions/setup-node@820762786026740c76f36085b0efc47a31fe5020  # v7.0.0
    with:
      node-version: 24
      cache: npm
  - name: Install dependencies
    run: npm ci
  - name: Install dashboard dependencies
    run: npm ci --prefix dashboard/site
  - name: Set up Go
    uses: actions/setup-go@b7ad1dad31e06c5925ef5d2fc7ad053ef454303e # v7
    with:
      go-version-file: go.mod
      cache-dependency-path: |
        go.sum
        server/go.sum
        internal/dashboardquery/go.sum
  - name: Prepare partition-heavy PostgreSQL fixtures
    id: postgres-fixtures
    env:
      POSTGRES_CONTAINER: ${{ job.services.postgres.id }}
    run: |
      docker exec "$POSTGRES_CONTAINER" psql -U postgres -d cao_contracts -c 'ALTER SYSTEM SET max_locks_per_transaction=512'
      docker restart "$POSTGRES_CONTAINER"
      for ((attempt = 1; attempt <= 30; attempt++)); do
        if docker exec "$POSTGRES_CONTAINER" pg_isready -U postgres -d cao_contracts; then break; fi
        sleep 1
      done
      docker exec "$POSTGRES_CONTAINER" pg_isready -U postgres -d cao_contracts
      # Read the address after the restart, which can reassign it.
      postgres_host="$(docker inspect --format '{{range .NetworkSettings.Networks}}{{.IPAddress}}{{end}}' "$POSTGRES_CONTAINER")"
      echo "host=$postgres_host" >> "$GITHUB_OUTPUT"
  - name: Build native dashboard contracts
    run: |
      mkdir -p .tmp
      go -C server build -o ../.tmp/cao-dashboard ./cmd/cao-dashboard
      go test -c -o /dev/null ./internal/cli
  - name: Install gh-aw
    uses: ./.github/actions/setup-gh-aw
  - name: Run all validator commands
    shell: bash
    env:
      POSTGRES_URL: postgresql://postgres@${{ steps.postgres-fixtures.outputs.host }}:5432/cao_contracts?sslmode=disable
      CAO_DASHBOARD_EXECUTABLE: ${{ github.workspace }}/.tmp/cao-dashboard
    run: |
      set -euo pipefail
      mkdir -p /tmp/gh-aw/agent/pr-reviewer
      SUMMARY=/tmp/gh-aw/agent/pr-reviewer/validator-summary.json

      run_cmd() {
        local name="$1"
        shift
        local log_file="/tmp/gh-aw/agent/pr-reviewer/${name}.log"
        set +e
        "$@" >"$log_file" 2>&1
        local status=$?
        set -e
        jq --arg name "$name" --arg log "$log_file" --argjson status "$status" \
          '.checks += [{name: $name, status: $status, log: $log}]' \
          "$SUMMARY" > "${SUMMARY}.tmp"
        mv "${SUMMARY}.tmp" "$SUMMARY"
      }

      printf '{"checks":[]}\n' > "$SUMMARY"
      run_cmd test_unit npm run test:unit
      run_cmd test_integration npm run test:integration
      run_cmd test_load npm run test:load
      run_cmd docs_build npm run docs:build

      jq '
        .failed = ([.checks[] | select(.status != 0)] | length) |
        .passed = ([.checks[] | select(.status == 0)] | length)
      ' "$SUMMARY" > "${SUMMARY}.tmp"
      mv "${SUMMARY}.tmp" "$SUMMARY"
safe-outputs:
  create-pull-request-review-comment:
    max: 20
  submit-pull-request-review:
    max: 1
    allowed-events: [COMMENT, REQUEST_CHANGES]
---

# Workflow PR Validator

Review this pull request as a workflow-validator reviewer.

## Required execution policy

1. Read `/tmp/gh-aw/agent/pr-reviewer/validator-summary.json`.
2. Confirm every listed validator command ran.
3. For each failed command, read the paired log file and extract concrete failing checks or stack traces.
4. Run the `compile` tool (via the `agentic-workflows` CLI proxy, e.g. `agentic-workflows compile`) to validate that all agentic workflows still compile; treat a non-zero result as a failed `compile_validate` check and capture its output for review comments.
5. Parse the `compile` output for compiler warnings or errors and add line-level pull-request review comments when the output includes a path and line that can be mapped to files in this pull request.
6. Submit exactly one pull request review:
   - Use `REQUEST_CHANGES` if any validator failed.
   - Use `COMMENT` if all validators passed.

## Validation contract

Treat these commands as the full validator contract for this repository:

- `npm run test:unit`
- `npm run test:integration`
- `npm run test:load`
- `agentic-workflows compile` (CLI-proxy equivalent of `gh aw compile`)
- `npm run docs:build`

## Review output rules

- Keep the review concise and factual.
- Report each validator status (`pass`/`fail`) in a checklist.
- For failures, include only actionable details from logs.
- Use `create-pull-request-review-comment` for compiler warnings/errors from the `compile` output when a concrete file and line are available.
- Do not create duplicate review comments for the same finding.
- In every inline comment and overall review body, use `###` for every heading; never use `#`, `##`, or `####` and deeper headings. Put every Markdown table inside a clearly named `<details>` element.
- Do not approve the pull request.
- Do not use emoji in error text.
