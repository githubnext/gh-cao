---
release: v0.1.15
deck: public/cracktro
slides: .github/cracktro/slides.md
serve: public
url: https://githubnext.github.io/gh-cao/cracktro/
people: mascots
engines: workflow
visualization: editorial
social-description: "Explore how CAO grew from workflow bundles into a governed control plane."
---

# CAO history deck

The root `astro.config.mjs` configures Astro/Starlight with `/gh-cao` as its
base path. Astro copies `public/cracktro/` to the docs build, which
`.github/workflows/docs.yml` already publishes to GitHub Pages. The deck
contains only public Git history; it does not load the operational dashboard
or contact GitHub at runtime.

Install the pinned skill with
`gh skill install githubnext/cracktro skills/cracktro@v0.1.15 --agent universal --force`.
Preview with `node .agents/skills/cracktro/serve.mjs` and open the URL it prints.
After changing the slide list, regenerate captions with
`node .agents/skills/cracktro/scaffold.mjs --reading`. The deck has no recorded
voice track.

Milestone links point to public commits or release tags. To refresh the
companion activity grid, update the snapshot in `scripts/build-cracktro-history.mjs`
and run `node scripts/build-cracktro-history.mjs` from a full checkout. Use
`--check` to verify the committed data without rewriting it.
