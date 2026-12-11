// Placeholder stub: the slide producer replaces build() with the finished slide.
window.CracktroDeck.slide({
  id: "dashboard-debug-logging",
  build: ({ stub }) => ({
    group: "dashboard",
    notes: "Placeholder for dashboard-debug-logging. What: The debug-logging worker opened 64 draft PRs in 30 days; 50 merged with a median of about 2.25 hours, each adding privacy-safe category logging to one or two files.",
    el: stub({
      id: "dashboard-debug-logging",
      kicker: "Dashboard code health",
      heading: "Fifty small logging PRs merged in a month, most within an afternoon",
      summary: "The debug-logging worker opened 64 draft PRs in 30 days; 50 merged with a median of about 2.25 hours, each adding privacy-safe category logging to one or two files.",
    }),
  }),
});
