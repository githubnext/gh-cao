---
release: v0.3.2
deck: public/cracktro
slides: .github/cracktro/slides.md
serve: public
url: https://githubnext.github.io/gh-cao/cracktro/
people: mascots
engines: workflow
visualization: editorial
audience: "Platform and engineering leads evaluating CAO, plus CAO contributors; familiar with GitHub Actions and pull requests, new to agentic workflows and CAO policy; want to see how CAO governs and maintains itself with its own self-care campaign; calm, concrete tone; conceptual overview with optional workflow and evidence detail"
social-description: "See how CAO governs agentic workflows and maintains its own repository with the self-care campaign."
---

# CAO self-care deck

The root `astro.config.mjs` configures Astro/Starlight with `/gh-cao` as its
base path. Astro copies `public/cracktro/` to the docs build, which
`.github/workflows/docs.yml` already publishes to GitHub Pages. The deck
contains only pinned public GitHub evidence; it does not load the operational dashboard
or contact GitHub at runtime.

Install the pinned skill with
`gh skill install githubnext/cracktro skills/cracktro@v0.3.2 --agent universal --force`.
Preview with `node .agents/skills/cracktro/serve.mjs` and open the URL it prints.
After changing the slide list, regenerate captions with
`node .agents/skills/cracktro/scaffold.mjs --reading`. The deck has no recorded
voice track.

Milestone links point to public commits or release tags. To refresh the
companion activity grid, update the snapshot in `scripts/build-cracktro-history.mjs`
and run `node scripts/build-cracktro-history.mjs` from a full checkout. Use
`--check` to verify the committed data without rewriting it.

## Audience

- **Primary readers:** platform and engineering leads deciding whether to run
  CAO (README.md:12-16 positions CAO as a dashboard plus policy-governed
  execution across enrolled repositories).
- **Secondary readers:** CAO contributors who maintain the self-care
  workflows (self-care/aw.yml:1-4; CONTRIBUTING.md).
- **Familiarity:** GitHub, Actions and pull-request review are assumed
  (README.md:18-27 starts from `gh` commands). Agentic workflows, safe
  outputs, campaigns and CAO rollout modes need a short explanation.
- **Goal:** understand what CAO is and how its `self-care` campaign keeps the
  CAO repository itself healthy through read-only agents and reviewed safe
  outputs.
- **Tone and depth:** calm, concrete overview; workflow source and evidence
  are optional detail behind evidence nodes.
- **Scope decision (author):** the deck covers the product and the self-care
  campaign only; other campaigns are out of scope.
- **Assumption:** no event brief was found; readers are inferred from the
  README and campaign manifest, not confirmed.
