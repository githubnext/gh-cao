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
steps:
  - name: Checkout repository
    uses: actions/checkout@3d3c42e5aac5ba805825da76410c181273ba90b1  # v7.0.1
    with:
      persist-credentials: false
  - name: Setup Node.js
    uses: actions/setup-node@8fccf151e3ba8038c300f83b40c8fd1e94f9c5ce  # v7.2.0
    with:
      node-version: 24
      cache: npm
  - name: Install dependencies
    run: npm ci
  - name: Install dashboard dependencies
    run: npm ci --prefix dashboard/site
  - name: Set up Go
    uses: actions/setup-go@d8cbb8045d7f43706b9177cceb36c1f91a6644d5  # v7.1.0
    with:
      go-version-file: go.mod
      cache-dependency-path: |
        go.sum
        server/go.sum
        internal/dashboardquery/go.sum
  # Dashboard fixtures accept only numeric-loopback PostgreSQL. A job service
  # with a published port would need the docker-sudo-iptables agent runtime, so
  # the validators get a disposable container that is removed before the agent
  # starts.
  - name: Start disposable PostgreSQL
    id: postgres
    run: |
      container="$(docker run --detach --rm --publish 127.0.0.1::5432 \
        --env POSTGRES_DB=cao_contracts --env POSTGRES_HOST_AUTH_METHOD=trust \
        postgres:16-alpine@sha256:721873c34ceb9f8d8fc265984940dc982404c105f19ad51be9fdc5970a6080ea \
        -c max_locks_per_transaction=512)"
      echo "container=$container" >> "$GITHUB_OUTPUT"
      # TCP readiness: the entrypoint's initialization server listens only on its socket.
      for ((attempt = 1; attempt <= 60; attempt++)); do
        if docker exec "$container" pg_isready -h 127.0.0.1 -U postgres -d cao_contracts; then break; fi
        sleep 1
      done
      docker exec "$container" pg_isready -h 127.0.0.1 -U postgres -d cao_contracts
      port="$(docker port "$container" 5432/tcp | head -n 1)"
      echo "port=${port##*:}" >> "$GITHUB_OUTPUT"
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
      POSTGRES_URL: postgresql://postgres@127.0.0.1:${{ steps.postgres.outputs.port }}/cao_contracts?sslmode=disable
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
  - name: Remove disposable PostgreSQL
    if: always() && steps.postgres.outputs.container != ''
    env:
      POSTGRES_CONTAINER: ${{ steps.postgres.outputs.container }}
    run: docker rm --force "$POSTGRES_CONTAINER"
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
