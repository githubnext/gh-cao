// Placeholder stub: the slide producer replaces build() with the finished slide.
window.CracktroDeck.slide({
  id: "cli-consistency",
  build: ({ stub }) => ({
    group: "server",
    notes: "Placeholder for cli-consistency. What: The CLI-consistency worker opened no PR in the window; 145 of 1,705 runs succeeded and failure reports show the Go toolchain download being denied.",
    el: stub({
      id: "cli-consistency",
      kicker: "Server and data",
      heading: "The CLI-consistency worker ran 1,705 times and opened no PR: its toolchain is denied",
      summary: "The CLI-consistency worker opened no PR in the window; 145 of 1,705 runs succeeded and failure reports show the Go toolchain download being denied.",
    }),
  }),
});
