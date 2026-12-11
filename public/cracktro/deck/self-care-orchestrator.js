// Placeholder stub: the slide producer replaces build() with the finished slide.
window.CracktroDeck.slide({
  id: "self-care-orchestrator",
  build: ({ stub }) => ({
    group: "selfcare",
    notes: "Placeholder for self-care-orchestrator. What: The orchestrator ran 2,159 times in 30 days; sampled runs dispatched 12 or 13 workers each, only to the one live target, and failed closed when policy could not be read.",
    el: stub({
      id: "self-care-orchestrator",
      kicker: "Self-care",
      heading: "Every 20 minutes one read-only agent dispatches up to 22 workers — to one repository",
      summary: "The orchestrator ran 2,159 times in 30 days; sampled runs dispatched 12 or 13 workers each, only to the one live target, and failed closed when policy could not be read.",
    }),
  }),
});
