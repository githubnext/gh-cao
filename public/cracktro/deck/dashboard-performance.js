// Placeholder stub: the slide producer replaces build() with the finished slide.
window.CracktroDeck.slide({
  id: "dashboard-performance",
  build: ({ stub }) => ({
    group: "dashboard",
    notes: "Placeholder for dashboard-performance. What: No performance PRs this window: 1,113 of 1,706 runs cancelled, and 21 failure reports say baseline evidence was incomplete, so the worker reported incomplete instead of a guess.",
    el: stub({
      id: "dashboard-performance",
      kicker: "Dashboard code health",
      heading: "The performance worker reports \"incomplete\" rather than inventing a Lighthouse score",
      summary: "No performance PRs this window: 1,113 of 1,706 runs cancelled, and 21 failure reports say baseline evidence was incomplete, so the worker reported incomplete instead of a guess.",
    }),
  }),
});
