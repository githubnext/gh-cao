# Orchestrator parity vectors

`generate.mjs` runs the reference `.github/workflows/shared/control.mjs` (`admit`, then `precompute`) for
synthetic orchestrator scenarios and writes the record it produced to
`../../src/test/resources/org/cao/backend/policy/orchestrator-vectors.json`. `bin/gh` is an offline stub
for `gh api` that serves only the scenario's fixture (policy file, workflow list and repository metadata).
No network, credential or GitHub API is used. The Java test asserts every reference field is reproduced.

```sh
CAO_REPO_ROOT="$PWD" node experiments/java-backend/tools/orchestrator-vectors/generate.mjs \
  experiments/java-backend/src/test/resources/org/cao/backend/policy/orchestrator-vectors.json
```

Requires Node.js 20+ and writes (then replaces) `/tmp/gh-aw/agent/control-precompute.json`, the path the
reference program hard-codes. Regenerate and review the diff whenever `control.mjs` changes; the file is
comparison evidence, never a substitute for the specification.
