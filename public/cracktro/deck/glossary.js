// Placeholder stub: the slide producer replaces build() with the finished slide.
window.CracktroDeck.slide({
  id: "glossary",
  build: ({ stub }) => ({
    group: "docs",
    notes: "Placeholder for glossary. What: The glossary worker opened 16 draft PRs and 13 merged, adding 105 lines and deleting 1, under a rule that each term needs two sources.",
    el: stub({
      id: "glossary",
      kicker: "Docs and discoverability",
      heading: "The glossary grew by 105 lines and only accepts terms backed by two sources",
      summary: "The glossary worker opened 16 draft PRs and 13 merged, adding 105 lines and deleting 1, under a rule that each term needs two sources.",
    }),
  }),
});
