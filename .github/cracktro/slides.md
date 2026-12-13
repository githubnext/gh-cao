# CAO history slide list

### Central Agentic Ops: agentic workflows you can see, govern and trust {#cao-title}

#### Notes

illustrative

#### Summary

CAO pairs a dashboard of agentic-workflow evidence with policy-governed execution, and maintains itself with its own self-care campaign.

#### Keywords

CAO, Central Agentic Ops, dashboard, policy, control repository, human review, self-care, 20-minute schedule, 22 workers

#### Captions

- Agents now open pull requests across many repositories. What does a platform team need around them?
- First, sight: every run, cost and outcome in one place.
- Then a say in where agents may act, written down as reviewed policy.
- And nothing it adds replaces permissions, branch protection or a person's review.
- This talk follows CAO maintaining itself. A dial ticks every 20 minutes over 22 workers, and most ticks change nothing.

#### Steps

- The name lands letter by letter with the tagline, while a 20-minute dial sweeps quietly on the right; the README button shows the source sentence.
- See: every run, cost and outcome in one dashboard.
- Govern: a reviewed policy decides where agents may act.
- Trust: permissions, branch protection and review stay.
- The self-care line names 22 workers on a 20-minute tick; the dial's marks brighten as the hand passes, and its two nodes open the schedule and the dispatch list.

#### Reading

deck

#### Visualization

slide-type: title
narrative-pattern: reveal, contextualization
techniques: illustration
composition: juxtaposed
animation: progressive-reveal, ambient
devices: annotation, evidence-drill

#### Evidence

config: .github/workflows/self-care.md

#### Rank

total: 80.3
scores: thesis 2, arc 2, focus 2, encoding 3, evidence 3, voice 2, memorability 3
fingerprint: 0ef95b9a696a
rubric: 1
ranked: 2026-12-12
fix: Land one sharper action title.

### One file decides where agents write {#the-product}

#### Summary

Band header (The product): The reviewed policy file decides where agents write, and workers can only narrow it. Dramatic question: Who decides where an agent may write? A reviewed policy file, not the agent, sets every target, and new targets start in review. Makes no numeric claim; the band's evidence-backed slides carry the measured numbers.

#### Keywords

CAO, The product, band header, control repository, review mode, policy

#### Captions

- Who decides where an agent may write? Not the agent: a reviewed file does.
- The peak is the review-to-live slide: every target starts in review, and going live is a separate decision people approve.
- Hold on to that file as we go; the band ends with workers that can narrow its reach but never widen it.

#### Rank

total: 77.2
scores: thesis 3, arc 2, focus 2, encoding 2, evidence -, voice 3, memorability 2
fingerprint: e6b1d85d11cd
rubric: 1
ranked: 2026-12-12
fix: Use a visual-language flow technique to show policy narrowing worker reach; title: One policy file decides where agents can write.

### One control repository governs agentic work across the repositories you enroll {#cao-what-it-is}

#### Summary

CAO runs from one control repository over explicitly enrolled repositories and leaves repository permissions, branch protection and human review in place. In the SelfCare campaign, githubnext/gh-cao enrolls itself live and two repositories in review: of 223 self-care PRs created there from 2026-11-11 to 2026-12-11, people merged 175, and the review targets received none.

#### Keywords

CAO, The product, control repository, enrolled repositories, hub and spokes, cao.json, self-care, live mode, review mode, draft pull requests, branch protection, human review, Router

#### Captions

- So what is CAO, in one picture?
- A control repository. For SelfCare it's gh-cao itself: the policy file, an orchestrator, and twenty-two workers.
- And it can reach any repository it wants?
- Only the ones cao.json names. gh-cao is live; the wizard and workshop repos are enrolled in review, and nothing is sent there.
- Who decides what lands?
- The repository does. Workers only open drafts. Of 223 self-care PRs created last month, people merged 175; the review repos got zero.

#### Reading

[
  {"type":"text","text":"A hub-and-spoke diagram. On the left, the control repository githubnext/gh-cao holds cao.json, the self-care orchestrator that runs every 20 minutes, and 22 workers that open draft pull requests only. Wires fan out to the repositories cao.json enrolls: githubnext/gh-cao itself in live mode, and githubnext/gh-aw-wizard and githubnext/gh-aw-workshop in review mode, whose wires stop with no dispatch. A dashed row stands for any repository not named in cao.json, with no connection. A lock in front of each enrolled repository stands for its own permissions, branch protection and human review. Counts for self-care PRs created from 2026-11-11 to 2026-12-11, snapshot 2026-12-11: 223 on gh-cao, of which 175 were merged, each by a person, 44 closed and 4 open; 0 PRs or issues on either review repository. The policy, orchestrator, worker and lock nodes open pinned source excerpts, and a button opens one merged draft."}
]

#### Visualization

slide-type: diagram
analytical-intent: flow
narrative-pattern: reveal, overview-to-detail
techniques: flow-diagram, big-number
composition: single
animation: progressive-reveal
devices: annotation, direct-labels, evidence-drill, highlight

#### Evidence

verified: e1f901e0d787aeea6f51c3172fcecb0ce17ee848 2026-12-11
docs: README.md
config: .github/workflows/cao.json
config: .github/workflows/self-care.md
config: .github/workflows/self-care-server-go-logging.md

#### Rank

total: 92.4
scores: thesis 3, arc 3, focus 2, encoding 3, evidence 3, voice 3, memorability 2
fingerprint: c0557ec296ba
rubric: 1
ranked: 2026-12-12
fix: Use data-stories §8 contrast; retitle One control repo sets the boundary for agent work.

### Three commands put your agentic-workflow evidence in a local dashboard {#cao-dashboard-in-three-commands}

#### Summary

Three gh commands start a local PostgreSQL and Go server that read GitHub with your own access, refresh every 5 minutes and run for at most 48 hours, with no CAO cloud setup.

#### Keywords

CAO, The product, local dashboard, gh cao dashboard, gh extension install, gh auth status, PostgreSQL, Docker, Podman, Go server, loopback, five-minute refresh, 48-hour session, partial coverage, terminal

#### Captions

- Say I lead a platform team and just want a first look. What do I have to deploy?
- Nothing in the cloud. Check your GitHub login, install the extension, then run one dashboard command against a repository.
- So the dashboard lives on my laptop. Does that mean it works offline?
- No, it reads GitHub live with your own access. Docker or Podman starts PostgreSQL, a small server listens only on your machine, and fresh evidence arrives every five minutes.
- And how long does it keep running?
- Up to two days, then it stops and keeps its cache. Anything it has not collected yet shows as unavailable, never as a reassuring zero.

#### Steps

- An empty terminal sits beside a dim column of the six things that will start on your machine.
- gh auth status confirms the GitHub CLI login, and the identity layer lights.
- gh extension install githubnext/gh-cao adds the extension, and the extension layer lights.
- gh cao dashboard with a repository starts PostgreSQL through Docker or Podman and prints its namespace.
- The ready block shows a loopback dashboard URL, a 5-minute refresh, a 48-hour session and coverage flagged as partial, not zero.

#### Reading

deck

#### Visualization

slide-type: diagram
techniques: custom:terminal-transcript, custom:layer-stack
composition: juxtaposed
animation: progressive-reveal
devices: highlight, annotation, evidence-drill

#### Evidence

docs: README.md
docs: docs/setup-reference.md
code: internal/cli/dashboard_output.go
code: internal/cli/dashboard.go

#### Rank

total: 86.4
scores: thesis 3, arc 3, focus 2, encoding 2, evidence 3, voice 3, memorability 2
fingerprint: 33436d9f5c6b
rubric: 1
ranked: 2026-12-12
fix: Use the slide-patterns annotated walkthrough; retitle Start a local dashboard without sending evidence to the cloud.

### A green run is not an outcome, and missing evidence is not a healthy zero {#cao-evidence-not-run-success}

#### Summary

CAO follows each run to its outputs and their fate on GitHub and treats missing evidence as unknown, never as a healthy zero. In its own SelfCare campaign from November 11 to December 11, two workers with about 1,650 green runs each ended with 50 merged PRs and 0 adopted proposals, and a five-day stretch with zero worker failures was really a stretch with no worker runs.

#### Keywords

CAO, The product, run success, outcomes, merged PRs, adoption, report incomplete, unknown not zero, missing evidence, fail closed, credential outage, side-by-side race, strike-out, show evidence

#### Captions

- If a workflow shows green every time it runs, is it doing its job?
- Not necessarily. Two of our own workers each ran green about sixteen hundred times last month. One got fifty pull requests merged; the other filed two proposals and neither was adopted.
- And a third one?
- It ran green too, filed nothing, and said twelve times that it could not finish. CAO keeps that signal instead of counting the run.
- So what about a week with no failures at all?
- In early December no worker failed because none ran: the scheduler failed closed on a missing credential. CAO marks that week unknown, not a healthy zero.

#### Steps

- Two empty lanes appear beside a case column: what the run reports, and what the evidence shows on GitHub.
- Debug logging: 1,661 green runs, and the evidence agrees with 50 of its 64 pull requests merged.
- Docs build-time investigator: 1,648 green runs, but 2 proposals and none adopted, so its healthy reading is struck out.
- Dashboard review: 1,335 green runs, no review issue filed and 12 runs that reported they could not finish.
- December 4 to 8 shows zero worker failures because no worker ran; all 352 orchestrator runs failed closed, and the cell reads unknown, not zero.
- A closing line separates runs, outcomes and gaps.

#### Reading

deck

#### Visualization

slide-type: data
analytical-intent: comparison, uncertainty
narrative-pattern: contrast, reveal, anomaly
techniques: table, big-number, custom:strike-out
composition: juxtaposed
animation: progressive-reveal
devices: annotation, highlight, direct-labels, evidence-drill, predict-reveal
continuity: Picks up the local dashboard's "missing evidence is not a zero" note and hands off to policy: evidence also decides where agents may act.

#### Evidence

docs: docs/architecture-at-a-glance.md
config: .github/workflows/self-care-dashboard-debug-logging.md
config: .github/workflows/self-care-docs-build-time-investigator.md
config: .github/workflows/self-care-dashboard-review.md
data: public/cracktro/refresh/cao-evidence-not-run-success.md

#### Rank

total: 95.5
scores: thesis 3, arc 3, focus 2, encoding 3, evidence 3, voice 3, memorability 3
fingerprint: 466736cab201
rubric: 1
ranked: 2026-12-12
fix: Use visual-language uncertainty encoding; retitle A quiet week can mean no workers ran.

### Every target starts in review; live is a separate, reviewed decision {#cao-policy-review-to-live}

#### Summary

One reviewed policy file, cao.json, decides where agents may act: targets start in review, live needs a separate approval, and anything ambiguous fails closed.

#### Keywords

CAO, The product, rollout policy, cao.json, review mode, live mode, promotion ladder, limited live, scheduled live, max-repositories, fail closed, enabled false, workflow SHA, SelfCare, Transform pipeline

#### Captions

- So policy decides where agents act. What happens the first time I point a campaign at my repo?
- It runs in review. The agent really works, but everything it proposes lands in a private review repo. Your repo is untouched.
- And when I trust it? Does the agent get to decide it's ready?
- No. Going live is a separate, reviewed commit to cao.json. A dispatch can't promote a target, and the target can't veto it either.
- Then everything goes live at once?
- One low-risk repo first, then a schedule with small caps. SelfCare runs exactly like that today: gh-cao is live for its own repo, the other two are still in review, and in a month not one of its 20,808 worker runs was aimed at them.
- And if something looks off?
- Flip enabled to false and you are back in review. When in doubt, it fails closed.

#### Steps

- An enrolled target enters in review by default: real execution, output in the private review repo, target untouched.
- The only way forward is a reviewed commit to cao.json, read at the exact workflow SHA; a dispatch cannot promote and a target cannot veto.
- Limited live: one low-risk target writes, with max-repositories at 1.
- Scheduled live with small caps, raised only from evidence; SelfCare places gh-cao live and two targets in review, with 0 of 20,808 worker runs aimed at a review repo.
- Any uncertainty sets enabled to false and the target falls back to review through the fail-closed chute.

#### Reading

deck

#### Visualization

slide-type: diagram
analytical-intent: flow
narrative-pattern: reveal
techniques: flow-diagram, custom:transform-pipeline
composition: single
animation: progressive-reveal
devices: highlight, annotation, evidence-drill
continuity: Policy decides where -> Policy names the roles that act

#### Evidence

docs: README.md
docs: docs/rollout-and-routing.md
config: .github/workflows/cao.json

#### Rank

total: 92.4
scores: thesis 3, arc 3, focus 2, encoding 3, evidence 3, voice 3, memorability 2
fingerprint: 176ca5fc3bbe
rubric: 1
ranked: 2026-12-12
fix: Use the slide-patterns staged journey; retitle Promote one reviewed target at a time.

### Orchestrators choose where to work; workers do one job and can only narrow policy {#cao-orchestrators-and-workers}

#### Summary

An orchestrator discovers, ranks, caps and dispatches; each worker takes one control envelope with no token, no discovery query and no dispatch permission, does one job and can only narrow policy. At revision e1f901e0, none of the 22 self-care workers can dispatch, and all 22 route their outputs through the review expression.

#### Keywords

CAO, The product, orchestrator, worker, control envelope, dispatch-workflow, safe outputs, target_repo, safe_output_mode, review mode, live mode, ownership test, self-care, self-care-glossary, draft pull requests, Swimlane

#### Captions

- Who actually does the work: the orchestrator or the workers?
- Both, in separate lanes. The orchestrator picks where to work and dispatches; it never writes to a target repository.
- So what does it hand a worker?
- One envelope: a target, a mode and a review destination. No token, no discovery query, no permission to dispatch anything else.
- Could a worker decide to go live on its own?
- No. Each step can only narrow. The glossary worker may open one draft PR touching one file, and none of the 22 workers can dispatch.

#### Steps

- Two lanes sit dim: the orchestrator on the left with four steps, a worker on the right with four steps, an empty envelope lane between.
- The orchestrator lane lights and a dispatch arrow carries one control envelope across; its token, discovery query and dispatch permission are struck out.
- The worker lane lights: it receives one target, validates the envelope, analyzes only that repository and emits declared outputs.
- Under the envelope, policy narrows from the campaign (22 workers, review by default) to one target to one file.
- A result loop returns to the orchestrator's summary, and a red line says review never becomes live.

#### Reading

deck

#### Visualization

slide-type: diagram
analytical-intent: flow
narrative-pattern: overview-to-detail, transformation
techniques: swimlane, flow-diagram, funnel
composition: single
animation: progressive-reveal, outcome-loop
devices: annotation, direct-labels, evidence-drill, highlight
continuity: in "Who acts." out "How CAO got here: the frozen history"

#### Evidence

verified: e1f901e0d787aeea6f51c3172fcecb0ce17ee848 2026-12-11
docs: docs/orchestrators-and-workers.md
config: .github/workflows/self-care.md
config: .github/workflows/self-care-glossary.md

#### Rank

total: 100
scores: thesis 3, arc 3, focus 3, encoding 3, evidence 3, voice 3, memorability 3
fingerprint: be086aff677d
rubric: 1
ranked: 2026-12-12
fix: Use data-stories §8 flow; retitle Workers receive one envelope and cannot dispatch.

### From campaign MVP to governed control plane {#cao-timeline}

#### Frozen

Existing intro band slide, kept as is at the author's request; change it only on an explicit request naming this slide.

#### Summary

Selected public Git milestones trace CAO in three phases: a first commit that already ran agentic campaigns on native gh aw workflows and control.md; deterministic admission and an authority kernel that can only narrow; and today's governed fleets, with visibility, hosting and operator tooling as optional surrounding layers. A system panel beside the timeline shows, at each date, which parts existed: gh aw and control.md running campaign fleets first, then the admission gate and narrowing authority above them, with visibility, hosting and operator tooling outside the control core.

#### Keywords

CAO, project history, timeline, architecture, system diagram, campaigns, orchestrator, worker, control.md, policy, admission, authority envelope, gh-aw, Dashboard Language, native collection, PostgreSQL, Azure Container Apps

#### Captions

- Where did CAO start?
- With working agentic campaigns. The first commit ran Dependabot and Optimization fleets on native gh aw workflows and the shared control.md import, starting in preview. The system panel shows just those two layers.
- What changed after that?
- How authority is enforced. In September, a deterministic admission step began authorizing each run before the agent starts. In October, the authority kernel ensured authority can only narrow. Both appear in the panel above the campaign fleets, so every run passes through them.
- And where does it stand today?
- Fleets run inside reviewed policy, admission and gh-aw's compiled limits. Dashboards, collection and hosting add visibility, but grant no authority. The grid shows when commits landed on main.

#### Reading

[
  {"type":"text","text":"Move forward or backward through ten selected milestones from July to December 2026, or play them in sequence. The cards trace three phases, and each names its category in text. Three larger control-core cards mark the first agentic campaigns, run on native gh aw workflows and the shared control.md import; the deterministic admission step that must authorize each run before the agent starts; and the authority kernel that resolves envelopes and rejects any widening. The other cards are optional layers: Dashboard Language, Operational Value on PostgreSQL and native collection for visibility; the demo separated from operations and generated Azure topology for hosting; the native gh cao CLI as operator tooling; and the history snapshot as provenance. The calendar grid counts first-parent commits by UTC committer day through the pinned snapshot; cell brightness encodes relative daily activity. Dates are UTC commit dates, not first-run timestamps; the scrolling timeline compresses spacing between dates. The current milestone and the activity grid each have a public Git source link."},
  {"type":"text","text":"Beside the timeline, a system panel headed with the current date shows which parts of CAO existed at that point. Parts not yet built are empty dashed slots; each part fills in with its introduction date when the playhead reaches its milestone, and the newest one is highlighted. At the bottom, inside the control core, sit gh aw with control.md, which uses native workflows and compiled limits with no extra runtime, and the campaign fleets, where an orchestrator dispatches workers for Dependabot and Optimization, preview first; both exist from 16 July. Above them, arrows show every run passing down through the admission gate (2 September) and the authority kernel (21 October), whose authority is the intersection of policy, request, worker ceilings, credentials and gh-aw. Outside the core are the gh cao CLI for operators (18 October); a visibility layer that reads evidence but grants nothing, with dashboards (1 September), Value on PostgreSQL (27 October) and native collection (5 November); and an optional hosting layer with the operations server (11 November) and the Azure bundle (6 December)."}
]

#### Visualization

slide-type: data
analytical-intent: temporal
narrative-pattern: journey
techniques: timeline, calendar-heatmap, flow-diagram
composition: juxtaposed
animation: progressive-reveal
devices: direct-labels, annotation, highlight

#### Evidence

data: scripts/build-cracktro-history.mjs
code: .github/workflows/shared/control.md
code: .github/workflows/shared/policy.mjs
code: .github/workflows/shared/authority.mjs

#### Rank

total: 84.8
scores: thesis 3, arc 2, focus 2, encoding 3, evidence 2, voice 3, memorability 3
fingerprint: 08ffe6ee87a0
rubric: 1
ranked: 2026-12-13
why: The action title and staged system panel show campaigns on gh aw and control.md from day one, then admission and narrowing authority above them, with optional layers outside the core. The progressive reveal makes the growth tangible, but many milestones and a dense panel compete for attention.
fix: Close on one annotation tying the snapshot to the finding that optional visibility and hosting grant no authority.

### A ward round that never misses a shift {#cao-inspiration}

#### Notes

illustrative

#### Summary

Healthy systems are kept healthy by small rounds on a fixed rota, not by heroics.

#### Keywords

CAO, inspiration, interlude, self-care, ward round, fixed rota, every 20 minutes, no-op, draft pull request, human review, Physical metaphor on canvas

#### Captions

- Think of a hospital at night. Who keeps the patients well?
- Not a surgeon. A nurse walking the same round, bed after bed, every shift.
- Most beds are fine. The check takes a minute and the nurse moves on.
- Sometimes there's a small note for the chart, and a doctor signs it.
- That's the self-care idea: small rounds on a fixed rota, not heroics.

#### Steps

- 0: the rota ticks; a nurse round checks eight beds, most quiet
- 1: one bed yields a chart note, carried to the station and signed by a human
- 2: answer line — small rounds on a fixed rota, not heroics

#### Reading

[
  {"type":"text","text":"An illustration, not data. A hospital ward stands in for the repository: eight beds are named after its areas (docs, specs, glossary, dashboard, server, Pages, accessibility and the CLI). A clipboard rota on the left ticks a new round every 20 minutes, the schedule the SelfCare orchestrator really uses, cited from self-care.md. A nurse, standing for an agent, walks the corridor and checks each bed; most get a quiet green tick and nothing else happens. On one round the accessibility bed yields a small amber chart note, a draft pull request, which is carried to the station where a human signs it. The closing line reads: small rounds on a fixed rota, not heroics."}
]

#### Visualization

slide-type: concept
analytical-intent: flow, temporal
narrative-pattern: rhythm, reveal
techniques: illustration
composition: single
animation: ambient, progressive-reveal
devices: pictograms, annotation, evidence-drill

#### Evidence

verified: d0772385fdeacaf942456843c2666debd9f6ae81 2026-12-11
config: .github/workflows/self-care.md

#### Rank

total: 100
scores: thesis 3, arc 3, focus 3, encoding 3, evidence 3, voice 3, memorability 3
fingerprint: 0ee46eb7d49b
rubric: 1
ranked: 2026-12-12
fix: data-stories rhythm recipe; title: Quiet rounds keep systems healthy.

### CAO does its own chores {#self-care}

#### Summary

Band header (Self-care): CAO hands a real share of its own upkeep to read-only agents. Dramatic question: How much of its own upkeep can CAO hand to agents? Read-only agents, running through CAO's own control plane, now propose a real share of its upkeep. Makes no numeric claim; the band's evidence-backed slides carry the measured numbers.

#### Keywords

CAO, Self-care, band header, self-care campaign, read-only workers, upkeep

#### Captions

- CAO is its own first customer: the same control plane you would install runs this repository's upkeep.
- The peak is the orchestrator slide: one read-only agent wakes on a fixed clock and dispatches workers to a single repository.
- Watch the last slide for the limit: gates, not agent effort, decide how often half the crew runs.

#### Rank

total: 77.2
scores: thesis 3, arc 2, focus 2, encoding 2, evidence -, voice 3, memorability 2
fingerprint: fafeed46fd20
rubric: 1
ranked: 2026-12-12
fix: Use the data-stories §8 overview-to-detail recipe; title: CAO puts its own upkeep to work.

### One in three merged PRs this month came from the self-care campaign {#self-care-activity}

#### Summary

From November 11 to December 11, self-care merged 177 of the repository’s 526 PRs (34%), with a median of 3.0 hours from opening to merge.

#### Keywords

CAO, Self-care, self-care label, merged PRs, time to merge, unit chart, orchestrator outage, worker runs, show evidence

#### Captions

- Is the self-care campaign doing real work, or just generating runs?
- Count what lands. Every merged pull request this month is a dot, and about a third of them carry the self-care label.
- Does that work stop if the scheduler stops?
- It does. For five days in December every orchestrator run failed, and not one self-care change merged until it recovered.
- And once one opens, how long does a person take to review it?
- Half are merged within three hours. Runs alone never count; only merged changes do.

#### Steps

- All 526 merged pull requests appear as grey dots, one column per UTC merge day.
- The 177 self-care pull requests light purple at the base of each day, and the share reads 34 percent.
- A dashed box marks December 4 to 8, when the orchestrator failed every run and no self-care pull request merged.
- A strip of 177 dots on a log hours axis shows time to merge, with the median at 3.0 hours and an evidence button for a median pull request.
- A footnote adds the 20,808 worker runs in the window as dispatches, not work.

#### Reading

deck

#### Visualization

slide-type: data
analytical-intent: part-to-whole, temporal, distribution
narrative-pattern: reveal, anomaly
techniques: unit-chart, strip-plot
composition: juxtaposed
animation: staged-transition
devices: highlight, annotation, reference-line, evidence-drill

#### Evidence

config: .github/workflows/self-care-dashboard-debug-logging.md
config: .github/workflows/self-care.md

#### Rank

total: 92.4
scores: thesis 3, arc 3, focus 2, encoding 3, evidence 3, voice 2, memorability 3
fingerprint: ff7619df1fb7
rubric: 1
ranked: 2026-12-12
fix: Use the data-stories §8 anomaly recipe to sharpen the outage reveal; title: When the orchestrator failed, self-care merges stopped.

### Eight of 22 workers guard the docs — no other drift has more than three {#self-care-pain-points}

#### Summary

The SelfCare prompt gives each of its 22 workers one job against the live gh-cao repository. Read together, those jobs cover seven recurring kinds of drift. Documentation has eight named owners, keeping docs, specs, the glossary, the data-model and architecture guides, the acquisition audit and two discoverability entry points current; no other drift has more than three, and CLI duplication has one. This is prompt intent, not measured prevalence.

#### Keywords

CAO, Self-care, SelfCare workers, drift, documentation drift, accessibility, performance, logging, SOC 2, CLI consistency, unit chart, overview to detail

#### Captions

- Why run a self-care campaign at all?
- A live repository drifts in seven directions at once, and the SelfCare prompt names an owner for each one.
- Which drift gets the most owners?
- Documentation: eight of the 22 workers keep docs, specs, the glossary and discoverability current, because every merged change can make them wrong. No other drift has more than three.
- What does an owner do?
- Nineteen of the 22 job lines ask for one focused draft pull request, issue or fix at a time, never a batch; CLI duplication has exactly one owner.
- The seven-way grouping is this deck's reading of the worker list, not a measure of how often each drift occurs.

#### Steps

- Seven kinds of drift, each with empty owner slots.
- One square per worker fills each row: 8, 3, 3, 3, 2, 2, 1.
- Documentation is the peak: its eight owners are named, with what each keeps current.
- Every drift has a named owner; CLI duplication has exactly one.

#### Reading

[{"type":"table","caption":"SelfCare workers grouped by the drift they own (22 workers; grouping by this deck)","columns":["Drift","Workers","Named owners (self-care-…)"],"rows":[["Docs and specs fall behind",8,"docs-maintainer, specs-maintainer, glossary, dashboard-data-schema, database-architecture, data-acquisition-audit, agent-discoverability, documentation-discoverability"],["Accessibility and UX regress",3,"accessibility-checker, primer-brand-checker, dashboard-review"],["Pages and builds slow down",3,"dashboard-performance, docs-build-time-investigator, pages-health"],["Imperative UI creeps in",3,"code-improvement, dashboard-language-refactor, reactive-ui-expert"],["Logging goes dark",2,"dashboard-debug-logging, server-go-logging"],["Boundaries and SOC 2 slip",2,"calesi-design-principles, server-soc2"],["CLI commands duplicate",1,"cli-consistency"]]}]

#### Visualization

slide-type: guide
analytical-intent: part-to-whole, ranking
narrative-pattern: overview-to-detail, reveal
techniques: unit-chart, bar-chart
composition: juxtaposed
animation: progressive-reveal
devices: highlight, direct-labels, annotation, evidence-drill

#### Evidence

verified: e1f901e0d787aeea6f51c3172fcecb0ce17ee848 2026-12-11
config: .github/workflows/self-care.md

#### Rank

total: 86.4
scores: thesis 3, arc 2, focus 3, encoding 3, evidence 2, voice 3, memorability 2
fingerprint: 848716b1e26e
rubric: 1
ranked: 2026-12-12
fix: Frame counts explicitly as prompt ownership.

### Every 20 minutes one read-only agent dispatches up to 22 workers — to one repository {#self-care-orchestrator}

#### Summary

From 2026-11-11 to 2026-12-11 the SelfCare orchestrator woke 2,159 times on a 20-minute clock, dispatched 20,808 worker runs to the one live repository, and failed closed: when its read credential was unavailable (Dec 4–8), 352 runs stopped with no worker dispatched.

#### Keywords

CAO, Self-care, SelfCare orchestrator, dispatch-workflow, cao.json, rollout policy, fail closed, Router, hub fan-out, GitHub Actions runs

#### Captions

- Who decides which of 22 maintenance workers runs, where, and when?
- One read-only agent, woken every 20 minutes. Policy narrows it to a single live repository; its only write is dispatching workers.
- How often does each worker actually run?
- Twelve run on every wake-up, about 1,704 times each in 31 days. Gates hold the rest to daily, six-hourly or weekly runs.
- What happens when policy cannot be read?
- Nothing is dispatched. For five days in December, 352 runs failed closed and no worker ran at all.
- Runs count dispatches, not finished work.

#### Reading

[
  {"type":"text","text":"A fan-out diagram above a daily ledger, measured from 2026-11-11 to 2026-12-11 (31 UTC days, Dec 11 partial), snapshot 2026-12-11. On the left, a clock card reads every 20 minutes with 2,159 wake-ups, and a policy card for the self-care campaign in cao.json reads max 1 repository and lists three targets: githubnext/gh-cao in live mode, and githubnext/gh-aw-wizard and githubnext/gh-aw-workshop in review mode, which are struck through. Both cards feed one hub, the SelfCare orchestrator, with read-only access to contents and actions. Its only write is dispatch-workflow, capped at 22 workers. A gates node marks the cadence gates that thin the fan-out."},
  {"type":"text","text":"From the hub, wires lead to four worker tiers, with bars for worker runs in the 31 days: every run, 12 workers, about 1,704 runs each; daily gate, 8 workers, 27 to 35 runs each; 6-hour gate, 1 worker, 116 runs; 7-day gate, 1 worker, 6 runs. In total the 22 workers ran 20,808 times. Runs count dispatches, not finished work."},
  {"type":"text","text":"Below, a ledger shows orchestrator runs per UTC day, succeeded above the baseline and failed below. Most days show 65 to 71 successful runs. From Dec 4 to Dec 8 every run failed: 352 orchestrator runs failed closed because CAO precompute had no usable read credential, and 0 workers were dispatched. Across the window 2,159 orchestrator runs ended 1,688 succeeded, 470 failed and 1 cancelled; 450 of the 470 failures stopped at pre_activation, before the agent. The clock, policy, hub, dispatch and gates nodes open pinned source excerpts, and a button opens one failed-closed run of 2026-12-08."}
]

#### Visualization

slide-type: diagram
analytical-intent: flow, comparison
narrative-pattern: reveal
techniques: flow-diagram, bar-chart, timeline
composition: juxtaposed
animation: progressive-reveal, custom:travelling-packet
devices: direct-labels, highlight, annotation, evidence-drill

#### Evidence

verified: e1f901e0d787aeea6f51c3172fcecb0ce17ee848 2026-12-11
config: .github/workflows/self-care.md
config: .github/workflows/cao.json

#### Rank

total: 92.4
scores: thesis 3, arc 3, focus 2, encoding 3, evidence 3, voice 2, memorability 3
fingerprint: 3d0272cf3eb2
rubric: 1
ranked: 2026-12-12
fix: Use the visual-language travelling-packet technique to clarify the dispatch flow; title: When policy went unreadable, dispatch stopped.

### Twelve of 22 workers run every 20 minutes; gates hold the other ten back {#self-care-roster}

#### Summary

Policy declares 22 SelfCare workers; grouped by what they maintain they form four crews, one per coming band. One real day on the clock, December 10, shows the split: twelve ungated workers were dispatched 69 to 70 times each (about 1,704 runs each from November 11 to December 11), while gates held the other ten to four runs every six hours, one run a day or none that week.

#### Keywords

CAO, Self-care, SelfCare workers, crews, cadence gates, 20-minute clock, cao.json, dashboard code, rendered experience, docs and discoverability, server and data, worker runs, dispatch strip, small multiples

#### Captions

- Meet the twenty-two workers behind this repository, sorted into the four crews that become our next four bands.
- Each row is one worker's real day, December tenth, one tick for every time it was dispatched.
- Twelve never wait: a solid comb of about seventy ticks, the hub calling them on every twenty-minute beat.
- Here is the turn: the other ten get one tick a day, four for pages-health, none for the weekly docs check. Gates hold them back on purpose, because an empty run still costs.
- So the fastest rhythm belongs to the code that changes fastest. Dashboard code is the one crew entirely on the clock, and it is up next.

#### Steps

- Four crew panels list all 22 workers in policy, each with an empty 24-hour strip for December 10, 2026 UTC.
- The twelve ungated workers' strips fill left to right with a purple tick per dispatch (69 to 70), crew dots fill, and 30-day totals of about 1,704 appear.
- Peak: the ten gated workers' strips gain their sparse ticks (one daily, four for pages-health, none weekly) with 30-day totals of 6 to 116 and their gates, and the cadence-gate evidence opens.
- The other crews dim and the dashboard-code panel, five of five on every tick, is outlined as up next.

#### Reading

deck

#### Visualization

slide-type: data
analytical-intent: comparison, part-to-whole, distribution
narrative-pattern: accumulation, contrast
techniques: small-multiples, timeline, custom:dispatch-strip
composition: panels
animation: staged-transition, ambient
devices: direct-labels, highlight, evidence-drill

#### Evidence

verified: e1f901e0d787aeea6f51c3172fcecb0ce17ee848 2026-12-11
config: .github/workflows/cao.json
config: .github/workflows/self-care.md

#### Rank

total: 87.9
scores: thesis 3, arc 3, focus 2, encoding 3, evidence 2, voice 3, memorability 2
fingerprint: 7ed357374c17
rubric: 1
ranked: 2026-12-12
fix: Label each cadence group's dispatch count and window.

### Checked work ships, or nothing does {#dashboard-code-health}

#### Summary

Band header (Dashboard code health): Dashboard workers ship only checked work, and stop rather than guess when their checks cannot pass. Dramatic question: When a worker ships nothing, is it broken or being honest? When a worker cannot pass its baseline check, it stops and reports instead of guessing. Makes no numeric claim; the band's evidence-backed slides carry the measured numbers.

#### Keywords

CAO, Dashboard code health, band header, small diffs, baseline check, incomplete evidence

#### Captions

- Small, checked diffs merge quickly; the interesting part is what happens when the check itself cannot run.
- The peak is the view-reuse slide: an automated investigator blamed the install step, but the step logs show runs stopping at the baseline check.
- So read an empty month carefully; the band closes with a worker that says incomplete rather than invent a score.

#### Rank

total: 77.2
scores: thesis 3, arc 2, focus 2, encoding 2, evidence -, voice 3, memorability 2
fingerprint: 4f35d0921f55
rubric: 1
ranked: 2026-12-12
fix: Use the slide-patterns gate archetype; title: Failed checks stop workers from guessing.

### Diffs this small get reviewed fast: 50 of 64 logging PRs merged, half within 2.2 hours {#dashboard-debug-logging}

#### Summary

When a worker's prompt caps each change at one file and a few privacy-safe log calls, its pull requests become minutes-long reviews: most debug-logging PRs merged the same day, while closures cluster on repeated retries of one file.

#### Keywords

debug logging, dashboard code health, time to merge, small diffs, privacy-safe logging, beeswarm, unit chart, median, retries, catch block, debug query argument, show evidence

#### Captions

- The dashboard had catch blocks that failed silently. What did the debug-logging worker do about it?
- It opened sixty-four draft pull requests in a month. Watch them sort: fifty merged, thirteen closed, one still open.
- How long did the merged ones wait?
- Half merged within about two hours. Seventeen went in within the hour, and all but one within a day.
- Why so fast?
- Because each one is tiny. Open this fifteen-minute merge: two lines in a catch block, logging only a length, and a test that proves a planted secret never reaches the log.
- And the thirteen closed?
- Eight were retries of the same file. That's the signal to rotate targets, and merged still isn't the same as kept.

#### Steps

- 64 debug-logging pull requests appear as a row of dots in the order they were opened.
- The dots sort by outcome: 50 merged move onto a log time-to-merge axis, 13 closed and 1 open move to a tray.
- A median line lands at 2.2 hours, with direct labels for 17 within 1 hour, 36 within 4, 45 within 8 and 49 within a day.
- One 15-minute merge, #22457, is ringed and opens into its two-line diff and test, with evidence for the PR and the worker's logging contract.
- The tray outlines 8 closures that retried one file, and the footer states the cap and the limits.

#### Reading

deck

#### Visualization

slide-type: data
analytical-intent: distribution, part-to-whole
narrative-pattern: accumulation, overview-to-detail
techniques: unit-chart, strip-plot, code-listing
composition: sequential
animation: morph, progressive-reveal
devices: reference-line, direct-labels, annotation, highlight, evidence-drill

#### Evidence

config: .github/workflows/self-care-dashboard-debug-logging.md

#### Rank

total: 92.4
scores: thesis 3, arc 3, focus 2, encoding 3, evidence 3, voice 3, memorability 2
fingerprint: 8c20c06ce12d
rubric: 1
ranked: 2026-12-12
fix: data-stories §8 overview-to-detail recipe; title: Tiny logging PRs clear review in hours.

### Five merged PRs moved chart counting out of main-thread JavaScript and into worker queries {#reactive-ui-expert}

#### Summary

From November 11 to December 11 the reactive-UI worker opened 8 PRs: 7 merged, none closed unmerged, 1 still open. Five merged PRs moved status counting from the main-thread chart encoding into declarative queries the data worker runs; the median PR merged 4.3 hours after opening.

#### Keywords

CAO, Dashboard code health, self-care-reactive-ui-expert, reactive UI, Dashboard Language, declarative query, data Web Worker, main thread, buildChartPoints, aggregate count, code diff, time to merge, fallback issues, show evidence

#### Captions

- Where does a dashboard chart get its numbers?
- Until this month, many charts asked for raw rows and counted them in the browser's main thread, inside the chart code, on every render.
- What did the reactive-UI worker change?
- One PR shows it: the chart line that said "count" is deleted, and a new JSON query makes the data worker do the counting. No production JavaScript changed, and it merged in 37 minutes.
- Was that a one-off?
- Five merged PRs made the same move, a sixth is open, and every PR this worker closed was merged. The median merged in about four hours.
- What does it not do well?
- Its skill-file proposals arrive as issues that expire unreviewed, 24 of 25, and most runs failed. Runs are not work; only the merged PRs count.

#### Steps

- Before: the view diff shows the chart asking for raw campaign-report rows with aggregate count, and every row crossing into the main thread to be counted.
- After PR #22401: the count line is struck, a new query appears, and the counting moves into the data worker lane; an evidence button opens the PR.
- A ledger of all 8 PRs on a log time-to-merge axis: 7 merged, 1 open, none rejected; six move counting to a query, median 4.3 hours.
- A footnote adds the limits: 24 of 25 fallback issues expired unreviewed and 1,183 of 1,703 runs failed; runs are not work.

#### Reading

deck

#### Visualization

slide-type: code
analytical-intent: comparison, ranking
narrative-pattern: transformation, reveal
techniques: code-listing, flow-diagram, bar-chart
composition: juxtaposed
animation: staged-transition
devices: highlight, annotation, reference-line, direct-labels, evidence-drill

#### Evidence

verified: e1f901e0d787aeea6f51c3172fcecb0ce17ee848 2026-12-11
config: .github/workflows/self-care-reactive-ui-expert.md

#### Rank

total: 90.9
scores: thesis 3, arc 3, focus 1, encoding 3, evidence 3, voice 3, memorability 3
fingerprint: ccc376973e8a
rubric: 1
ranked: 2026-12-12
why: The code, worker flow, PR list, issue failure rates and run failures crowd the slide with competing details.
fix: slide-patterns transformation archetype; title: Move counting to the worker, not every render.

### A worker with 152 merged PRs produced none this month: its baseline check fails first {#code-improvement}

#### Summary

The code-quality worker merged 152 of 170 small dashboard refactor PRs between August 29 and September 29, then none. From November 11 to December 11 it opened 0 PRs: 1,136 of 1,704 runs failed, and in a sample 29 of 30 failures stopped at "Validate dashboard baseline", before the agent starts. The end-to-end suite there needs PostgreSQL and WebKit, which the workflow never provisions.

#### Keywords

CAO, Dashboard code health, self-care-code-improvement, code-quality worker, dashboard-components, Validate dashboard baseline, pre-agent steps, test:e2e, Playwright, PostgreSQL, POSTGRES_URL, WebKit, Chromium, run trace, failure investigation, show evidence

#### Captions

- What did the code-quality worker do when it worked?
- It merged 152 small dashboard refactors in one month, up to 17 a day, each removing duplicated markup or helpers. Then the line goes flat, and this window holds zero PRs.
- Where does a run stop now?
- Follow one dispatch: dependencies install, Chromium installs, typecheck, lint and four thousand unit tests pass, then the end-to-end baseline fails and the agent never starts. Twenty-nine of thirty sampled failures stop right there.
- Why does that check fail?
- Forty-nine of its fifty failed tests are about the environment: half need a PostgreSQL database, half need the Safari engine. The workflow installs only Chromium and no database, so no code change could make it pass.
- Did anyone notice?
- An investigator issue asked for exactly this fix and was closed as not planned. Most of the 1,704 runs failed or were cancelled; runs are not work, and the cause rests on three sampled logs.

#### Steps

- History: merged PRs per day from August 29 to December 11; 152 of 170 merged by September 29, then a flat line and a shaded window holding 0 PRs.
- Trace: one live dispatch on December 9 moves down its steps, passes install, typecheck, lint and 4,168 unit tests, and stops red at e2e; agent and create_pull_request are struck. 29 of 30 sampled failures stop here.
- Cause: a wire from the red e2e chip opens the log panel (25 tests need POSTGRES_URL, 24 need WebKit, 1 ordinary assertion), wired to the workflow lines that install only Chromium; a marker on the history shows e2e has needed PostgreSQL since November 12.
- Limits: 1,704 runs, 1,136 failed, 566 cancelled, 2 green that skipped the agent; runs are not work. Issue #21475 asked for the fix and was closed not planned; the cause rests on 3 sampled logs.

#### Reading

deck

#### Visualization

slide-type: diagram
analytical-intent: temporal, flow
narrative-pattern: anomaly, reveal
techniques: bar-chart, flow-diagram, code-listing
composition: juxtaposed
animation: staged-transition
devices: highlight, annotation, reference-line, direct-labels, evidence-drill

#### Evidence

verified: e1f901e0d787aeea6f51c3172fcecb0ce17ee848 2026-12-11
config: .github/workflows/self-care-code-improvement.md

#### Rank

total: 86.4
scores: thesis 3, arc 3, focus 1, encoding 3, evidence 2, voice 3, memorability 3
fingerprint: eaa8e683e361
rubric: 1
ranked: 2026-12-12
why: The historical PR chart, workflow trace, test failures and provisioning gaps overload one slide.
fix: visual-language small-multiples technique; title: The baseline fails before the agent can start.

### An investigator blamed the install step; 1,685 of 1,704 view-reuse runs stop at the baseline check {#dashboard-language-refactor}

#### Summary

The view-reuse worker merged 37 of 57 PRs, the last on October 3, and opened none from November 11 to December 11. An automated investigator said its runs fail at dependency install, but step metadata for all 1,704 runs shows 1,685 stopping at the "Validate dashboard baseline" step and only 4 at install, so the agent never started.

#### Keywords

CAO, Dashboard code health, self-care-dashboard-language-refactor, view reuse, Dashboard Language, failure investigator, misdiagnosis, pre-agent steps, Validate dashboard baseline, install, step metadata, unit chart, strike-out, Side-by-side race, show evidence

#### Captions

- The view-reuse worker turns hard-coded dashboard views into reusable Dashboard Language parts. How did it do?
- Fifty-seven pull requests between September and mid-October, thirty-seven merged. Then nothing this month, across 1,704 runs.
- What stopped it?
- An automated investigator said the install step fails. It looked at three runs and couldn't read their logs.
- Was it right?
- No. Count the failing step for every run: 1,685 stop at the baseline test check, only 4 at install. Two of its own three runs passed install.
- So the fix it asked for would have changed nothing.
- Right. Check where every run stops before naming a cause. Why the baseline fails is still unknown, and runs aren't work.

#### Steps

- Left lane: 57 view-reuse pull requests fill in as dots, 50 in a Sep 4–9 burst and 7 more to Oct 15; 37 merged, the last on Oct 3.
- Right lane: Nov 11 → Dec 11 shows 1,704 runs and 0 pull requests, and the four pre-agent steps each run must pass before the Copilot agent.
- The investigator's verdict from issue #21533 pins to the Install step: "the agent job fails at Install dashboard dependencies", from 3 runs with unreadable logs.
- The verdict is struck out: step counts show 1,685 runs stopped at Validate dashboard baseline and 4 at install; two of the three cited runs passed install.
- The footer states the lesson and limits: logs not read, the baseline cause unknown, no runs Dec 4–8, runs are not work.

#### Reading

deck

#### Visualization

slide-type: data
analytical-intent: comparison, part-to-whole
narrative-pattern: contrast, reveal
techniques: unit-chart, flow-diagram
composition: juxtaposed
animation: progressive-reveal, staged-transition
devices: annotation, highlight, direct-labels, evidence-drill

#### Evidence

verified: e1f901e0d787aeea6f51c3172fcecb0ce17ee848 2026-12-11
config: .github/workflows/self-care-dashboard-language-refactor.md

#### Rank

total: 95.5
scores: thesis 3, arc 3, focus 2, encoding 3, evidence 3, voice 3, memorability 3
fingerprint: a74045d90614
rubric: 1
ranked: 2026-12-12
fix: data-stories §8 contrast recipe; title: The baseline check, not install, stops these runs.

### The performance worker reports "incomplete" rather than inventing a Lighthouse score {#dashboard-performance}

#### Summary

No performance PRs from November 11 to December 11: 1,113 of 1,706 runs were cancelled, and 21 times the worker stopped and reported incomplete evidence, 13 of them an incomplete Lighthouse baseline, instead of guessing a saving.

#### Keywords

CAO, Dashboard code health, self-care-dashboard-performance, SelfCare / Dashboard Performance, Lighthouse, CFO CTO CSO personas, test:performance, report_incomplete, noop, failure report, driver crash, SIGABRT, cancel-in-progress, scenario console, show evidence

#### Captions

- What does the performance worker do when it cannot measure?
- On December first its baseline recorded only eighteen of twenty-four scenarios. Its own prompt says no complete baseline, no candidate, so it stopped and said exactly why.
- What if the baseline is fine?
- Ten days later the baseline passed, but the after-change run could not even build. With no proof of improvement it stopped at the third gate and reported, rather than shipping an unmeasured change.
- How often does it explain itself?
- Of thirty-three failure reports this month, twenty-one are the worker explaining why it stopped. The other eleven say nothing, like the driver crash still open from November. Not one claims a score.
- So is this worker working?
- It has not merged since September; most runs are cancelled by the next dispatch and runs are not work. But when it lacks evidence it declines, and a passing run looks like #14464: a measured CSS fix on all three personas.

#### Steps

- December 1: the scenario console replays run 46579115396; the terminal shows 18 of 24 Lighthouse scenarios, gate 1 stamps STOPPED, then report_incomplete with the blocker and no PR or score.
- December 11: run 48675801433 passes gate 1, holds gate 2, then the after-change run fails to download Go over TLS; gate 3 stamps STOPPED and the worker reports instead of guessing.
- November 27: a driver SIGABRT reaches no gate and reports nothing; a unit tally of the 33 failure reports appears: 21 said why (13 baseline incomplete, 2 environment, 4 infrastructure_error, 2 after-change TLS), 11 said nothing, 0 invented scores.
- Limits: 1,113 of 1,706 runs cancelled after a median 19 minutes, likely by the next dispatch; runs are not work and reasons are agent-declared. #14464 shows a passing dispatch; the last merge was September 30. The three dispatch cards stay clickable to replay.

#### Reading

deck

#### Visualization

slide-type: diagram
analytical-intent: flow, part-to-whole
narrative-pattern: contrast, reveal
techniques: flow-diagram, unit-chart, code-listing
composition: panels
animation: progressive-reveal
devices: highlight, direct-labels, annotation, evidence-drill

#### Evidence

verified: e1f901e0d787aeea6f51c3172fcecb0ce17ee848 2026-12-11
config: .github/workflows/self-care-dashboard-performance.md

#### Rank

total: 90.9
scores: thesis 3, arc 3, focus 1, encoding 3, evidence 3, voice 3, memorability 3
fingerprint: 591f01152e93
rubric: 1
ranked: 2026-12-12
why: Multiple dispatch examples, prompt gates, failure categories and run statistics make the slide text-heavy.
fix: slide-patterns gate archetype; title: Incomplete evidence stops an unmeasured performance change.

### What tests can see, agents fix {#rendered-experience}

#### Summary

Band header (Rendered experience): Agents fix rendered problems a test can check, while visual judgment still comes back incomplete. Dramatic question: Can a headless agent judge what a reader sees? Fixes land where a test can check the page; judging how it looks still comes back incomplete. Makes no numeric claim; the band's evidence-backed slides carry the measured numbers.

#### Keywords

CAO, Rendered experience, band header, accessibility, Pages audits, brand checks

#### Captions

- Agents are good at the parts of a page a machine can measure, and stuck on the parts a person has to judge.
- The peak is the accessibility slide: short fixes merge, yet one text-spacing barrier needs a design decision no test can make.
- The brand check answers the question: given a test gate it cannot pass, it opens almost nothing.

#### Rank

total: 77.2
scores: thesis 3, arc 2, focus 2, encoding 2, evidence -, voice 3, memorability 2
fingerprint: 321a8b582080
rubric: 1
ranked: 2026-12-12
fix: Use a visual-language boundary technique; title: Tests catch page defects, not visual judgment.

### Pages-health audited the demo 102 times and filed nothing: every audit came back incomplete {#pages-health}

#### Summary

From November 11 to December 11 the Pages-health worker was dispatched 116 times, about every 6 hours, and finished 102 audits of the synthetic Pages demo. All 102 ended in a noop with 0 PRs: 98 found dashboard navigation incomplete and 4 had a failed collector. The collector's scroll step hits elements that detach as views re-render; the worker says so in every noop, but a noop is a green run, so nobody is told.

#### Keywords

CAO, Rendered experience, self-care-pages-health, Pages health, synthetic Pages demo, Lighthouse, navigation coverage, incomplete audit, noop, silent failure, collector, scrollIntoViewIfNeeded, detached element, Animated dashboard, show evidence

#### Captions

- Is the published demo site healthy?
- A worker audits it about every six hours. Over the month it was dispatched 116 times and finished 102 audits, and it filed nothing at all.
- So the site is fine?
- We can't tell. Every one of those audits came back incomplete. In the latest, 47 of 66 pages on desktop never finished navigation, and the worker correctly called it a no-op rather than a pass.
- Why are they incomplete?
- The checker scrolls each dashboard view into place, and the view re-renders under it. Ninety-one of the ninety-eight no-ops name the same detached-element error.
- Why did nobody notice?
- A no-op is a green run, so no one is alerted. The same symptom was reported in October and closed as not planned. Silence here is blindness, not health.

#### Steps

- Monitor: a playhead sweeps November 11 to December 11; 116 dispatches about every 6 hours (none December 4–8), 102 audits finished, and the complete-audit and filed lanes stay at 0.
- Latest audit, December 11: navigation incomplete for 47 of 66 pages on desktop, 42 on mobile and 27 on low-bandwidth, so the agent called noop instead of opening a PR.
- Cause: the collector's scroll step (line 121) hits detached elements as views re-render; 91 of 98 noops name it. The prompt treats an incomplete check as a finding and a reason to noop.
- Limits: a noop is a green run, so nobody is told; issue #20028 reported 136 of 210 checks incomplete in October and was closed not planned. The site may be fine; this evidence cannot say. Runs are not work.

#### Reading

deck

#### Visualization

slide-type: data
analytical-intent: temporal, part-to-whole
narrative-pattern: anomaly, reveal
techniques: timeline, strip-plot, big-number, bar-chart, code-listing
composition: dashboard
animation: playhead, staged-transition
devices: annotation, highlight, direct-labels, reference-line, evidence-drill

#### Evidence

verified: e1f901e0d787aeea6f51c3172fcecb0ce17ee848 2026-12-11
config: .github/workflows/self-care-pages-health.md

#### Rank

total: 95.5
scores: thesis 3, arc 3, focus 2, encoding 3, evidence 3, voice 3, memorability 3
fingerprint: 5b359f0f8f6a
rubric: 1
ranked: 2026-12-12
fix: data-stories §8 anomaly/reveal recipe; title: No-op runs hide an unhealthy demo.

### The dashboard reviewer filed 151 issues and closed 147 of them itself {#dashboard-review}

#### Summary

The dashboard-review worker filed 151 issues, 149 of them between September 3 and 10; 147 were closed automatically when it filed its next issue, 3 by a maintainer and 1 by expiry. From November 11 to December 11 it filed none, while its runs filed 18 failure reports, 12 saying the review could not finish.

#### Keywords

CAO, Rendered experience, self-care-dashboard-review, close-older-issues, deduplicate-by-title, failure reports, report incomplete, unit chart, show evidence

#### Captions

- How many issues did the dashboard reviewer file?
- 151, one square each, and almost all of them in a single September week.
- Most were closed as not planned. Did people reject them?
- No. 147 closed themselves: each new issue replaced the one before it. A maintainer closed three, and one expired.
- So this month it filed nothing. Is the dashboard clean?
- Not necessarily. Its runs filed 18 failure reports, and 12 say the review could not finish. Quiet is not clean.

#### Steps

- 151 issue squares stack by creation day: 149 from September 3 to 10, then one each on October 4 and 17. Select any square to see its issue.
- The squares regroup by who closed them: 147 by the worker's own next issue through close-older-issues, 2 completed and 1 closed by a maintainer, 1 expired; an evidence button opens the safe-outputs block.
- The issue squares fade to show 0 issues in the window, and 18 hollow squares appear as failure reports: 12 incomplete (7 empty grader output, 3 persona reviewers unavailable, 2 browser routing unverified), 4 failed before the agent started, 1 activation failure, 1 without a terminal safe output.
- A footer quotes the decision rule: no issue both when the dashboard is fine and when the review cannot run; 1,704 runs are dispatches, not reviews.

#### Reading

deck

#### Visualization

slide-type: data
analytical-intent: part-to-whole, temporal
narrative-pattern: reveal, contrast
techniques: unit-chart
composition: juxtaposed
animation: morph, staged-transition
devices: annotation, direct-labels, highlight, evidence-drill

#### Evidence

config: .github/workflows/self-care-dashboard-review.md

#### Rank

total: 95.5
scores: thesis 3, arc 3, focus 2, encoding 3, evidence 3, voice 3, memorability 3
fingerprint: b2d0bb976159
rubric: 1
ranked: 2026-12-12
fix: slide-patterns unit-chart archetype; title: The reviewer erased 147 of its own 151 issues.

### Sixteen accessibility fixes merged, most six lines long; one text-spacing barrier resists {#accessibility-checker}

#### Summary

From November 11 to December 11 the accessibility worker audited the rendered docs site and opened 24 draft PRs. 16 merged, with a median of 6 changed lines in 1 file and a median of 7.4 hours from draft to merge; 3 closed fixes came back in a later PR and merged. One barrier resists: three attempts at WCAG 1.4.12 text spacing each asked for an 18 to 27 px taller landing hero, and all three were closed without a comment.

#### Keywords

CAO, Rendered experience, self-care-accessibility-checker, accessibility, WCAG 2.2, axe-core, text spacing, 1.4.12, pause control, 2.2.2, draft pull request, smallest coherent change, time to merge, retry, Measured chart that animates into evidence, show evidence

#### Captions

- Does anything the accessibility worker finds actually reach the site?
- Yes. In a month it opened 24 draft PRs and 16 were merged, usually within a working day.
- How big are those fixes?
- Tiny on purpose. The median merged fix changes six lines in one file, because the prompt asks for the smallest change to the root cause and the safe output allows at most four docs files.
- What happens when a fix is rejected?
- Sometimes it comes back better. The catalog pause control was closed once at 67 lines, then merged two weeks later.
- So where does it get stuck?
- On a design call. Three times it proposed a taller landing hero to pass text spacing, and three times the PR was closed without a word. That needs a person, not a smaller diff.

#### Steps

- Drop-in: a playhead sweeps November 11 to December 11 and drops in the 24 draft PRs the worker opened, by date and changed lines on a log scale.
- Sort: 16 merged (filled) and 8 closed (hollow); the median merged fix changes 6 lines in 1 file, the largest 76 lines.
- Speed: the merged PRs took a median of 7.4 hours from draft to merge, from 0.3 to 81.5 hours.
- Retries: three closed fixes came back and merged, matched by title: glow loop (#20701 → #20744), link underline (#21216 → #21356) and pause control (#21146 → #22002).
- Resists: three WCAG 1.4.12 text-spacing attempts (#21128, #21604, #22036) proposed the same 18 to 27 px taller hero and were each closed without a comment. Not re-verified on main; runs are not work.

#### Reading

deck

#### Visualization

slide-type: data
analytical-intent: distribution, temporal
narrative-pattern: reveal, anomaly
techniques: strip-plot, dot-plot, big-number, timeline
composition: juxtaposed
animation: playhead, staged-transition, progressive-reveal
devices: annotation, highlight, reference-line, direct-labels, evidence-drill

#### Evidence

verified: e1f901e0d787aeea6f51c3172fcecb0ce17ee848 2026-12-11
config: .github/workflows/self-care-accessibility-checker.md

#### Rank

total: 95.5
scores: thesis 3, arc 3, focus 2, encoding 3, evidence 3, voice 3, memorability 3
fingerprint: 82f087b963b8
rubric: 1
ranked: 2026-12-12
fix: data-stories §8 anomaly recipe; title: Three text-spacing fixes stalled on a taller hero.

### 1,705 brand-check runs, one merged PR: most give-ups blame the test gate, not the brand {#primer-brand-checker}

#### Summary

From November 11 to December 11 the Primer brand worker was dispatched 1,705 times: 524 runs succeeded, 458 failed and 723 were cancelled. One run opened a PR that merged, #21552, which raised eight 10px captions to Primer's 12px caption size. The worker filed 32 failure reports; 16 say the required dashboard validation could not pass in the runner, and the prompt forbids a PR when any validation command fails. The merged PR reported the same end-to-end gap in its body. Merged branding PRs fell from 25 in September to 1 in November.

#### Keywords

CAO, Rendered experience, self-care-primer-brand-checker, Primer brand, brand guidance, typography, caption size, validation gate, end-to-end tests, report incomplete, failure report, concurrency, cancel-in-progress, cancelled runs, contact sheet, Dense canvas grid, show evidence

#### Captions

- If accessibility fixes land so often, what about brand fixes?
- Almost none land. The Primer brand worker was dispatched 1,705 times in a month, and one run produced a PR that merged.
- Where did all those runs go?
- Most never finished. 723 were cancelled at around 19 minutes, which fits the config: one run per target, and a new dispatch every 20 minutes replaces the one still working.
- And the runs that did finish?
- When they give up, they say why. Half of the 32 failure reports say a fix was ready but the test gate could not pass in the runner, and the prompt allows no PR unless every check passes.
- So what was the one that got through?
- A small type fix: eight 10-pixel captions raised to Primer's 12-pixel caption size, merged in two hours. Its own description admits the browser tests were not fully green either.
- What does that tell us?
- Brand output fell from 25 merged PRs in September to one in November. The blocker the reports name is the runner, not the brand. On to the words that explain the product: the docs band.

#### Steps

- Contact sheet: one cell per run, one row per UTC day, one column per 20-minute slot; 1,705 dispatches November 11 to December 11 (none December 4–8): 524 succeeded, 458 failed, 723 cancelled.
- Cancelled runs light up: 723, median 19.2 minutes. One concurrency group per target with cancel-in-progress and a dispatch about every 20 minutes, so a new dispatch likely cancels the run still working.
- 32 failure reports circled on the runs that filed them: 16 say the validation gate could not pass in the runner, 5 that Primer guidance was unavailable, 11 are timeouts or startup failures. The prompt forbids a PR when any validation command fails.
- The one keeper: run 45744950711 on November 26 opened PR #21552, eight 10px captions raised to Primer's 12px caption size, merged in 2 hours 20 minutes; its body says test:e2e was not fully green in the runner.
- Limits: 36 Primer-branding PRs all time, 34 merged: 25 in September, 8 in October, 1 in November, none in December. Runs are not work; reasons are agent-declared and the cancellation cause is inferred from config.

#### Reading

deck

#### Visualization

slide-type: data
analytical-intent: part-to-whole, temporal, distribution
narrative-pattern: overview-to-detail, contrast, anomaly
techniques: unit-chart, calendar-heatmap, stacked-bar, bar-chart, code-listing
composition: dashboard
animation: progressive-reveal, staged-transition
devices: annotation, highlight, direct-labels, perspective, evidence-drill
continuity: the contact sheet stays fixed while each step dims everything but one outcome, then the history card zooms out to all time

#### Evidence

verified: e1f901e0d787aeea6f51c3172fcecb0ce17ee848 2026-12-11
config: .github/workflows/self-care-primer-brand-checker.md

#### Rank

total: 95.5
scores: thesis 3, arc 3, focus 2, encoding 3, evidence 3, voice 3, memorability 3
fingerprint: 6403f10501ec
rubric: 1
ranked: 2026-12-12
fix: slide-patterns dense-grid archetype; title: The test gate blocks the brand fixes.

### Docs stay current, but not better {#docs-and-discoverability}

#### Summary

Band header (Docs and discoverability): Agents keep docs current with the code, but improvements to finding and building them have not landed. Dramatic question: Agents keep docs current; can they make docs better? Agents keep docs in step with the code; making them easier to find or faster to build has not landed. Makes no numeric claim; the band's evidence-backed slides carry the measured numbers.

#### Keywords

CAO, Docs and discoverability, band header, docs, specs, glossary, discoverability

#### Captions

- Keeping docs in step with code turns out to be the easy, steady win: small diffs, nearly all merged.
- The peak is the llms.txt routing slide: the auditor's own recount disputes its published score, and the correction could not reach the issue.
- The build-time slide closes the band: a measured saving still waits for someone to adopt it.

#### Rank

total: 80.7
scores: thesis 3, arc 2, focus 2, encoding 2, evidence -, voice 3, memorability 3
fingerprint: b9350c9c17fa
rubric: 1
ranked: 2026-12-12
fix: Use the data-stories §8 contrast recipe; title: Agents keep docs current, not discoverable.

### Every docs-maintainer PR merged this month: 14 of 14, median six lines added {#docs-maintainer}

#### Summary

From November 11 to December 11 the docs-maintainer was dispatched 28 times and opened 14 draft PRs; all 14 merged, a median 7.2 hours after opening, with a median diff of +6 −2 lines and never more than 3 files. Six runs were skipped because the worker's own PR was still open, six ran and changed nothing, and two failed. Example: #20651 retired the Activity workflow on November 12 and #21158 corrected three docs pages 5.2 days later, merging 14 hours after it opened.

#### Keywords

CAO, Docs and discoverability, self-care-docs-maintainer, docs drift, transform pipeline, skip-if-match, draft PR, max-patch-files, docs:build, time to merge, run outcomes, timeline, strip plot, proofreader, show evidence

#### Captions

- The docs band opens with the worker that keeps prose in step with merges. Does anyone actually merge what it writes?
- Every time. It opened 14 draft docs PRs in a month and all 14 merged, a median seven hours after opening.
- How does it avoid flooding reviewers?
- It holds back. Six runs were skipped, and every one sits under an open docs-maintainer PR: skip-if-match stops it until its own PR is reviewed.
- What does one fix look like?
- #20651 retired the Activity workflow, but three pages still described it. Five days later #21158 rewrote them to describe native collection, docs:build passed, and it merged the next morning.
- Why do people merge them so quickly?
- They are small: a median six lines added, never more than three files, all Markdown under docs/. Twelve of 14 merged within a day.
- What can't this show?
- Whether anyone read the docs. There is no reader metric or coverage measure, and runs are dispatches, not work. Docs follow code; specs must follow too.

#### Steps

- Pipeline: a merged code PR, the docs-maintainer agent, drift found in at most three docs files, docs:build, then one draft PR a person merges. Below, 28 runs November 11 to December 11 as dots on a timeline and 14 PRs as bars from open to merge; no runs December 4–8.
- Runs sort into outcome rows: 14 opened a PR, 6 ran with no PR, 2 failed at the agent job, 6 were skipped. All 6 skipped runs fall inside the open spans of #21228 or #21353: skip-if-match waits for the worker's own PR.
- One fix: a bracket from #20651 merging (November 12) to #21158 opening 5.2 days later; the card shows the before/after passage. Three files, docs:build passed, merged 14 hours after opening.
- Merge times on a log strip: median 7.2 hours, 12 of 14 within a day; median diff +6 −2, at most 3 files; 14/14 merged.
- Limits: no reader or coverage metric, reverts not checked, noop reasons for 6 runs unpublished; runs are dispatches, not work, and a merge is a human decision.

#### Reading

deck

#### Visualization

slide-type: diagram
analytical-intent: temporal, part-to-whole, distribution
narrative-pattern: overview-to-detail, contrast
techniques: flow-diagram, timeline, strip-plot, code-listing
composition: dashboard
animation: progressive-reveal, staged-transition
devices: annotation, highlight, direct-labels, evidence-drill
continuity: the pipeline and timeline stay fixed; run dots drop from one lane into outcome rows, then one PR is bracketed and its diff opens on the side

#### Evidence

verified: e1f901e0d787aeea6f51c3172fcecb0ce17ee848 2026-12-11
config: .github/workflows/self-care-docs-maintainer.md

#### Rank

total: 81.8
scores: thesis 3, arc 3, focus 1, encoding 2, evidence 3, voice 3, memorability 2
fingerprint: ff31445af521
rubric: 1
ranked: 2026-12-12
why: The dense dashboard and text competes for attention.
fix: data-stories §8 one-message recipe; title: Small, fast docs fixes are getting merged.

### 13 spec fixes merged, a median 3.1 days after the code {#specs-maintainer}

#### Summary

When merged code changes behavior that a specification should bind, the specs-maintainer opens one draft PR that specifies only what the code now enforces. From November 11 to December 11 it opened 16 draft spec PRs and 13 merged, a median 4.5 hours after opening, +199/−10 lines in total. Each fix landed a median 3.1 days (at most 6.4) after the code PR it cites, and in 12 of 13 most of that gap came before the draft opened: the wait is in noticing the drift, not in reviewing the fix. Example: #22147 added four Azure Container Apps proxy ranges to hosted.go on December 3 without touching specs/; #22328 added the matching MUST rules to server-rate-limiting.md §4 six days later.

#### Keywords

CAO, Docs and discoverability, self-care-specs-maintainer, specs maintainer, specification drift, specs/, normative requirements, RFC 2119, MUST, create-pull-request, draft PR, allowed-files specs/*.md, max-patch-files, protected-files fallback-to-issue, CAO_TRUSTED_PROXY_CIDRS, trusted proxy, Azure Container Apps, server-rate-limiting, hosted.go, code to spec lag, detection versus review, sorted bar chart, show evidence

#### Captions

- What happens when code changes a rule and the spec stays silent?
- On December 3 a pull request taught the hosted server to trust four Azure Container Apps proxy ranges. It changed the Go code and no specification; no spec even named the setting.
- What did the specs-maintainer do about it?
- Six days later it opened a draft that wrote the rule into the rate-limiting spec as MUST statements, citing the code PR and the files that enforce it. A reviewer merged it within three hours.
- Is that one example or the pattern?
- Thirteen of its sixteen spec drafts merged this month. Lined up from the code change they follow, they land a median of three days later, never more than six and a half.
- So where do those three days go?
- Almost all of it is waiting for the draft to exist. In twelve of the thirteen, most of the gap passed before the draft opened; once it opened, review took a median four and a half hours.
- What does this not show?
- Three drafts closed unmerged, and two fallback issues for one Windows fix were closed as not planned. Nothing here checks that the specs stay true after they merge.

#### Steps

- Code: the #22147 diff of hosted.go, merged December 3, with four new 100.100.x proxy prefixes highlighted; the spec panel shows §4 with an empty dashed slot: CAO_TRUSTED_PROXY_CIDRS was not mentioned in any spec.
- Consequence: the slot fills with the paragraph from #22328 (+19 lines, MUST rules), its Azure range lines highlighted and wired back to the code lines, labelled 6.1 days later; the PR merged 2.9 hours after opening.
- All fixes: the example panels give way to one bar chart of the 13 merged spec PRs, longest first, each bar growing from the cited code merge (0 d) to the spec merge, with its lag labelled; a dashed median line at 3.1 days; #22328 highlighted as the example.
- Where the wait is: each bar splits where the draft opened (blue before, grey after) and a callout reads 12 of 13 spent most of the gap before the draft opened: median 3.0 days to open it, 4.5 hours to merge it.
- Limits: one line under the chart: 3 of 16 drafts closed unmerged (reasons not read), 2 fallback issues closed not planned, nothing checks that specs stay true after merge.

#### Reading

deck

#### Visualization

slide-type: data
analytical-intent: temporal, comparison, part-to-whole
narrative-pattern: reveal, contrast
techniques: code-listing, stacked-bar
composition: sequential
animation: staged-transition
devices: highlight, annotation, direct-labels, reference-line, evidence-drill

#### Evidence

verified: e1f901e0d787aeea6f51c3172fcecb0ce17ee848 2026-12-11
config: .github/workflows/self-care-specs-maintainer.md

#### Rank

total: 95.5
scores: thesis 3, arc 3, focus 2, encoding 3, evidence 3, voice 3, memorability 3
fingerprint: ea40b348817d
rubric: 1
ranked: 2026-12-12
fix: Emphasize the pre-draft wait and keep one representative example.

### 26 terms joined the glossary in a month, each cited to two sources {#glossary}

#### Summary

The glossary worker opened 16 draft PRs and 13 merged, a median 8.5 hours after opening, adding 26 terms to docs/glossary.md; each term's PR cites a normative definition and an implementation use.

#### Keywords

CAO, Docs and discoverability, self-care-glossary, glossary, two-source rule, normative definition, implementation use, draft PR, allowed-files, max-patch-files, Adoption, Survival gate, Synthetic enterprise demo, Clickable explorer, term card, show evidence

#### Captions

- Specs keep coining words: Adoption, Survival gate, Run bundle. Where does a new reader look them up?
- In docs/glossary.md. In one month the glossary worker added 26 terms through 13 merged draft PRs, a median 8.5 hours from draft to merge.
- What stops it inventing vocabulary?
- Line 141 of its prompt: a term needs a normative definition plus an implementation use, or two independent current uses. PR text alone never counts.
- What does one term look like?
- #21081 added five Value terms on November 17. Adoption cites specs/value.md section 2.2 and safe_output_adoption.go, and its definition is still there at the pinned commit.
- Does it always get it right?
- No. Three PRs closed unmerged proposed six terms; Synthetic enterprise demo landed on its third try, four never landed, and nothing measures whether readers use the glossary.

#### Steps

- Rule: line 141 admits a term only with a normative definition plus an implementation use, or two independent uses; PR text alone never counts. The term card shows the two empty source slots every term must fill.
- Terms: 13 merged PRs, one row each by merge date, add 26 terms as buttons, +105/−1 lines, median 8.5 hours from draft to merge. #21394 only revised one existing definition. Pick any term to open its card.
- Example: #21081 added five Value terms on November 17. Adoption's card shows its definition at the pinned SHA and its two sources: specs/value.md §2.2 and safe_output_adoption.go.
- Limits: Synthetic enterprise demo landed on the third try after #20713 and #21218 closed. 3 closed PRs proposed 6 terms and 4 never landed, reasons not read. 1 issue closed not planned, 2 failure reports, no measure of glossary readers.

#### Reading

deck

#### Visualization

slide-type: data
analytical-intent: part-to-whole, temporal
narrative-pattern: overview-to-detail, accumulation
techniques: unit-chart, timeline, table
composition: panels
animation: progressive-reveal
devices: highlight, direct-labels, evidence-drill
continuity: the rule strip stays fixed while term chips appear by merge date; selecting a chip fills the card's two source slots the rule left empty

#### Evidence

verified: e1f901e0d787aeea6f51c3172fcecb0ce17ee848 2026-12-11
config: .github/workflows/self-care-glossary.md

#### Rank

total: 81.8
scores: thesis 2, arc 3, focus 2, encoding 3, evidence 2, voice 3, memorability 2
fingerprint: 9ede2c14c096
rubric: 1
ranked: 2026-12-12
fix: visual-language direct-label technique; title: Every new glossary term earns two sources.

### The discoverability auditor could not search issues: 17 of 27 runs ended incomplete, and no fix PR {#agent-discoverability}

#### Summary

From November 11 to December 11 the agent-discoverability worker, which plays an agent and checks that seven operational CAO questions route through skills, MCP and PostgreSQL, was dispatched 27 times. 5 runs filed an issue; each issue closed the one before it, and the last, #21620, expired on December 11, so none is open. It opened 0 fix PRs: a fix PR may touch only four site files, and every report blamed guides outside them. 17 runs ended incomplete, and every agent-declared reason says it could not search issues to deduplicate its report; its compiled GitHub tools held only the repos and actions toolsets until #22320 added a gh-proxy tool on December 8. Two lines flagged repeatedly were still in the guides on December 11.

#### Keywords

CAO, Docs and discoverability, self-care-agent-discoverability, agent routing, report_incomplete, close-older-issues, allowed-files, GitHub MCP toolsets, gh-proxy, side-by-side race, strike-out, timeline, irony

#### Captions

- Humans can find the glossary. Can agents find the evidence?
- That is this worker's job: it plays an agent with a real CAO question and checks seven routes through skills, MCP and PostgreSQL.
- What did it find?
- Five reports in a month. Each one closed the report before it, and the last expired on December 11. None is open.
- Did it fix anything?
- No. A fix PR may touch only four site files, and every report blamed a guide outside them, so it could only file issues.
- And the other runs?
- Seventeen of 27 stopped short. Each said the same thing: it could not search issues to check for duplicates. Its GitHub tools held only repos and actions.
- So the discoverability auditor could not discover its own issues.
- Until December 8, when #22320 added an issue-capable tool. The three runs since reported nothing incomplete, and two flagged lines were still in the guides on December 11.

#### Steps

- Mechanism: GitHub tools (repos, actions) feed the agent, which attempts seven routing tasks on a budget of 25 fetches, 8 MCP calls and 5 CLI commands, then files one issue OR one draft fix PR, never both. 27 runs and 5 issues animate onto a timeline November 11 to December 11.
- Issue lane: #20928 to #21620, each struck out when the next opened (close-older-issues); #21620 expired December 11; 0 open.
- Fix-PR lane: empty. Allowed files are index.html, llms.mjs, llms.txt.ts and one test; every report blamed guides outside them.
- Runs sort into rows: 5 filed an issue, 17 ended incomplete, 4 ran with no output, 1 failed before the agent. All 17 reasons cite missing issue search; the lock shows toolsets repos, actions. #22320 on December 8 adds gh-proxy; the 3 runs since reported nothing incomplete.
- Limits: docs/agent-analysis.md:184 and .github/cao/instructions.md:76 still stale on December 11; reasons are agent-declared; post-December 8 runs published nothing; runs are dispatches, not work.

#### Reading

deck

#### Visualization

slide-type: diagram
analytical-intent: temporal, part-to-whole, comparison
narrative-pattern: contrast, reveal
techniques: flow-diagram, timeline, swimlane, code-listing
composition: dashboard
animation: progressive-reveal, staged-transition
devices: annotation, highlight, direct-labels, reference-line, evidence-drill
continuity: the pipeline and two output lanes stay fixed; issue bars strike out in turn, the empty PR lane is called out, then run dots drop into outcome rows and the 17 incomplete runs stay lit against the Dec 8 tool change

#### Evidence

verified: 4534fb54ec7fae2d2a467b6d0692370fb93335d9 2026-12-11
config: .github/workflows/self-care-agent-discoverability.md

#### Rank

total: 95.5
scores: thesis 3, arc 3, focus 2, encoding 3, evidence 3, voice 3, memorability 3
fingerprint: aed297f88b8d
rubric: 1
ranked: 2026-12-12
fix: data-stories §8 reveal recipe; title: The auditor's missing tool left 17 runs incomplete.

### Four of ten doc tasks route from llms.txt within two hops, and the auditor's own recount says three {#documentation-discoverability}

#### Summary

From November 11 to December 11 the documentation-discoverability worker, which starts at llms.txt and must reach the answer to ten fixed CAO tasks within two document hops and no repository search, ran 6 times. Its published audit in #20667, last edited November 22, says 4 of 10 tasks route; 5 have no llms.txt route and 1 hits an obsolete reference. None of the four remediations had landed at main by December 11. 3 runs ended incomplete, and two of them dispute the published numbers: average hops is 1.75, not 1.5, and task 6 fails, for 3 of 10. Update-issue allows one update per run, so the issue still says 4 of 10.

#### Keywords

CAO, Docs and discoverability, self-care-documentation-discoverability, llms.txt, document hops, dead end, fallback search, obsolete reference, update-issue max, report_incomplete, route ladder, self-dispute, irony

#### Captions

- If an agent lands on our docs cold, how far does llms.txt get it?
- That is this worker's test: ten fixed tasks, two hops at most, no searching the repository.
- How many make it?
- Four. The basics, like campaign authority and setup, route cleanly.
- And the rest?
- Five stop at llms.txt itself. The data model, Dashboard Language, Redis: the pages exist, but nothing links to them. A sixth lands on a retired variable.
- Has anyone fixed the routes?
- Not by December 11. The tracker was last touched November 22.
- So four out of ten stands?
- Not even that. On December 9 the auditor said task 6 fails too, three out of ten, but it is allowed one issue update per run, and that update was already spent.

#### Steps

- Test: ten task rows start at the llms.txt hub; hop 1 and hop 2 columns lead to a dashed two-hop budget line. A task fails if it needs more than two hops or any repository search.
- Four routes draw in blue: tasks 1, 2, 6 and 10 reach instructions.md, add-campaign.md, workflow-contract.md and setup.md within the budget.
- Six fail in orange: tasks 3, 4, 5, 8 and 9 stop at llms.txt with an ✕ and the page only search finds; task 7 reaches failure-routes.md, crossed for its obsolete CAO_ACTIVITY_* row.
- Tracker strip: #20667 open from November 12, four body edits ending November 22; six run dots, three incomplete (#20978, #21409, #22342); 0 of 4 fixes at main on December 11.
- Peak: task 6 is boxed "disputed". The December 9 run says 3/10 and the November 22 run says 1.75 hops; both corrections hit update-issue max: 1, so #20667 still says 4/10. Reasons are agent-declared.

#### Reading

deck

#### Visualization

slide-type: diagram
analytical-intent: part-to-whole, comparison, temporal
narrative-pattern: anomaly, reveal
techniques: flow-diagram, timeline, code-listing
composition: dashboard
animation: progressive-reveal, staged-transition
devices: annotation, highlight, direct-labels, reference-line, evidence-drill
continuity: the ten task rows, llms.txt hub and two-hop budget line stay fixed; passing routes draw, then dead ends are crossed, the tracker strip joins underneath, and task 6 is finally boxed as disputed while the issue still says 4/10

#### Evidence

verified: 4534fb54ec7fae2d2a467b6d0692370fb93335d9 2026-12-11
config: .github/workflows/self-care-documentation-discoverability.md

#### Rank

total: 90.9
scores: thesis 3, arc 3, focus 2, encoding 3, evidence 2, voice 3, memorability 3
fingerprint: f79a05bae81a
rubric: 1
ranked: 2026-12-12
fix: slide-patterns anomaly archetype; title: The auditor's recount cuts successful routes to three.

### A projected four-minute saving on the docs build is still unadopted {#docs-build-time-investigator}

#### Summary

Between November 13 and December 8 the Documentation Pages build job went from a median 72 seconds to 662 seconds, after #22213 moved three Playwright gates into it on December 4. The docs build-time investigator measured both and filed two issues: #20815 (blobless checkout, about 19 seconds) expired as not planned, and #22341 (run the 324-second capture gate in its own job, projected 680 to 440 seconds of wall time, minus 233, at 13% more billed time) is open with no comments. Neither change is in docs.yml.

#### Keywords

CAO, Docs and discoverability, self-care-docs-build-time-investigator, Documentation Pages, docs.yml, build time, Playwright gates, dashboard capture gate, parallel job, blobless checkout, projection, billed time, stacked bar chart, unadopted proposal, issue expiry, show evidence

#### Captions

- Docs readers aside, the docs build itself costs time. Who notices when it gets slower?
- A stopwatch worker. In mid-November it timed the build job at a median 72 seconds and suggested a blobless checkout worth about 19.
- And then?
- On December 4 three Playwright gates moved into the build job. Three weeks later the same job takes a median 662 seconds, about nine times longer, and the worker caught it from run data alone.
- What did it propose?
- Run the 324-second capture gate beside the build and let deploy wait for both: median wall time 680 seconds down to a projected 440. The catch is 13% more billed time, and the number is a model, not a trial.
- Did anyone take it?
- Zero of two. The checkout fix expired unread, the capture-gate issue has no comments, and docs.yml still runs everything in one job.
- What can't this tell us?
- Whether the projection holds or why nobody picked it up. An expired issue is a missed decision, not a wrong one. From docs to the server and data layer.

#### Steps

- Baseline: one bar for November 13, the build job's median 72 seconds over 20 runs, measured for #20815. The card shows the worker's gate: file only when a change saves at least 60 seconds or 15% of the median.
- The 19 successful runs of December 6–8 slide in as stacked bars (browser install, media gate, capture gate, everything else); median line at 662 seconds, about 9× the baseline. Two runs break past 1000 seconds because browser install took 1357 and 2135 seconds.
- Everything but the capture gate dims; below the chart, wall time today (680 s) sits over the projection with the capture gate in its own job (440 s, −233 s), labelled modelled, with billed time +13%.
- Adopted in the window: 0 of 2. #20815 closed not planned by expiry on November 27; #22341 open with no comments, expiring December 23; docs.yml lines 42, 65 and 87 show neither change applied.
- Limits: the saving is a projection, timings are the worker's own reading of the Actions jobs API, most of 1,703 runs were gated no-ops, and why nobody acted is not recorded.

#### Reading

deck

#### Visualization

slide-type: data
analytical-intent: comparison, part-to-whole, uncertainty
narrative-pattern: contrast, reveal
techniques: stacked-bar, bar-chart, code-listing
composition: superposed
animation: progressive-reveal, staged-transition
devices: reference-line, highlight, direct-labels, annotation, evidence-drill
continuity: the same seconds axis holds the November baseline, the December runs and the projection, so the ninefold growth and the 233-second saving are read on one scale

#### Evidence

verified: e1f901e0d787aeea6f51c3172fcecb0ce17ee848 2026-12-11
config: .github/workflows/self-care-docs-build-time-investigator.md
data: public/cracktro/refresh/docs-build-time-investigator.md

#### Rank

total: 87.9
scores: thesis 3, arc 3, focus 2, encoding 3, evidence 2, voice 3, memorability 2
fingerprint: a20a06f629e8
rubric: 1
ranked: 2026-12-12
fix: visual-language common-scale technique; title: A projected build-time saving remains unadopted.

### Caught early, drift stays small {#server-and-data}

#### Summary

Band header (Server and data): Catching server, contract and schema drift early keeps the fixes small. Dramatic question: Does catching drift early keep server fixes small? Workers compare the server with its contracts, specs and security rules and close gaps before they grow. Makes no numeric claim; the band's evidence-backed slides carry the measured numbers.

#### Keywords

CAO, Server and data, band header, Go server, contract drift, schema drift, SOC 2

#### Captions

- Drift is cheapest the day it appears; these workers look for it on every pass.
- The peak is the CLI-consistency slide: one worker hits a new wall each time the last one falls, and still opens no pull request.
- The schema slide answers the question: caught early, most drift is a one-line fix.

#### Rank

total: 70.2
scores: thesis 2, arc 2, focus 2, encoding 2, evidence -, voice 3, memorability 2
fingerprint: 4d486f92ac5e
rubric: 1
ranked: 2026-12-12
why: Early detection keeping fixes small is only partly borne out by the band.
fix: Use the data-stories §8 qualification recipe; title: Some drift is caught early; some checks still fail.

### One logging PR at a time: 58 in a month, none overlapping {#server-go-logging}

#### Summary

In one month the Go server logging worker opened 58 draft pull requests strictly one at a time, none overlapping; 43 merged with a median of 1.6 hours, and every one changed one production Go file and its test, although its contract allowed four.

#### Keywords

Server and data, self-care-server-go-logging, Go logging, debug logger, unit tests without mocks, one source file and one test, two-file pull requests, skip-if-match, one open at a time, time to merge, package refactor, change contract, pull request timeline, unit chart, show evidence

#### Captions

- What did the Go logging worker send for review in a month?
- Fifty-eight pull requests on one lane, and not one overlapped: only one was ever open at a time.
- How did they fare?
- Forty-three merged, with a median of one point six hours; fourteen closed and one is still open. The long gap in early December is the orchestrator outage.
- What was in them?
- Every one was the same shape: one production Go file over its test. Twenty-six went into the dashboard command.
- And the contract?
- It allowed four files. Pull request 21991 used one, policy dot go, and its test, merged in twenty minutes. The worker sent one and its test, fifty-eight times.

#### Steps

- One timeline lane shows each of the 58 pull requests as a grey bar from opened to merged or closed; the caption states 0 overlaps.
- Bars take their state: 43 merged in solid blue, 14 closed dashed, 1 open outlined; the median of 1.6 hours to merge appears, and the 121-hour gap is bracketed as the Dec 4 to 8 outage.
- The same 58 appear below as tiles grouped by package, each one production Go file over its test: 26 in the dashboard command, 8 in collect, 8 in adxtrace, then smaller groups.
- PR 21991 is outlined on the lane and in the grid; a key shows the four production files the contract allowed against the one it used plus its test; the footer states the takeaway.

#### Reading

deck

#### Visualization

slide-type: data
analytical-intent: temporal, part-to-whole
narrative-pattern: accumulation, reveal
techniques: custom:pr-timeline, unit-chart
composition: single
animation: progressive-reveal
devices: highlight, direct-labels, annotation, evidence-drill

#### Evidence

verified: e1f901e0d787aeea6f51c3172fcecb0ce17ee848 2026-12-11
config: .github/workflows/self-care-server-go-logging.md

#### Rank

total: 86.4
scores: thesis 3, arc 2, focus 2, encoding 3, evidence 3, voice 3, memorability 2
fingerprint: 55c1108cc856
rubric: 1
ranked: 2026-12-12
fix: Build toward the contract-versus-actual scope as one sharp peak.

### All twenty-eight audit runs went green; thirteen changed the inventory {#data-acquisition-audit}

#### Summary

In one month the data-acquisition audit worker ran 28 times and every run succeeded, but only 15 runs opened a refresh pull request: 7 ran the agent and found no material change, and 6 stopped before the agent because the previous refresh was still open. 13 of the 15 refreshes merged with a median of 2.7 hours, and each changed only the audit and one dated ledger row.

#### Keywords

Server and data, self-care-data-acquisition-audit, data acquisition audit, GitHub read paths, inventory, refresh ledger, rate-limit bottlenecks, skip-if-match, noop, material change, green runs versus output, run outcomes, pull request timeline, lines changed, local webhook poller, orchestrator outage, show evidence

#### Captions

- From logs to the inventory of where data comes from: what does this worker keep?
- One document that lists every way CAO reads from GitHub, and where those reads could hit a limit.
- Twenty-eight runs, all green. So twenty-eight updates?
- No. Green only means the run finished. Fifteen opened a refresh, seven looked and found nothing new, six never started the agent.
- Why would a run not start?
- A refresh was still waiting for review. The workflow skips while one is open, so every skip sits inside a bar on the timeline.
- How much do the refreshes change?
- Usually a dozen lines or so: one new read path and one dated ledger row. Once, it removed four hundred lines of claims about retired code.
- And what does a typical one add?
- Pull request 22392 added the local webhook poller and its two reads, and merged in about an hour. Data paths now sit behind service boundaries; the next worker watches them.

#### Steps

- 28 run dots appear one by one along a month-long time axis, each green with a check mark.
- The dots recolor by what the run did: 15 opened a refresh PR, 7 ran the agent with no material change, 6 skipped at pre-activation; a legend gives the counts.
- A pull request lane on the same axis shows each refresh from open to merge or close: 13 merged, 2 closed, median 2.7 hours; guides drop from every skipped run into an open bar, and the Dec 4 to 8 gap is bracketed.
- Diverging bars show lines added and removed per refresh, with the median size and the 426-line removal in #20927 labelled.
- PR 22392 is ringed with its files, reads and merge time; a limits line says completeness is not measured; the footer states the takeaway.

#### Reading

deck

#### Visualization

slide-type: data
analytical-intent: temporal, part-to-whole, distribution
narrative-pattern: reveal, contrast
techniques: timeline, custom:pr-timeline, custom:diverging-bar
composition: dashboard
animation: progressive-reveal, custom:recolor
devices: highlight, direct-labels, annotation, evidence-drill
continuity: one month axis runs under all three panels, so each skipped run drops straight into the open refresh that blocked it and each refresh's size sits under its own bar

#### Evidence

verified: e1f901e0d787aeea6f51c3172fcecb0ce17ee848 2026-12-11
config: .github/workflows/self-care-data-acquisition-audit.md
data: public/cracktro/refresh/data-acquisition-audit.md

#### Rank

total: 90.9
scores: thesis 3, arc 3, focus 2, encoding 3, evidence 2, voice 3, memorability 3
fingerprint: 3dd4e0ed0f0f
rubric: 1
ranked: 2026-12-12
fix: slide-patterns reveal archetype; title: Green runs didn't mean 28 inventory updates.

### Seven of twelve contract fixes pulled the Redis adapter back in line {#calesi-design-principles}

#### Summary

In one month the Calesi design-principles worker opened 12 draft pull requests against the Go server's service boundaries and 9 merged (+755/-38 in 24 files, median 3.6 hours); 7 fixed the Redis operational adapter where it accepted what memory and PostgreSQL rejected, and 10 of 12 extended the one shared conformance test that runs every real adapter.

#### Keywords

Server and data, self-care-calesi-design-principles, Calesi design principles, service boundaries, interchangeable implementations, shared operational contract, conformance test, memory adapter, PostgreSQL adapter, Redis adapter, TransferOwners, regression test, boundary map, show evidence

#### Captions

- Where do the Go server's service boundaries drift?
- One contract, three real adapters behind it: memory, PostgreSQL and Redis. They are supposed to be interchangeable.
- Are they?
- Not always. Pull request 21324 sent the same call to all three: two said no, Redis quietly said yes.
- How often did the worker find something like that?
- Twelve draft pull requests in a month, and seven of them landed on Redis. None touched the in-memory adapter.
- Did they stick?
- Nine merged, with a median of three and a half hours. Both closed ones were Redis, and each came back on the same file within hours and merged.
- So what is the lesson?
- The shared test is the lever: a disagreement between adapters becomes a failing test instead of a surprise. A bounded pass is still not a certificate.

#### Steps

- The boundary map: a consumer, the shared operational contract with its conformance test, and three adapter rooms (memory, PostgreSQL, Redis) plus a dashed lane for other boundaries.
- PR 21324's call, TransferOwners with installation 0, travels to every adapter: memory and PostgreSQL reject it, Redis accepts it in orange.
- Twelve PR packets travel in the order opened to the adapter each fixed: Redis 7, PostgreSQL 3, other 2, memory none; the 10-of-12 shared-test number lights up.
- States colour the packets (9 merged, 2 closed, 1 open), two arrows link each closed Redis PR to its same-file retry, and the merge KPIs appear.
- PR 21324 stays highlighted; a limits line excludes runs and failure issues and the footer states the takeaway.

#### Reading

deck

#### Visualization

slide-type: data
analytical-intent: part-to-whole, comparison
narrative-pattern: reveal, contrast
techniques: unit-chart, custom:boundary-map
composition: single
animation: progressive-reveal, staged-transition
devices: highlight, direct-labels, annotation, evidence-drill

#### Evidence

verified: e1f901e0d787aeea6f51c3172fcecb0ce17ee848 2026-12-11
config: .github/workflows/self-care-calesi-design-principles.md

#### Rank

total: 90.9
scores: thesis 3, arc 3, focus 2, encoding 3, evidence 2, voice 3, memorability 3
fingerprint: c0ed964f1803
rubric: 1
ranked: 2026-12-12
fix: visual-language direct-label technique; title: The shared test exposed Redis's quiet yes.

### 1,705 runs, no PR: the CLI worker lost its linter, then its compiler, then its patch {#cli-consistency}

#### Summary

The CLI-consistency worker opened no PR from November 11 to December 11 (145 of 1,705 runs succeeded): each blocker got it one wall further along its own checklist, from a missing golangci-lint at check 2 (12 reports) to a denied gh-aw compiler at check 3 (10) to a 4-file patch rejected after the agent at check 5 on December 11.


#### Keywords

CAO, Server and data, self-care-cli-consistency, SelfCare / CLI Consistency, gh cao, cao-dashboard, golangci-lint, gh-aw compiler, npm run compile, tool policy, allowed-files, safe_outputs, create_pull_request, report_incomplete, failure report, blocker ladder, scenario console, show evidence

#### Captions

- Why has the CLI worker not opened a single pull request this month?
- In mid-November it stalled at check two. The linter was unavailable, and its own prompt says missing tooling is a blocker, not permission to skip. Twelve reports say so.
- So it got stuck at the same place all month?
- No, it kept getting further. From late November the wall moved one check on: Markdown changes need the gh-aw compiler, and tool policy refused to install it. Ten more reports, edits put back each time.
- Did it ever reach the end?
- Once, on December eleventh. It worked around the install, finished a four-file migration and asked for a pull request. Then the check that runs after the agent rejected the files, although the allowed list appears to name them. That issue is still open.
- What should we take from it?
- Each wall it cleared exposed the next, so a month of obedient runs produced nothing. Fixing one blocker is not enough, and runs are not work: its only merged change, #19824, is what a pass looks like.


#### Steps

- Nov 13–27: the first ladder bar stops at a red wall on check 2 (golangci-lint, MISSING) beside 12 report squares; the terminal replays run 44463955368 ending in report_incomplete with the agent's reason; the pull request column reads none and the panel shows 0 PRs.
- Nov 28–Dec 9: a second bar grows one check further to a wall on check 3 (npm run compile, DENIED) beside 10 squares; the terminal replays run 46598785353: gh-aw v1.4.2 install denied, edits restored.
- December 11 (peak): the third bar runs past every agent check, noting the sidestepped install, into the shaded after-the-agent column and hits check 5 (allowed files, REJECTED); the terminal replays run 48739679998 and the 4 rejected paths; the pull request column stays empty.
- Limits: the panel adds that 145 of 1,705 runs succeeded and runs are not work, reasons are agent-declared, golangci-lint is installed before the agent (L138) so why it was missing is open, no runs Dec 4–8, and 18 more reports give other reasons or none; #19824 shows a pass. Each row stays clickable to replay its dispatch.


#### Reading

deck

#### Visualization

slide-type: data
analytical-intent: comparison, temporal
narrative-pattern: journey, anomaly
techniques: bar-chart, unit-chart, code-listing
composition: panels
animation: staged-transition, progressive-reveal
devices: highlight, direct-labels, annotation, evidence-drill


#### Evidence

verified: 4534fb54ec7fae2d2a467b6d0692370fb93335d9 2026-12-11
config: .github/workflows/self-care-cli-consistency.md

#### Rank

total: 95.5
scores: thesis 3, arc 3, focus 2, encoding 3, evidence 3, voice 3, memorability 3
fingerprint: b18376852a30
rubric: 1
ranked: 2026-12-12
fix: Use the journey archetype to simplify the dense replay panel.

### Three of four SOC 2 readiness fixes merged; two make server clients refuse redirects {#server-soc2}

#### Summary

In one month the SOC 2 readiness worker opened 4 draft pull requests and 3 merged (+123 −3 in 6 files, median 5.7 hours). Two of them stop server HTTP clients from following redirects, including the ADX token request that carries a client secret; the third bounds a policy-file read. The workflow records every fix as proposed, not deployed, and makes no attestation.

#### Keywords

Server and data, self-care-server-soc2, SOC 2 readiness, ADX OAuth token, client secret, redirect, CheckRedirect, noRedirect, ambient proxy, marketplace adapter, LimitReader, bounded read, policy file, proposed not deployed, operating effectiveness, code and consequence, diff, show evidence

#### Captions

- What does a SOC 2 readiness worker actually change in a Go server?
- Small things with a clear consequence. Take the ADX exporter: its token request carries a client secret, and the library client it used would follow a redirect.
- So where could the secret end up?
- Wherever the redirect pointed. One line now hands it a client that refuses redirects, so the secret only ever goes to the fixed Entra address.
- Was that the only one?
- A second fix does the same for the local marketplace call, and also ignores ambient proxy settings. A third stops reading the policy file at four mebibytes.
- How did review go?
- Three of four merged, median under six hours, none touching more than nine production lines. The fourth, another read bound, was closed.
- Does that make the server compliant?
- No. Merged is not deployed, and the workflow is told to call each fix proposed and never to claim an attestation.

#### Steps

- The ADX token code is shown before the fix; on the right, the client secret travels along a marching dashed detour from the token URL's redirect to an elsewhere box.
- The new lines appear and the old one is struck through; the detour greys out, a cross labelled noRedirect cuts it, and the secret slides back onto the token path.
- The code panel swaps to the marketplace change; the diagram shows the loopback call with both the ambient-proxy branch and the redirect branch crossed out.
- The code panel swaps to the policy-file read; the diagram shows an oversized file stopped by a 4 MiB plus one byte limit before it is parsed.
- All four pull request chips light, the closed one dashed; a limits line and the footer takeaway appear.

#### Reading

deck

#### Visualization

slide-type: code
analytical-intent: flow, comparison
narrative-pattern: contrast, transformation
techniques: code-listing, flow-diagram
composition: juxtaposed
animation: staged-transition
devices: highlight, annotation, direct-labels, evidence-drill

#### Evidence

verified: e1f901e0d787aeea6f51c3172fcecb0ce17ee848 2026-12-11
config: .github/workflows/self-care-server-soc2.md

#### Rank

total: 80.3
scores: thesis 3, arc 3, focus 1, encoding 2, evidence 2, voice 3, memorability 3
fingerprint: 1278886a59d7
rubric: 1
ranked: 2026-12-12
why: The 441-word final frame and multiple code excerpts compete with the central redirect-risk message.
fix: slide-patterns before/after archetype; title: Two server clients now refuse redirects.

### A one-file docs worker caught two specs contradicting each other; the fix touched 11 files {#database-architecture}

#### Summary

In one month the database-architecture worker opened 4 pull requests against the data architecture guide and all 4 merged (median 4.7 hours). In #21426 it found that specs/server-ingestion.md and specs/dashboard-data.md disagreed, at the same commit, on whether the default Actions profile publishes a snapshot artifact. Limited to that one guide, it marked the conflict and asked a human to decide; a follow-up commit on the PR removed the obsolete guidance from 11 files, three specs included.

#### Keywords

Server and data, self-care-database-architecture, data architecture guide, cloud architect, Actions profile, snapshot publication, source conflict, specs/server-ingestion.md, specs/dashboard-data.md, normative conflict, max-patch-files, allowed-files, human review, trace across panels, show evidence

#### Captions

- What can an agent that may edit one docs file actually catch?
- More than the file. This worker keeps the data architecture guide accurate, and its write limit is exactly one file: that guide.
- What did the guide claim?
- That the default Actions profile publishes an immutable dashboard artifact. The server-ingestion spec agreed.
- And the other sources?
- The dashboard-data spec, at the same commit, said no Actions workflow publishes that artifact. The specs contradicted each other.
- Which side did the worker pick?
- Neither. Its prompt says conflicts stay explicit, so it marked the step as a publication conflict and asked a maintainer to decide.
- What happened next?
- A follow-up commit on the same pull request removed the obsolete guidance from eleven files, three specs among them, and it merged the next day. All four of the worker's pull requests merged, median under five hours.

#### Steps

- Panel one shows the guide's claim about Actions-profile publication and the worker's write limit: one file, this guide only, never specs.
- A blue wire runs from the claim to the server-ingestion spec excerpt, which is tagged as agreeing with the guide.
- An orange dashed wire runs to the dashboard-data spec excerpt at the same commit; it is tagged as contradicting, and a not-equal sign appears between the two specs.
- A wire leads from the conflict to panel three: the worker's one-file commit, which picked no side and asked a human to decide.
- The follow-up commit's card appears with a bar per file for 11 files, three specs in orange; PR stamps for all four merged PRs, the median and a limits line appear.

#### Reading

deck

#### Visualization

slide-type: diagram
analytical-intent: flow, comparison
narrative-pattern: reveal, contrast
techniques: flow-diagram, bar-chart, custom:trace-across-panels
composition: panels
animation: progressive-reveal, custom:wire-trace
devices: highlight, annotation, direct-labels, evidence-drill

#### Evidence

verified: e1f901e0d787aeea6f51c3172fcecb0ce17ee848 2026-12-11
config: .github/workflows/self-care-database-architecture.md

#### Rank

total: 87.9
scores: thesis 3, arc 3, focus 2, encoding 3, evidence 2, voice 2, memorability 3
fingerprint: e993c209552c
rubric: 1
ranked: 2026-12-12
fix: data-stories §8 contradiction recipe; title: The worker exposed a conflict, not a verdict.

### Schema drift caught early is a one-line fix: two of three were exactly that {#dashboard-data-schema}

#### Summary

In one month the dashboard data-schema worker opened 3 pull requests against specs/dashboard-data.md and all 3 merged (+12 −12, median 4.0 hours). Two were one-line version corrections: a paragraph its own first fix had missed, and a PostgreSQL model version still documented as 19 ten days after the Go code moved to 20. The worker compares a contract generated from code with the spec and may edit only that one file.

#### Keywords

Server and data, self-care-dashboard-data-schema, specs/dashboard-data.md, schema drift, IndexedDB upgrade versions, 44 45 46, DATABASE_VERSION, CANONICAL_SCHEMA_VERSION, SchemaVersion 20, PostgreSQL canonical model, data contract, pre-agent step, documentation drift, proofreading marks, one-line fix, noop, show evidence

#### Captions

- What goes wrong in a 5,500-line data spec?
- The numbers it repeats. The code owns the versions: IndexedDB accepts upgrades from 44, 45 and 46, and the Go model is version 20. The spec has to say the same thing in several places.
- How does the worker know what the code says?
- A step before the agent snapshots the versions from source into one JSON file. The worker compares that with the spec and may only edit the spec.
- What did it find?
- Three paragraphs still said 44 or 45, seventeen days after the code added 46. It fixed them in a pull request that merged in ten minutes, and missed a fourth.
- And the fourth?
- The same worker caught it a week later. One line.
- Then?
- The storage table still said the Postgres model was 19; the Go code had said 20 for ten days. One cell. All three merged, median four hours.
- So it prevented bugs?
- We can't say that. Twenty-seven runs, twenty-five successful, and runs aren't work. No runtime test ran; what we can say is the drift was caught in days, as one-line edits.

#### Steps

- Two code cards show the facts the spec must repeat, IndexedDB upgrades from 44, 45 and 46 and the Go SchemaVersion 20, beside a to-scale page of specs/dashboard-data.md; the contract file and the schema worker sit below the cards.
- #20837 marks three places on the page, the intro rewording and two upgrade paragraphs gaining 46; its fact row lights.
- #21306 marks a fourth paragraph, boxed as the one #20837 missed; the earlier marks dim.
- #21535 marks one table cell near the top, the Postgres model 19 changed to 20.
- All marks light; the runs and limits row and the footer takeaway appear.

#### Reading

deck

#### Visualization

slide-type: data
analytical-intent: spatial, comparison
narrative-pattern: accumulation, anomaly
techniques: illustration, custom:proofreading-marks, table
composition: juxtaposed
animation: progressive-reveal
devices: annotation, highlight, direct-labels, evidence-drill

#### Evidence

verified: 4534fb54ec7fae2d2a467b6d0692370fb93335d9 2026-12-11
config: .github/workflows/self-care-dashboard-data-schema.md

#### Rank

total: 84.8
scores: thesis 3, arc 3, focus 2, encoding 2, evidence 2, voice 3, memorability 3
fingerprint: 910b20a6ed6a
rubric: 1
ranked: 2026-12-12
fix: visual-language proofreading-marks technique; title: Two of three fixes were one-line version corrections.

### Agents draft; people decide {#results}

#### Summary

Band header (Results): Agents only draft, and people decide what becomes merged work. Dramatic question: What turns a month of agent runs into merged work? Every agent change arrives as a draft, and only a reviewer's merge turns it into work. Makes no numeric claim; the band's evidence-backed slides carry the measured numbers.

#### Keywords

CAO, Results, band header, hand-offs, guardrails, merged work

#### Captions

- Runs are cheap; the decision that counts is a person's merge.
- The peak is the results slide: two workers with the same number of runs end with fifty merges and none.
- Effort is not the difference; whether a worker can reach a reviewable draft is.

#### Rank

total: 77.2
scores: thesis 3, arc 2, focus 2, encoding 2, evidence -, voice 3, memorability 2
fingerprint: 00f14fcb96ae
rubric: 1
ranked: 2026-12-12
fix: Use the data-stories §8 contrast recipe; title: Human review turns agent drafts into work.

### Humans merge agent drafts in a median three hours {#self-care-hand-offs}

#### Summary

Every self-care PR arrives as a labelled draft; of 223 opened from 2026-11-11 to 2026-12-11, reviewers merged 175 and closed 44 (4 still open), with a median of 2.9 hours from draft to merge.

#### Keywords

CAO, Results, self-care, hand-off, draft pull request, human review, time to merge, skip-if-match, safe outputs, Swimlane hand-off loop

#### Captions

- Who decides whether an agent's change lands?
- A worker can only open a draft, labelled with its own name. 19 of 22 workers do; 3 file issues only.
- Of 223 drafts in a month, people merged 175 and closed 44.
- Half the merges came within three hours; only 9 waited more than a day.
- Each decision frees the worker to propose again. Merged is not yet adopted.

#### Steps

- 0: worker → draft PR lane lit; 22 worker tiles, 19 green
- 1: outcome bar 175 merged / 44 closed / 4 open
- 2: merged split by speed, median 2.9 h marker
- 3: skip-if-match loop back to the worker; caveat and cohort evidence

#### Reading

deck

#### Visualization

slide-type: diagram
analytical-intent: flow, part-to-whole, distribution
narrative-pattern: reveal
techniques: swimlane, flow-diagram, stacked-bar, unit-chart
composition: juxtaposed
animation: progressive-reveal, custom:travelling-packet
devices: direct-labels, highlight, annotation, evidence-drill

#### Evidence

verified: e1f901e0d787aeea6f51c3172fcecb0ce17ee848 2026-12-11
config: .github/workflows/self-care-dashboard-debug-logging.md

#### Rank

total: 87.9
scores: thesis 3, arc 3, focus 2, encoding 3, evidence 2, voice 3, memorability 2
fingerprint: 23ad0c90d42f
rubric: 1
ranked: 2026-12-12
fix: Apply the data-stories §8 flow recipe; title: Human review decides which agent drafts land.

### Policy keeps the agents’ reach to one repository {#self-care-guardrails}

#### Summary

SelfCare lists three targets, but cao.json makes only githubnext/gh-cao live. From 2026-11-11 to 2026-12-11, 223 self-care PRs landed there and none landed in the two review repositories, not even an issue. When admission broke, it broke shut: 450 of 470 failed orchestrator runs stopped before the agent started.

#### Keywords

CAO, Results, self-care, cao.json, rollout policy, review mode, live mode, safe outputs, dispatch-workflow, fail closed, boundary map, travelling packets

#### Captions

- Three repositories are on the list. Can the agents reach all of them?
- Only one. cao.json marks gh-cao live; gh-aw-wizard and gh-aw-workshop stay in review.
- Inside the line, the agent reads, spends at most 200 credits, and can only dispatch workers.
- Over the month: 223 self-care PRs in gh-cao, zero PRs or issues in either review repository.
- When admission failed, 450 of 470 failed runs stopped before the agent existed.
- Zero here shows that the boundary held, not that anything tested it.

#### Reading

[
  {"type":"text","text":"A boundary diagram divides the control repository, githubnext/gh-cao, from the review-mode repositories that live policy does not enroll. Fences mark three guardrails: the cao.json target list, CAO admission in the shared control import, and read-only agent tools with declared safe outputs. Animated packets travel only inside the live zone. Tallies give the measured outcome: 223 pull requests opened in gh-cao and 0 in review repositories; 20,808 worker runs in the snapshot and 0 aimed at a review repository. A final bar shows that 450 of 470 failed orchestrator runs stopped before the agent ran. The admission lock links to the pinned self-care.md source, and an evidence button opens a sample run."}
]

#### Visualization

slide-type: diagram
analytical-intent: flow, comparison
narrative-pattern: reveal, contrast
techniques: flow-diagram, big-number, stacked-bar
composition: nested
animation: progressive-reveal, custom:travelling-packet
devices: highlight, direct-labels, annotation, evidence-drill

#### Evidence

verified: e1f901e0d787aeea6f51c3172fcecb0ce17ee848 2026-12-11
config: .github/workflows/cao.json
config: .github/workflows/self-care.md
config: .github/workflows/self-care-server-go-logging.md

#### Rank

total: 90.9
scores: thesis 3, arc 3, focus 2, encoding 3, evidence 2, voice 3, memorability 3
fingerprint: 1f36c5a3acfe
rubric: 1
ranked: 2026-12-12
fix: Apply the slide-patterns boundary-map archetype; title: The live boundary keeps agents in one repository.

### Equal runs, unequal work: 50 merges against none {#self-care-results}

#### Summary

Two self-care workers ran 1,704 times each and ended at fifty merges and at none. Across all 22 workers, the twelve that ran on every pass merged 127 pull requests but half of them merged nothing, while ten rarely-run workers merged 64; five workers had nothing accepted, two stuck in setup before the agent, two reporting incomplete and one declined.

#### Keywords

same runs, opposite outcomes, equal dispatches, accepted work, strip chart, per-worker results, worker runs, merged pull requests, zero output, failed before agent, report incomplete, not planned, runs versus output, title prefix, self-care label, show evidence

#### Captions

- Here's a puzzle. Debug logging and code quality each ran seventeen hundred and four times last month. Which one actually merged something?
- Debug logging: fifty merged pull requests. Code quality: zero. Same dispatches, and its runs kept stopping at a setup step before the agent ever started.
- So is that a fluke? Let's put all twenty-two workers on one line.
- Twelve of them ran on every pass. Together they merged a hundred twenty-seven, but half of them merged nothing at all. Ten that ran rarely still merged sixty-four.
- Colour them by outcome: a hundred seventy-seven labelled merges, fourteen more by title prefix, four checks with nothing to adopt.
- And five with nothing accepted: two stuck in setup, two whose agents said they couldn't finish, one whose proposals were declined. Fix setup first; it's the cheapest win.

#### Steps

- Two workers, debug logging and code quality, each with the same 1,704-run bar; their results are hidden behind a question.
- The peak: debug logging's 50 merged pull requests appear as dots against code quality's empty box, with a large 50 : 0 and evidence pinned to both numbers.
- A beeswarm places all 22 workers by merged pull requests in two rows, ran on every pass (12 workers, 127 merged) and ran rarely (10 workers, 64 merged); the hero pair is ringed and six of the twelve busy workers pile up at zero.
- The dots take outcome colours with a key (177 labelled across 11 workers, 14 by title prefix, 4 checks, 5 nothing accepted), the zero piles are explained, and an incomplete report opens as evidence.

#### Reading

deck

#### Visualization

slide-type: data
analytical-intent: comparison, distribution, part-to-whole
narrative-pattern: contrast, reveal
techniques: unit-chart, beeswarm, big-number
composition: sequential
animation: progressive-reveal
devices: highlight, direct-labels, annotation, evidence-drill

#### Evidence

config: .github/workflows/self-care-code-improvement.md
config: .github/workflows/self-care-cli-consistency.md
config: .github/workflows/self-care-dashboard-debug-logging.md
config: .github/workflows/self-care.md

#### Rank

total: 90.9
scores: thesis 3, arc 3, focus 2, encoding 3, evidence 2, voice 3, memorability 3
fingerprint: 5218ab9a3f57
rubric: 1
ranked: 2026-12-12
fix: Label the period and evidence source more explicitly.

### Unblock five workers, then measure what stays merged {#cao-finale}

#### Summary

Next for self-care, as of 2026-12-11: five of 22 workers merged nothing, two stopped before the agent and three reported incomplete for missing tools or an incomplete baseline. Two decisions wait on people, a taller hero for WCAG 1.4.12 and a projected faster docs build. 177 self-care PRs merged in the window, and none has been checked for reverts, which the value spec requires before a merge counts as value.

#### Keywords

handover board, next shift, unblock, decide, measure, stalled workers, baseline check, report incomplete, WCAG 1.4.12, docs build time, revert check, survival window, adoption versus value, docs

#### Captions

- So what does the next shift pick up?
- First, five workers that produced nothing mergeable. None of them is a model problem: two never reach the agent, three reach it without the tools they need.
- And the things no worker can fix?
- Two decisions for people. A taller hero to pass text spacing, refused three times without a word, and a faster docs build nobody has answered.
- Then we celebrate the merges?
- Not yet. A merge is adoption, not value. Nobody has checked whether a single one of them was reverted.
- So that's the real next step?
- Make value mean the change stayed. The docs have the rest.

#### Steps

- The Unblock column lights: five of 22 workers with 0 merged PRs, each stamped before agent or incomplete with its measured blocker and evidence.
- The Decide column lights: two calls for people, the WCAG 1.4.12 taller hero after three closed PRs and the projected 680 to 440 s docs build.
- The Measure column lights: 177 self-care PRs merged in the window, labelled adoption, not value.
- Peak: 0 checked for reverts appears, with the survival and revert rules from the value spec as evidence.
- The docs link appears as the handover.

#### Reading

deck

#### Visualization

slide-type: guide
analytical-intent: part-to-whole, comparison
techniques: table, big-number, custom:handover-board
composition: panels
animation: progressive-reveal
devices: highlight, direct-labels, annotation, evidence-drill
continuity: picks up the self-care-results zeros and the 177 merges as the next shift's board

#### Evidence

verified: e1f901e0d787aeea6f51c3172fcecb0ce17ee848 2026-12-11
config: specs/value.md
config: .github/workflows/self-care-agent-discoverability.md
data: public/cracktro/refresh/cao-finale.md

#### Rank

total: 95.5
scores: thesis 3, arc 3, focus 2, encoding 3, evidence 3, voice 3, memorability 3
fingerprint: c9a504547498
rubric: 1
ranked: 2026-12-12
fix: slide-patterns handover-board archetype; title: Clear five blockers, then verify what survives.
