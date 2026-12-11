---
description: "Cracktro update playbook: new release, product changes, data refresh, all checks green, Story Rank re-run, before/after captures in PR."
---

# Update an existing Cracktro

Use for: update, upgrade or refresh a deck; pick up new release/runtime; check deck uses Cracktro well.
Update = upgrade = one pass. Pin already current: still run usage scan, product review, data refresh,
checks, Story Rank, captures.

Terms: `<skill-dir>` = installed skill (usually `.agents/skills/cracktro`). `<deck>`, `<slides>`,
`release` = from `.github/cracktro.md`. `<deck-url>` = served preview URL.

Rules:

- Work from repo root. Scratch → ignored `.cracktro-work/update/`.
- Never commit installed skill, scratch or screenshots.
- Preserve existing worktree changes.
- `#### Frozen` slide: no touch unless user names it.
- No `.github/cracktro.md`: follow `setup.md`. Never guess paths, never scaffold replacement talk.
- Read its `audience` summary and Audience section; backfill missing context via `setup.md`
  "Mine the audience" before authoring. Preserve the intended readers unless the user changes them.
  Use their goal, tone and familiarity to assess opportunities, evidence and slide complexity.
- Never invent data. Measured stays measured; illustrative labelled.
- Check can't run (missing browser, token, prereq): report as **blocked**, not pass.

## 1. Release-notes differential

1. Baseline. Record all three; report mismatch. Layout pin = baseline (not local install, not latest).
   - `release` in `.github/cracktro.md`
   - `grep cracktro-release <deck>/runtime.js`
   - `node <skill-dir>/scaffold.mjs --version` (if installed)

   Started from deck `README.md` update steps: installed skill = target already; review before pin bump.
2. Target:

   ```sh
   gh api repos/githubnext/cracktro/releases/latest --jq '{tag_name, immutable, html_url}'
   ```

   SAML token blocks public repo: verify on [public releases page](https://github.com/githubnext/cracktro/releases)
   without restricted account. Stop + report if: unverifiable, not immutable, baseline unclear.
   Never guess pin, downgrade, branch, SHA or `--pin`.
3. Read **every** release, baseline (exclusive) → target (inclusive), oldest first:
   `gh release view <tag> -R githubnext/cracktro`. Plus target's `<skill-dir>/release-notes.md`
   breaking entries. Missing detail → linked changelog/PR.
4. Product the talk covers (not just Cracktro). Since deck's last documented update or evidence baseline:
   product release notes, changelog, docs, merged changes → shipped features, changed behavior, retired
   capabilities. Sources unavailable → say so; never "no changes".
5. Write `.cracktro-work/update/diff.md`, one row per change:
   `release | kind (breaking/capability/fix/tooling/product) | API or file | slides | migration | verify`.

## 2. Usage scan + before captures

Map each diff row to real code:

```sh
rg -o --no-filename "CracktroDeck\.\w+|Cracktro[A-Z]\w*\.\w+|\baw\.\w+" <deck> -g '!runtime.js' -g '!*.min.js' | sort | uniq -c | sort -rn
rg -n "CracktroDeck\.create\(" <deck>
node <skill-dir>/story/check.mjs --inventory
```

Also record: slide count, bands; `#### Visualization`/`Rank`/`Evidence`/`Frozen` in `<slides>`;
`<deck>/refresh/` plans; optional engines loaded (graph, kinetic, treemap, UAS explorer, simulation,
voice); host build/test/CI hooks. Search deck, scripts, CI for each API/command a diff row names
(release-notes entries say where).

Write `.cracktro-work/update/usage.md`: each diff row → **affects deck** | **unused** | **unclear**.

Before any change, old runtime still in place, capture **before** of every slide (changed set unknown yet):

```sh
node <skill-dir>/verify/shoot.mjs <deck-url> --out .cracktro-work/update/before
```

No browser prereqs: report blocked; fall back to preview-loop `.stage` capture of each slide's message step.

## 3. Opportunities + change plan

Compare usage vs target: diff capabilities + guides `visual-language.md`, `slide-patterns.md`,
`data-stories.md`, `graph.md`, `kinetic.md`, `treemap.md`, `uas-explorer.md`, `simulator.md`,
`staleness.md`, `a11y.md`, `voice.md`, `speaker-notes.md`.

Look for slides that:

- hand-roll what a helper now does
- repeat an archetype inside a band
- show static text where interaction or measured data story makes takeaway clearer
- lack evidence, captions or notes
- carry stale data

Write `.cracktro-work/update/opportunities.md`: `slides | takeaway sharpened | capability | effort |
adopt/skip + reason`. Adopt only if takeaway clearer, evidence fits, layout `visualization` respected.
Never restyle just to use new thing.

Product rows:

- Update affected slide first.
- Add/remove/reorder only if: distinct new takeaway, claim now obsolete, or story sequence changed.
- No real story change: keep sequence + design.

Data (always): refresh due measurements via per-slide plans in `data-refresh.md`, incl. dates, notes,
evidence touched by changed values. Source unverifiable: keep last verified snapshot + date, report gap,
never call it fresh.

## 4. New runtime

```sh
gh skill install githubnext/cracktro "skills/cracktro@<target-tag>" --agent universal --force </dev/null
node <skill-dir>/scaffold.mjs --version
node <skill-dir>/scaffold.mjs
grep cracktro-release <deck>/runtime.js
```

- Use actual installed `<skill-dir>`.
- SAML blocks repo: Git-based install in `setup.md`, same tag. Install fails: stop + report; no method/tag switch.
- No silent overwrite of local skill/runtime customizations.
- Bump together: `release` in `.github/cracktro.md`, documented install command, CI/build/publish pins.
- Stamp must equal target.
- Scaffold refreshes engine only. Authored slides, shared deck code, HTML, captions kept → migrate in step 6.
- Optional modules (`sim`, `kinetic`, `treemap`, `graph`, `uas`) are copied only when `index.html`, `deck.js` or
  `deck/<id>.js` reference their global or file (`CracktroSim`, `CracktroGraph`, `graph.js`, …). Cracktro's own
  `#feature-*` demo data (`assets/graph/gh-aw-go.*`, `assets/uas/synthetic-fan-out.jsonl`) is copied only while a
  slide still loads it by that path. The scaffold prints the modules it copied (`optional: …`) and never deletes
  files that are already in the deck. Engine files it no longer copies (e.g. left by an older scaffold) can be
  removed in the same change if nothing in the deck loads them.
- To add an optional module later, write the slide that uses its global (adding its `<script>` tag, e.g. `sim.js`
  after `runtime.js`), then rerun `node <skill-dir>/scaffold.mjs`. To copy it before any slide uses it, run
  `node <skill-dir>/scaffold.mjs --with graph,uas` (names above, comma-separated; `uas` also brings `sim`).
- Pin unchanged: reinstall pinned release / rerun scaffold only to fix missing or stale tooling + engine.

## 5. Lint, build, fix all

Run every applicable check. Fix each finding at source. No silencing, no loosened threshold, no ignore —
except guide-documented opt-out for intentional decoration.

```sh
node <skill-dir>/scaffold.mjs --reading   # static deck; host build regenerates captions itself
for f in <deck>/*.js <deck>/deck/*.js; do node --check "$f"; done
node <skill-dir>/scaffold.mjs --validate-sources
node <skill-dir>/build/cli.mjs --check
node <skill-dir>/story/check.mjs
node <skill-dir>/refresh/evidence.mjs
node <skill-dir>/verify/arrows.mjs <deck>
node <skill-dir>/verify/smoke.mjs <deck-url>
node <skill-dir>/verify/overflow.mjs <deck-url>
```

Plus:

- Host build (captions, slide index, JSON-LD) + host tests.
- Recorded voice: regenerate affected clips, check sync (`voice.md`).
- Preview loop (`SKILL.md`): launch, navigation, step through changed slides, evidence links, clipping,
  `create` warnings, console errors.

## 6. Apply findings

1. Each **affects deck** row, oldest release first: apply migration by hand where scaffold doesn't, run
   its verify check, record result in `diff.md`.
   - **unclear** row: read code to resolve; never assume unused.
   - Target guides/starter = reference, never replacement for talk.
   - Deck composing SVG markup strings or passing `innerHTML`/`outerHTML` to `h()`/`s()`: the runtime
     throws at startup (`Pass DOM children instead of innerHTML` or `Pass SVG DOM children built with
     s() instead of markup strings`). Migrate per [release notes](release-notes.md) §v0.1.15 (search commands,
     before/after); scaffold never rewrites authored modules.
2. Apply **adopt** rows, product slide changes, data refresh.
   - Keep in sync: canonical slide list, deferred script tags, notes, captions, evidence
     (`SKILL.md` §Agent navigation and maintenance).
   - One child session per slide, max two at a time: `child-sessions.md` +
     `story-rank.md` §Remaking the selected slides. Keep slide id, `<slides>` section, voice,
     verified evidence.
3. Merge each child → regenerate captions (`node <skill-dir>/scaffold.mjs --reading` or host build) →
   archive the finished child session (`archive_session`) before starting the next → rerun step 5.

## 7. Story Rank again

Always, even data-only refresh. Procedure: `<skill-dir>/story-rank.md`.

- Fresh full-motion extract (`?motion=1`). Preview serves stale metadata → regenerate first.
- Low score = rubric + rendered capture confirm. Flags ≠ scores.
- `signals --fresh` if diff changed runtime, extractor or rubric, or stored ranks predate target.
  Else judge `signals` list (includes every step-6 slide).

Remake, worst first, guide's per-pass limits, one child session per slide:

- confirmed rubric score 0 or 1
- score dropped after update
- deferred **adopt** that explains a weak criterion
- `default-deck.md` decks: any non-frozen slide below **80/100**

Not: slide ranked last with sound scores.

Child gets: complete brief, same reviewed release for child-local install, inputs per `child-sessions.md`
(incl. shared-checkout fallback). Ranking session alone: merges, regenerates captions, runs
`rank.mjs store` (`story-rank.md` §Parallel sessions). Archive each child session once merged and done
(`child-sessions.md`). Re-rank remade slides, store, rerun step 5 after
last merge. Preview or rank prereqs missing: report blocker; no guessed scores, no evidence-free remakes.

## 8. After captures + report

Capture **after** of every slide whose code, data, runtime rendering or remake changed. Same command +
viewport; pass changed ids:

```sh
node <skill-dir>/verify/shoot.mjs <deck-url> <changed-ids> --out .cracktro-work/update/after
```

Pair by slide + message step with `before/`. New slide: no before. Removed slide: no after.

PR gets **Before / after** table: `slide id | before | after | one-line reason`. Upload + embed images
inline as PR attachments. Upload unavailable: say so in PR, list local capture paths.

Report:

- old → new release (or "stayed pinned")
- each migration + verify result
- adopted / skipped opportunities
- Story Rank before → after totals, remaining weak slides
- reviewed diff: pins, engine files, authored changes, tracked generated outputs
- changed in talk vs only refreshed
- checks: passed / failed / blocked

Do not publish unless asked.
