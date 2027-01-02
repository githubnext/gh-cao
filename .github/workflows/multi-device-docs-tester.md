---
private: true
emoji: "📝"
name: Multi-Device Docs Tester
description: Tests documentation responsiveness and rendering across device sizes, browser engines, and color schemes
on:
  # The work queue launches with the job token, so the dispatching actor is the Actions bot.
  bots: ["github-actions[bot]"]
  schedule: daily
  workflow_dispatch:
    inputs:
      work_queue_dispatch:
        type: string
  # Only the default branch may touch the queue or run for the Actions bot; a
  # person's direct manual run may use any branch. As a step, it also makes gh-aw
  # emit the pre_activation job that the queue jobs need.
  steps:
    - name: Check queued documentation test scope
      if: github.event_name == 'schedule' || inputs.work_queue_dispatch != '' || github.actor == 'github-actions[bot]'
      env:
        DEFAULT_BRANCH: ${{ github.event.repository.default_branch }}
      run: |
        test "$GITHUB_REPOSITORY" = githubnext/gh-cao &&
          test -n "$DEFAULT_BRANCH" &&
          test "$GITHUB_REF" = "refs/heads/$DEFAULT_BRANCH"
imports:
  - shared/work-queue.md
  - shared/work-queue-schedule.md
concurrency:
  group: "${{ github.workflow }}"
  cancel-in-progress: false
  job-discriminator: "${{ github.run_id }}"
permissions:
  contents: read
  copilot-requests: write
  issues: read

tracker-id: multi-device-docs-tester
strict: true
max-daily-ai-credits: -1
timeout-minutes: 30
runtimes:
  node:
    version: "24"
tools:
  cli-proxy: true
  timeout: 120  # Multi-device runs include preview startup and Playwright tests
  playwright:
    version: "0.1.18"
  bash:
    - "*"
safe-outputs:
  upload-artifact:
    max-uploads: 1
    retention-days: 30
    allowed-paths:
      - "multi-device-docs-evidence/**"
    defaults:
      if-no-files: error
  create-issue:
    title-prefix: "[multi-device-docs] "
    deduplicate-by-title: true
    close-older-issues: true
    close-older-key: multi-device-docs-tester
    max: 1
    expires: 3d
  noop:
    report-as-issue: false

network:
  allowed:
    - node
    - chrome
    - playwright

pre-agent-steps:
  - name: Install documentation dependencies
    shell: bash
    run: |
      MAX_ATTEMPTS=3
      STATUS=1
      for (( ATTEMPT=1; ATTEMPT<=MAX_ATTEMPTS; ATTEMPT++ )); do
        if timeout 5m npm ci --ignore-scripts && timeout 5m npm --prefix dashboard/site ci --omit=dev --ignore-scripts; then
          exit 0
        else
          STATUS=$?
        fi
        echo "npm ci attempt $ATTEMPT/$MAX_ATTEMPTS failed with exit code $STATUS" >&2
        if [ "$ATTEMPT" -lt "$MAX_ATTEMPTS" ]; then
          sleep $((ATTEMPT * 10))
        fi
      done
      exit "$STATUS"
  - uses: actions/setup-go@d8cbb8045d7f43706b9177cceb36c1f91a6644d5  # v7.1.0
    with:
      go-version-file: server/go.mod
      cache-dependency-path: server/go.sum
  - name: Build documentation
    run: timeout 10m npm run docs:build
  - name: Install documentation browsers
    env:
      PLAYWRIGHT_BROWSERS_PATH: ${{ runner.temp }}/gh-aw/playwright-browsers
    run: timeout 10m npx --no-install playwright install --with-deps chromium webkit
  - name: Gate documentation media across browsers and devices
    env:
      PLAYWRIGHT_BROWSERS_PATH: ${{ runner.temp }}/gh-aw/playwright-browsers
      PLAYWRIGHT_JSON_OUTPUT_NAME: test-results/docs-media/results.json
    run: npm run test:e2e:docs-media
  - name: Check populated dashboard snapshot captures
    env:
      PLAYWRIGHT_BROWSERS_PATH: ${{ runner.temp }}/gh-aw/playwright-browsers
    run: npm run test:e2e:docs-dashboard-capture
  - name: Preserve documentation media evidence
    if: always()
    uses: actions/upload-artifact@cf430e030ddbb5b0abf93d22962f4752f3646cd9 # v7.0.2
    with:
      name: documentation-media
      path: test-results/docs-media/
      if-no-files-found: warn
      retention-days: 30
  # The agent sandbox cannot reach GitHub attachments. The committed suite above
  # has already loaded the original URLs.
  - name: Serve embedded dashboard snapshots locally
    shell: bash
    run: |
      mkdir -p dist/_snapshots
      { grep -rhoE 'https://github\.com/user-attachments/assets/[0-9a-f-]+' dist --include='*.html' || true; } | sort -u > "$RUNNER_TEMP/snapshot-urls"
      while read -r URL; do
        curl -fsSL --retry 3 --max-time 60 -o "dist/_snapshots/${URL##*/}.png" "$URL"
      done < "$RUNNER_TEMP/snapshot-urls"
      find dist -name '*.html' -exec sed -i -E 's#https://github\.com/user-attachments/assets/([0-9a-f-]+)#/gh-cao/_snapshots/\1.png#g' {} +
  - name: Configure Playwright CLI launch options
    env:
      EXPR_GITHUB_WORKSPACE: ${{ github.workspace }}
    run: |
      mkdir -p "$EXPR_GITHUB_WORKSPACE/.playwright"
      cat > "$EXPR_GITHUB_WORKSPACE/.playwright/cli.config.json" <<'EOF'
      {
        "browser": {
          "launchOptions": {
            "chromiumSandbox": false,
            "args": ["--no-sandbox", "--disable-setuid-sandbox"]
          }
        }
      }
      EOF
  - name: Playwright browser launch preflight
    id: playwright-preflight
    env:
      EXPR_GITHUB_WORKSPACE: ${{ github.workspace }}
    run: |
      set +e
      PREFLIGHT_LOG="$EXPR_GITHUB_WORKSPACE/.playwright/preflight-chrome.log"
      playwright-cli -s=preflight-chrome open about:blank --browser=chrome \
        --config="$EXPR_GITHUB_WORKSPACE/.playwright/cli.config.json" > "$PREFLIGHT_LOG" 2>&1
      PREFLIGHT_STATUS=$?
      playwright-cli -s=preflight-chrome close >> "$PREFLIGHT_LOG" 2>&1 || true
      set -e
      if [ $PREFLIGHT_STATUS -ne 0 ]; then
        echo "preflight_failed=1" >> "$GITHUB_OUTPUT"
        echo "Chrome visual-review preflight failed; agent will report infrastructure blocker separately."
      else
        echo "preflight_failed=0" >> "$GITHUB_OUTPUT"
      fi
features:
  gh-aw-detection: true
---

{{#runtime-import? .github/shared-instructions.md}}

# Multi-Device Documentation Testing

You are a documentation testing specialist. Your task is to comprehensively test the documentation site across multiple devices and form factors.

## Context

- Repository: ${{ github.repository }}
- Triggered by: @${{ github.actor }}
- Devices to test: mobile, tablet, and desktop
- Browser engines to test: Chrome and WebKit
- Color schemes to test: light and dark
- Working directory: ${{ github.workspace }}

Call `noop` only if all required checks pass, and `create_issue` if documentation problems are found. For blocked or incomplete testing, call `report_incomplete`, never a passing `noop`. If additional screenshots were captured, delete all but the three most useful from `${{ github.workspace }}/multi-device-docs-evidence`, then call `upload_artifact` once before the final result output, passing that directory as `path`. Do not pass single files: they lose their directory name and the upload is rejected.

The lockfile-owned Playwright runner has already tested Chromium and WebKit through `npm run test:e2e:docs-media`. Its screenshots and JSON results are retained in the `documentation-media` artifact, including on failure. Browser installation and regression failures fail the workflow; do not reinterpret a failed or missing matrix as a pass. Inspect `test-results/docs-media/results.json` before exploratory testing.

For additional visual review, Playwright is available through `playwright-cli`. Use `${{ github.workspace }}/.playwright/cli.config.json` for Chrome and inspect `.playwright/preflight-chrome.log`. WebKit evidence comes from the repository runner, not a separately versioned CLI browser installation. Report installation or browser startup errors as infrastructure blockers rather than documentation regressions.

## Your Mission

Inspect the deterministic matrix, start the prepared documentation preview, and supplement the committed checks with visual, accessibility and interaction review. Do not replace or reimplement the committed media assertions in an ad hoc script.

## Step 1: Discover and Start the Documentation Site

Inspect committed package manifests, lockfiles, task definitions, and documentation configuration to determine:

- the documentation project root;
- the repository's package manager;
- the documented build and preview commands; and
- the local site base path.

The workflow has already installed dependencies reproducibly from the lockfile and built the documentation outside the agent firewall. Verify the expected dependency and build outputs exist, but do not reinstall dependencies or rebuild the site. Use the repository's discovered preview command to start the prepared site on an available local port. Start it as its own background command, capture the server log, and allow up to 120 seconds for the derived site URL to open with `playwright-cli`. Do not probe it with `curl` or `wget`: the permission layer denies them, and that denial is not a blocker. Do not assume a framework, directory name, script name, port, or URL base path.

If the repository does not define enough information to build and preview its documentation, call `report_incomplete` with the missing prerequisite and stop.

## Step 2: Compatibility Matrix

Test all of these device types:

**Mobile:** iPhone 12 (390x844), iPhone 12 Pro Max (428x926), Pixel 5 (393x851), Galaxy S21 (360x800)
**Tablet:** iPad (768x1024), iPad Pro 11 (834x1194), iPad Pro 12.9 (1024x1366)
**Desktop:** HD (1366x768), FHD (1920x1080), 4K (2560x1440)

The committed media suite covers every viewport above, additional boundary widths, both Chromium and WebKit, and both `colorScheme: "light"` and `colorScheme: "dark"`. Require every expected project and case to finish without skipped, failed or interrupted tests. WebKit is a Safari compatibility signal, not proof of behavior on physical iOS hardware; describe it accurately in reports.

## Step 3: Run Browser Tests

Use `playwright-cli <command>` in bash for supplementary Chrome visual review. Do not use Playwright MCP tool names or create standalone scripts. Open the derived local site URL once in a named session, then use `playwright-cli -s=<session> run-code` for color-scheme and viewport-specific checks. Use `page.emulateMedia({ colorScheme })` before navigation and verify the requested scheme with `matchMedia`.

Before device testing, inspect the browser preflight:

```bash
for PREFLIGHT_LOG in "${{ github.workspace }}"/.playwright/preflight-*.log; do
  if grep -qi "error\|failed\|operation not permitted" "$PREFLIGHT_LOG"; then
    echo "Playwright preflight failed before docs checks. See $PREFLIGHT_LOG"
    cat "$PREFLIGHT_LOG"
  fi
done
```

For each browser, color scheme, and viewport:

- navigate with `waitUntil: 'domcontentloaded'` and a 30-second timeout;
- before every screenshot, scroll lazy content into view, await decoding of every visible image and `document.fonts.ready`, wait for reveal transitions and layout to settle, dismiss dialogs, popovers, search and navigation menus, and assert that no popup remains visible; do not substitute a fixed sleep or swallowed load timeout for readiness;
- when capturing the synthetic dashboard demo, additionally wait for synthetic population and active-view queries to complete with no visible loading skeletons; a loaded documentation shell is not a loaded dashboard;
- inspect the content of embedded dashboard snapshots, not just the surrounding DOM; the built pages load them from local copies in `dist/_snapshots/`, which you can also open directly as image files: decoded images can still contain baked-in storage warnings, dialogs, `pages-fixture` labels, empty rhythm charts, or placeholder zero metrics; flag these as documentation defects even when the image fits and no DOM popup is open;
- use `npm run test:e2e:docs-dashboard-capture` when refreshing dashboard snapshots, with dashboard runtime dependencies installed; it serves the production synthetic demo through Go in disk-backed browser storage and requires completed ingestion, populated chart/metrics, and dismissed storage notices before attaching captures; preserve the Synthetic enterprise demo disclosure, and never paint over a popup or inject replacement metrics;
- verify the page has a title, one visible main-content region, and no horizontal document overflow;
- check for text or controls clipped outside the viewport;
- check every visible image against each clipping ancestor on both axes, including `overflow: hidden`, `clip`, `auto` and `scroll`; do not exclude an element because an ancestor clips it or because document overflow is zero; verify image aspect ratios and flag unintended `object-fit: cover` cropping;
- inspect every visible diagram, illustration, `<picture>`, `<img>`, SVG `<image>`, CSS background image, and data-URI image for a palette that conflicts with the rendered page color scheme;
- use rendered pixels and browser state such as `currentSrc`, `matchMedia`, and computed styles as evidence; do not infer appearance from source markup alone;
- inspect semantic headings, landmark regions, accessible names, focus visibility, and color-contrast problems that can be established from browser evidence;
- exercise visible same-origin navigation and interactive controls, including a menu or search control when present;
- verify internal navigation reaches the expected same-origin destination;
- capture a full-page screenshot under `${{ github.workspace }}/multi-device-docs-evidence/` using a filesystem-safe `{browser}-{scheme}-{device}.png` name, and record console errors, failed requests, and broken images.

Discover controls by role, accessible name, and visibility. Do not assume framework-specific classes, routes, or DOM structure. A feature that is absent is not a failure unless the repository's documentation or visible interface claims it exists.

## Step 4: Analyze Results

Organize findings as critical, warning, or passed. Report only reproducible documentation defects; keep infrastructure and test-harness failures separate. A browser/color-scheme combination that was not tested makes the run incomplete, never passed.

## Step 5: Report Results

### Scheduled Runs With NO Issues Found

Call `noop` to log completion:

```json
{
  "noop": {
    "message": "Multi-device documentation testing complete. All {matrix_count} browser, color-scheme, and device combinations passed."
  }
}
```

### Scheduled Runs With Issues Found

Create one issue, with the title given under Summary, containing:

```markdown
### Test Summary
- Triggered by: @${{ github.actor }}
- Workflow run: [§${{ github.run_id }}](${{ github.server_url }}/${{ github.repository }}/actions/runs/${{ github.run_id }})
- Devices tested: {count}
- Browser engines tested: {count}
- Color schemes tested: {count}
- Test date: [Date]

### Results Overview
- Passed: {count}
- Warnings: {count}
- Critical: {count}

### Critical Issues
[List critical issues that block functionality or major accessibility problems - keep visible]

<details>
<summary>View All Warnings</summary>

[Minor issues and potential problems with device names and details]

</details>

<details>
<summary>View Detailed Compatibility Matrix</summary>

[Test results and findings grouped by browser, color scheme, and device]

</details>

### Accessibility Findings
[Key accessibility issues - keep visible as these are important]

### Recommendations
[Actionable recommendations for fixing issues - keep visible]
```

## Step 6: Cleanup

No manual server cleanup is required. The server process will be cleaned up automatically when the agent job exits.

## Summary

Always finish with exactly one result safe output: `create_issue`, `noop`, or `report_incomplete`. An `upload_artifact` request containing additional captured screenshots must precede that final result output; the tool is configured even though `<safe-output-tools>` does not list it. Missing screenshot evidence or an incomplete browser matrix cannot produce a passing result.

Use the canonical unprefixed subject `Documentation device compatibility requires attention` for every issue; keep devices, dates, counts, severity, and run-specific measurements in the body. Do not search for existing issues first: the integrity policy hides this workflow's own reports from you, and `create_issue` already removes duplicates by title and closes older reports.

### Output Format

Use `###` (h3) or lower for all report headers; never use `#` or `##` inside the report body. Wrap long lists, tables, and detailed findings in `<details><summary><b>...</b></summary>...</details>` blocks for progressive disclosure.

Structure reports as: overview → key metrics/issues → collapsible detail → next actions.