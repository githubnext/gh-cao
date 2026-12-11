# CAO history slide list

### From bundles to a control plane {#cao-timeline}

#### Frozen

Existing intro band slide, kept as is at the author's request; change it only on an explicit request naming this slide.

#### Summary

Selected public Git milestones show how CAO grew from reusable workflow bundles into a governed control plane with an operator CLI, native collection, and a separate operational dashboard.

#### Keywords

CAO, project history, timeline, campaigns, Dashboard Language, native collection, PostgreSQL, Azure Container Apps

#### Captions

- Why did a collection of workflow bundles need a control plane?
- Reusing a workflow is the easy part. Once it can act across repositories, someone has to decide where it may run and which changes it may propose.
- Did that separation change how operators could see what was happening?
- Yes. Follow the timeline past the CLI: value computation and collection moved into the server, while the public demo stopped standing in for operational data.
- The grid shows when commits landed on the main branch, not how much value each change delivered.

#### Reading

[
  {"type":"text","text":"Move forward or backward through selected milestones from July to December 2026, or play them in sequence. The cards trace the initial workflow bundles, the control architecture, Dashboard Language, the first version tag, the native CLI, PostgreSQL Value, native collection, the synthetic Pages split, and Azure infrastructure generation. The calendar grid counts first-parent commits by UTC committer day through the pinned snapshot; cell brightness encodes relative daily activity. The scrolling timeline uses compressed spacing between dates. The current milestone and the activity grid each have a public Git source link."}
]

#### Visualization

slide-type: data
analytical-intent: temporal
narrative-pattern: journey
techniques: timeline, calendar-heatmap
composition: juxtaposed
animation: progressive-reveal
devices: direct-labels, annotation

#### Rank

total: 90.9
scores: thesis 3, arc 3, focus 3, encoding 2, evidence 3, voice 3, memorability 2
fingerprint: 82e43195cd94
rubric: 1
ranked: 2026-12-10
fix: For a future revision, mark the authority-to-observability handoff with a single timeline annotation.
