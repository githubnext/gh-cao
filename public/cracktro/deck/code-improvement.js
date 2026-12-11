// Placeholder stub: the slide producer replaces build() with the finished slide.
window.CracktroDeck.slide({
  id: "code-improvement",
  build: ({ stub }) => ({
    group: "dashboard",
    notes: "Placeholder for code-improvement. What: The code-quality worker merged 156 of 175 PRs before October, then 0 in this window: 1,132 of 1,704 runs fail at the \"Validate dashboard baseline\" step, before the agent runs.",
    el: stub({
      id: "code-improvement",
      kicker: "Dashboard code health",
      heading: "A worker with 156 merged PRs produced none this month: its baseline check fails first",
      summary: "The code-quality worker merged 156 of 175 PRs before October, then 0 in this window: 1,132 of 1,704 runs fail at the \"Validate dashboard baseline\" step, before the agent runs.",
    }),
  }),
});
