import assert from "node:assert/strict";
import { execFileSync } from "node:child_process";
import { existsSync, lstatSync, mkdirSync, mkdtempSync, readFileSync, readdirSync, realpathSync, rmSync, writeFileSync } from "node:fs";
import { tmpdir } from "node:os";
import { dirname, join } from "node:path";
import test from "node:test";
import { parse } from "yaml";
import { escapedGhAwVersion, ghAwVersion, caoTaskGuide, portableSkill, root, script, workflow, workflowsDirectory } from "./workflow-contract.helpers.mjs";

// Campaign manifest, bundle, and catalog ownership contracts.

function localJavaScriptDependencies(source) {
  const dependencies = [];
  const pattern = /(?:\bfrom\s+|\bimport\s*\(\s*|\bimport\s+|\bexport\s+(?:\*|\{[^}]*\})\s+from\s+)["'](\.{1,2}\/[^"']+\.(?:c|m)?js)["']/g;
  for (const match of source.matchAll(pattern)) dependencies.push(match[1]);
  return dependencies;
}

function JavaScriptFiles(directory) {
  return readdirSync(directory, { withFileTypes: true }).flatMap((entry) => {
    const candidate = join(directory, entry.name);
    if (entry.isDirectory()) {
      return ["test", "tests", "node_modules"].includes(entry.name) ? [] : JavaScriptFiles(candidate);
    }
    return /\.(?:c|m)?js$/.test(entry.name) ? [candidate] : [];
  });
}

function MarkdownFiles(directory) {
  return readdirSync(directory, { withFileTypes: true }).flatMap((entry) => {
    const file = join(directory, entry.name);
    if (entry.isDirectory()) return MarkdownFiles(file);
    return entry.isFile() && entry.name.endsWith(".md") ? [file] : [];
  });
}

function workflowConfig(name) {
  const frontmatter = /^---\r?\n([\s\S]*?)\r?\n---/.exec(workflow(name))?.[1];
  assert.ok(frontmatter, `${name} must have frontmatter`);
  return parse(frontmatter);
}

const campaignManifests = [
  "aw.yml",
  ...readdirSync(root, { withFileTypes: true })
    .filter((entry) => entry.isDirectory() && existsSync(join(root, entry.name, "aw.yml")))
    .map((entry) => `${entry.name}/aw.yml`)
    .sort(),
];

test("campaigns and repository workflows pin the supported gh-aw version", () => {
  for (const manifest of campaignManifests) {
    assert.equal(parse(readFileSync(join(root, manifest), "utf8"))["min-version"], ghAwVersion, manifest);
  }

  for (const name of ["cao-validate.yml", "copilot-setup-steps.yml", "workflow-contracts.yml"]) {
    const source = workflow(name);
    assert.match(source, /uses: \.\/\.github\/actions\/setup-gh-aw/);
  }
  assert.doesNotMatch(workflow("release.lock.yml"), /uses: \.\/\.github\/actions\/setup-gh-aw/);
  const setupAction = readFileSync(join(root, ".github", "actions", "setup-gh-aw", "action.yml"), "utf8");
  assert.match(setupAction, /control\.mjs compiler-version \.github\/workflows\/cao\.json/);
  assert.match(setupAction, new RegExp(`setup-cli@[0-9a-f]{40} # ${escapedGhAwVersion}`));
  assert.match(setupAction, /version: \$\{\{ steps\.compiler\.outputs\.version \}\}/);
  assert.match(
    JSON.parse(readFileSync(join(root, "package.json"), "utf8")).scripts["install:gh-aw"],
    /control\.mjs compiler-version \.github\/workflows\/cao\.json/,
  );
});

test("CAO validation preserves policy evidence and compiler failures without legacy publication", () => {
  const validation = parse(workflow("cao-validate.yml")).jobs.validate;
  const run = validation.steps.find((step) => step.id === "validation");
  assert.match(run.run, /control\.mjs validate-policy \.github\/workflows\/cao\.json/);
  assert.match(run.run, /gh aw compile --strict --no-emit/);
  assert.match(run.run, /exit "\$status"/);
  const report = validation.steps.find((step) => step.name === "Upload validation report");
  assert.equal(report.with.name, "cao-validation");
  assert.equal(report.with["if-no-files-found"], "error");
  assert.equal(report.with.path, "${{ runner.temp }}/cao-validation.json");
  const result = validation.steps.find((step) => step.name === "Preserve validation result");
  assert.equal(result.env.EXIT_CODE, "${{ steps.validation.outputs.exit-code }}");
  assert.match(result.run, /exit "\$\{EXIT_CODE:-2\}"/);
  assert.deepEqual(validation.permissions, { contents: "read", actions: "read" });
});

test("CAO validation reports exhausted API capacity and gates validation on availability", () => {
  const validationWorkflow = workflow("cao-validate.yml");

  assert.match(validationWorkflow, /gh api rate_limit --jq '\.resources\.core\.remaining'/);
  const validation = parse(validationWorkflow).jobs.validate;
  assert.equal(validation.steps.find((step) => step.id === "validation").if,
    "steps.rate_limit.outputs.available == 'true'");
  assert.match(validationWorkflow, /Skipping CAO validation because the GitHub API core rate limit is exhausted/);
  assert.match(validationWorkflow, /GitHub API returned an invalid core rate limit/);
  assert.doesNotMatch(validationWorkflow, /github\.rest\.issues|activity\/cao\.mjs/);
});

test("catalog campaigns declare their current experimental maturity", () => {
  const privateManifests = new Set([
    "uk-ai-advisory/aw.yml",
    "eu-cra-compliance/aw.yml",
    "self-care/aw.yml",
    "software-development-practices/aw.yml",
  ]);
  for (const manifest of campaignManifests) {
    const metadata = parse(readFileSync(join(root, manifest), "utf8"));
    assert.equal(metadata.private ?? false, privateManifests.has(manifest), manifest);
    assert.equal(metadata.experimental, true, manifest);
  }
});

test("optimization package includes its README", () => {
  const manifest = parse(readFileSync(join(root, "optimization", "aw.yml"), "utf8"));

  assert.ok(manifest.includes.includes("README.md"));
});

test("operational packages own their workflows without reinstalling the control plane", () => {
  const control = workflow("shared/control.md");
  const policy = JSON.parse(
    readFileSync(join(root, ".github", "workflows", "cao.json"), "utf8"),
  );
  const policyCampaigns = policy["control-plane"].campaigns;
  const declaredOperationWorkflows = Object.keys(policyCampaigns).flatMap((campaignName) => {
    const descriptorPath = join(root, campaignName, "cao.json");
    if (!existsSync(descriptorPath)) {
      return [];
    }
    const descriptor = JSON.parse(readFileSync(descriptorPath, "utf8"));
    const manifest = parse(readFileSync(join(root, campaignName, "aw.yml"), "utf8"));
    assert.equal(
      manifest.includes.includes("../aw.yml"),
      false,
      `${campaignName} must be installed through cao add without importing the root catalog package`,
    );
    const declaredWorkflowIds = [descriptor.orchestrator, ...Object.values(descriptor.workers), ...(descriptor["standalone-workflows"] ?? [])].sort();
    const declaredWorkflowPaths = declaredWorkflowIds
      .map((workflowId) => `.github/workflows/${workflowId}.md`)
      .sort();
    const includedWorkflowPaths = manifest.includes
      .filter((include) => typeof include === "string")
      .filter((include) => include.startsWith(".github/workflows/"))
      .filter((include) => include.endsWith(".md"))
      .sort();

    assert.equal(descriptor.campaign, campaignName, descriptorPath);
    if (!manifest.private) {
      assert.deepEqual(
        includedWorkflowPaths,
        declaredWorkflowPaths,
        `${campaignName} public campaign manifest must include its complete workflow inventory`,
      );
    } else {
      const includedControlledWorkflowPaths = includedWorkflowPaths.filter((includePath) => {
        assert.match(includePath, /^\.github\/workflows\/[^/]+\.md$/, `${campaignName} manifest workflow path`);
        assert.ok(existsSync(join(root, includePath)), `${campaignName} manifest source ${includePath}`);
        const sourceName = includePath.replace(".github/workflows/", "");
        return workflowConfig(sourceName).imports?.some((entry) => entry.uses === "shared/control.md");
      });
      assert.deepEqual(
        includedControlledWorkflowPaths.filter((includePath) => !declaredWorkflowPaths.includes(includePath)),
        [],
        `${campaignName} private campaign manifest must not include undeclared operation workflows`,
      );
    }
    for (const workflow of descriptor["standalone-workflows"] ?? []) {
      const standalone = workflowConfig(`${workflow}.md`).imports.find(entry => entry.uses === "shared/control.md");
      assert.equal(standalone.with.role, "standalone");
      assert.equal(standalone.with.workflow, workflow);
      assert.equal(policy["control-plane"].workflows[workflow]["max-mode"], "review");
    }
    return [descriptor.orchestrator, ...Object.values(descriptor.workers)]
      .map((workflowId) => `.github/workflows/${workflowId}.md`);
  }).sort();

  assert.match(control, /dispatch_max:\r?\n\s+type: number/);
  assert.match(control, /orchestrator_credits:\r?\n\s+type: number/);
  assert.match(control, /worker_credits_per_target:\r?\n\s+type: number/);
  assert.match(control, /footer-install: "<!-- -->"/);

  const operationWorkflows = readdirSync(workflowsDirectory)
    .filter((name) =>
      name.endsWith(".md")
      && workflowConfig(name).imports?.some((entry) =>
        entry.uses === "shared/control.md"
        && typeof entry.with.campaign === "string"
        && existsSync(join(root, entry.with.campaign, "cao.json"))))
    .sort();
  assert.deepEqual(operationWorkflows.map((name) => `.github/workflows/${name}`), declaredOperationWorkflows);
  assert.match(control, /name: Upload CAO admission artifact/);
  assert.match(control, /name: cao-admission/);
  assert.match(control, /path: \$\{\{ runner\.temp \}\}\/cao\/admission\.json/);
  assert.ok(existsSync(join(root, ".github", "workflows", "shared", "actions-log.mjs")));
  assert.match(
    readFileSync(join(root, "scripts", "build-cao-runtime.mjs"), "utf8"),
    /runtimeResources = \[[\s\S]*?"dashboard"/,
  );
});

test("campaign manifests exclude repository-only tests", () => {
  for (const relativePath of campaignManifests) {
    const manifest = readFileSync(join(root, relativePath), "utf8");
    assert.doesNotMatch(manifest, /(?:review-smoke|enterprise-canary|enterprise-stress|tests\/e2e|\.github\/aw\/e2e)/, relativePath);
  }
});

test("dashboard runtime and root campaign include every local JavaScript dependency", () => {
  const rootResources = parse(readFileSync(join(root, "aw.yml"), "utf8")).resources
    .map(({ source }) => source)
    .filter((source) => /\.(?:c|m)?js$/.test(source));
  const runtimeResources = JSON.parse(readFileSync(join(root, "runtime/package.json"), "utf8")).files
    .filter((source) => /\.(?:c|m)?js$/.test(source));
  const bundled = new Set([
    ...JavaScriptFiles(join(root, "dashboard")),
    ...[...rootResources, ...runtimeResources].map((source) => realpathSync(join(root, source))),
  ]);

  const pending = [...bundled];
  const visited = new Set();
  while (pending.length > 0) {
    const source = pending.pop();
    if (visited.has(source)) continue;
    visited.add(source);

    const contents = readFileSync(source, "utf8");
    for (const dependency of localJavaScriptDependencies(contents)) {
      const resolved = realpathSync(join(source, "..", dependency));
      assert.ok(bundled.has(resolved), `${source} depends on unbundled JavaScript resource ${resolved}`);
      pending.push(resolved);
    }
  }
});

test("focused campaign manifests do not cross-own campaign files", () => {
  const manifestPaths = readdirSync(root)
    .map((name) => join(name, "aw.yml"))
    .filter((relativePath) => relativePath !== "aw.yml" && existsSync(join(root, relativePath)))
    .sort();
  const destinations = new Map();

  for (const relativePath of manifestPaths) {
    const campaignName = relativePath.split("/")[0];
    const manifest = parse(readFileSync(join(root, relativePath), "utf8"));
    const files = [
      ...(manifest.includes ?? []).filter((entry) => entry !== "../aw.yml").map((entry) => typeof entry === "string" ? {
        source: entry,
        destination: entry.startsWith(".github/workflows/") ? entry : `${campaignName}/${entry}`,
      } : entry),
      ...(manifest.resources ?? []),
    ];

    for (const file of files) {
      const owners = destinations.get(file.destination) ?? [];
      owners.push(`${campaignName}:${file.source}`);
      destinations.set(file.destination, owners);
    }
  }

  const duplicateOwners = [...destinations.entries()]
    .filter(([, owners]) => owners.length > 1)
    .map(([destination, owners]) => `${destination} <= ${owners.join(", ")}`)
    .sort();
  assert.deepEqual(duplicateOwners, [], "campaign manifests must not declare the same destination from multiple campaigns");
});

test("operational campaigns install declarations matching their workflow identities", () => {
  const campaignNames = campaignManifests
    .filter((manifest) => manifest !== "aw.yml")
    .map((manifest) => manifest.split("/")[0])
    .filter((name) => existsSync(join(root, name, "cao.json")));

  for (const campaignName of campaignNames) {
    const declaration = JSON.parse(readFileSync(join(root, campaignName, "cao.json"), "utf8"));
    const manifest = parse(readFileSync(join(root, campaignName, "aw.yml"), "utf8"));
    assert.equal(declaration.campaign, campaignName);
    assert.equal(manifest.resources, undefined, campaignName);
    assert.ok(existsSync(join(root, campaignName, "cao.json")), campaignName);

    const orchestrator = workflow(`${declaration.orchestrator}.md`);
    assert.match(orchestrator, new RegExp(`campaign: ${campaignName}\\r?\\n\\s+role: orchestrator`), campaignName);
    for (const [worker, workflowName] of Object.entries(declaration.workers)) {
      const source = workflow(`${workflowName}.md`);
      assert.match(
        source,
        new RegExp(`campaign: ${campaignName}\\r?\\n\\s+role: worker\\r?\\n\\s+worker: ${worker}`),
        `${campaignName}/${worker}`,
      );
    }
  }
});

test("root campaign keeps GitHub App setup opt-in", () => {
  const rootManifest = parse(readFileSync(join(root, "aw.yml"), "utf8"));

  assert.equal(rootManifest.config, undefined);
});

test("root campaign provides default control-repository agent context", () => {
  const rootManifestSource = readFileSync(join(root, "aw.yml"), "utf8");
  const rootManifest = parse(rootManifestSource);
  const agents = readFileSync(join(root, "AGENTS.md"), "utf8");
  const setupSkill = caoTaskGuide("setup");
  const caoSkill = readFileSync(join(root, "skills", "central-agentic-ops", "SKILL.md"), "utf8");

  assert.doesNotMatch(rootManifestSource, /source: AGENTS\.md|default-AGENTS\.md/);
  assert.equal(rootManifest.resources.length, 8);
  assert.equal(rootManifest.resources.some(({ destination }) => destination.startsWith(".github/skills/")), false);
  assert.deepEqual(rootManifest.skills, [
    "skills/agentic-workflows",
    "skills/central-agentic-ops",
  ]);
  assert.deepEqual(rootManifest.agents, [".github/agents/agentic-workflows.md"]);
  assert.match(caoSkill, /^---\r?\nname: central-agentic-ops\r?\n/);
  assert.deepEqual(
    readdirSync(join(root, "skills"), { withFileTypes: true })
      .filter((entry) => entry.isDirectory())
      .map((entry) => entry.name)
      .sort(),
    rootManifest.skills
      .filter((skill) => skill.startsWith("skills/"))
      .map((skill) => skill.slice("skills/".length))
      .sort(),
  );
  for (const file of [...MarkdownFiles(join(root, "skills")), ...MarkdownFiles(join(root, ".github", "cao", "instructions"))]) {
    const source = readFileSync(file, "utf8");
    for (const match of source.matchAll(/\]\((?!https?:|mailto:|#)([^)#]+)(?:#[^)]+)?\)/g)) {
      assert.equal(existsSync(join(dirname(file), match[1])), true, `${file} links to missing ${match[1]}`);
    }
  }
  for (const skill of ["agentic-workflows", "central-agentic-ops"]) {
    const portableSkill = join(root, "skills", skill);
    assert.equal(lstatSync(portableSkill).isDirectory(), true);
    assert.match(
      readFileSync(join(portableSkill, "SKILL.md"), "utf8"),
      new RegExp(`^---\\r?\\nname: ${skill}\\r?\\n`),
    );
  }
  assert.match(agents, /Source-managed control repository:[\s\S]*Any repository may run workflows it maintains directly in-tree as a control plane/);
  assert.match(agents, /same repository is also a catalog[\s\S]*supported dogfood topology/);
  assert.match(agents, /Do not infer a role from the repository name or from catalog files alone/);
  assert.match(agents, /Control repository:[\s\S]*explicitly enrolled remote repositories/);
  assert.match(agents, /`review` is the default mode/);
  assert.match(agents, /Never edit them directly; change their Markdown sources and run `gh aw compile`/);
  assert.match(agents, /Treat dashboard IndexedDB as disposable, per-browser derived state/);
  assert.match(agents, /Operational workflows and campaign workers have no browser session and must not query it as a service or authority/);
  assert.match(agents, /inspect IndexedDB through the canonical storage and query APIs under `dashboard\/site\/src\/data\/` or through Playwright/);
  assert.match(agents, /authoritative input, adapter, normalization, canonical query, and view-payload stages/);
  assert.match(setupSkill, /Preserve root `AGENTS\.md`/);
});


test("root campaign resolves the single CAO bootstrap runtime", () => {
  const rootManifest = readFileSync(join(root, "aw.yml"), "utf8");
  const controlPlaneManifest = parse(rootManifest);
  const setupSkill = caoTaskGuide("setup");
  const quickstart = readFileSync(join(root, "docs", "setup-reference.md"), "utf8");
  const operations = readFileSync(join(root, "docs", "operations.md"), "utf8");
  const authentication = readFileSync(join(root, "docs", "authentication.md"), "utf8");
  const admission = readFileSync(join(root, "docs", "admission.md"), "utf8");
  const control = readFileSync(join(root, ".github", "workflows", "shared", "control.md"), "utf8");
  const updateSection = operations.match(/## Update CAO[\s\S]*?(?=\n## |\n### Catalog Release Revocation)/)?.[0] ?? "";
  const policy = JSON.parse(execFileSync(process.execPath, [
    join(root, ".github", "workflows", "shared", "control.mjs"),
    "resolve-policy",
    join(root, ".github", "workflows", "cao.json"),
  ], {
    encoding: "utf8",
    env: {
      ...process.env,
      CAO_CAMPAIGN: "dependabot",
      CAO_ROLE: "orchestrator",
      GITHUB_REPOSITORY: "githubnext/gh-cao",
    },
  }));

  assert.equal(policy.authorized, true);
  assert.equal(policy.campaign, "dependabot");
  assert.doesNotMatch(rootManifest, /\.github\/aw\/cao\//);
  for (const path of ["control.mjs", "policy.mjs", "authority.mjs", "operations.mjs", "github-apps.mjs"]) {
    assert.deepEqual(
      controlPlaneManifest.resources.find(({ destination }) =>
        destination === `.github/workflows/shared/${path}`),
      {
        source: `.github/workflows/shared/${path}`,
        destination: `.github/workflows/shared/${path}`,
      },
    );
  }
  for (const path of ["cao.schema.json", "github-apps.mjs", "control.mjs", "policy.mjs"]) {
    assert.ok(existsSync(join(root, ".github", "workflows", "shared", path)));
  }
  assert.match(control, /runtime="\$GITHUB_WORKSPACE\/\.cao\/\.github\/workflows\/shared\/control\.mjs"/);
  assert.doesNotMatch(control, /\.cao-runtime|Checkout installed CAO control source|# Source: /);
  assert.doesNotMatch(setupSkill, /cao_checkout|sparse-checkout/);
  assert.match(quickstart, /curl -fsSL https:\/\/raw\.githubusercontent\.com\/githubnext\/gh-cao\/main\/install-gh-cao\.sh \| bash/);
  assert.match(quickstart, /gh extension install githubnext\/gh-cao/);
  assert.match(quickstart, /Native setup prepares missing runtime, policy, and gh-aw/);
  assert.ok(quickstart.indexOf("gh extension install") < quickstart.indexOf("curl -fsSL"));
  assert.match(quickstart, /:::tip\[SAML-token installation failure\]/);
  assert.match(quickstart, /gh cao setup/);
  assert.match(quickstart, /No campaigns or agentic work are installed/);
  assert.match(quickstart, /Commit and push these CAO monitoring changes\? \[y\/N\]/);
  assert.match(quickstart, /deployment pending.*links immediately/);
  assert.match(quickstart, /Declining, blocked, or unattended setup stays local/);
  const campaignWalkthrough = readFileSync(join(root, "docs", "repo-assist-quickstart.md"), "utf8");
  assert.match(campaignWalkthrough, /gh cao add githubnext\/gh-cao\/repo-assist/);
  assert.match(campaignWalkthrough, /gh aw run repo-assist/);
  assert.doesNotMatch(campaignWalkthrough, /--quickstart|node activity\/cao\.mjs quickstart/);
  assert.doesNotMatch(quickstart, /commits\/main|full commit SHA/);
  assert.doesNotMatch(quickstart, /base64 -d|contents\/\.github\/cao/);
  assert.match(updateSection, /gh cao update --major --cool-down 0/);
  assert.match(updateSection, /upgrades `gh-aw` to the minimum version declared by `\.github\/workflows\/cao\.json`/);
  assert.match(updateSection, /resolves published GitHub releases[\s\S]*?updates each installed CAO campaign to its latest compatible release/);
  assert.match(updateSection, /gh cao update main/);
  assert.match(updateSection, /resolves the ref once[\s\S]*?same immutable revision/);
  assert.match(updateSection, /gh cao update latest/);
  assert.match(updateSection, /Do not fetch control files separately or copy them with a script/);
  assert.match(updateSection, /predate the campaign-owned `\.github\/workflows\/shared\/` runtime[\s\S]*?fails closed/);
  assert.doesNotMatch(updateSection, /gh extension (?:install|upgrade)|gh aw add|--create-pull-request/);
  assert.doesNotMatch(updateSection, /base64 -d|contents\/\.github\/cao/);
  const provisioning = readFileSync(join(root, "docs", "control-plane-authentication.md"), "utf8");
  assert.match(authentication, /control-plane-authentication\.md#configure-private-github-apps/);
  assert.match(provisioning, /gh cao setup auth github-app \\\n\s+--repo acme\/central-agentic-ops/);
  assert.doesNotMatch(`${authentication}\n${provisioning}`, /cao-setup|setup-github-apps\.mjs|CAO_REF=/);
  assert.match(admission, /Bash installer installs the explicit CAO root package and creates the consumer-owned policy/i);
});

test("authentication setup guides link shared onboarding and retain profile boundaries", () => {
  for (const [guide, profile] of [
    ["setup-one-organization.md", "github-app"],
    ["setup-multiple-organizations.md", "enterprise-app"],
    ["setup-fine-grained-pat.md", "token"],
  ]) {
    const document = readFileSync(join(root, "docs", guide), "utf8");
    assert.match(document, /setup-reference\.md#step-1---install-cao/, guide);
    assert.match(document, /cao-cli\.md#control-plane-installer/, guide);
    assert.match(document, /\ngh cao setup\n/, guide);
    assert.ok(document.includes(`**\`${profile}\`**`), guide);
    assert.match(document, /exact value of `\$TARGET_REPO`; the control\s+repository stays included/, guide);
    assert.match(document, /require restricted\s+access for non-public evidence/, guide);
    assert.match(document, /credential-only changes after setup/, guide);
    assert.match(document, /gh cao setup auth/, guide);
    assert.match(document, /gh cao doctor/, guide);
    assert.match(document, /setup-reference\.md#step-3---publish-and-open-your-dashboard/, guide);
    assert.match(document, /publication requires separate approval/, guide);
    assert.match(document, /declining or unattended setup\s+leaves files local/, guide);
    assert.match(document, /Publication is not proof that collection or deployment has completed/, guide);
    assert.match(document, /control-plane-authentication\.md#validate-before-activation/, guide);
    assert.doesNotMatch(document, /\bgh cao init\b|node -e/, guide);
  }
});

test("root campaign composes its operational campaigns through manifests", () => {
  const rootManifest = parse(readFileSync(join(root, "aw.yml"), "utf8"));

  assert.deepEqual(rootManifest.includes, [
    ".github/workflows/cao-validate.yml",
  ]);
  assert.ok(!existsSync(join(root, ".github/workflows/aw.yml")));
  assert.ok(!existsSync(join(root, ".github/workflows/shared/aw.yml")));
  assert.ok(!existsSync(join(root, ".github/aw/aw.yml")));
  assert.ok(!existsSync(join(root, "control-plane/aw.yml")));
  assert.deepEqual(rootManifest.resources, [
    {
      source: ".github/workflows/shared/control.mjs",
      destination: ".github/workflows/shared/control.mjs",
    },
    {
      source: ".github/workflows/shared/inventory-credentials.mjs",
      destination: ".github/workflows/shared/inventory-credentials.mjs",
    },
    {
      source: ".github/workflows/shared/policy.mjs",
      destination: ".github/workflows/shared/policy.mjs",
    },
    {
      source: ".github/workflows/shared/authority.mjs",
      destination: ".github/workflows/shared/authority.mjs",
    },
    {
      source: ".github/workflows/shared/operations.mjs",
      destination: ".github/workflows/shared/operations.mjs",
    },
    {
      source: ".github/workflows/shared/github-apps.mjs",
      destination: ".github/workflows/shared/github-apps.mjs",
    },
    {
      source: ".github/aw/instructions.md",
      destination: ".github/aw/instructions.md",
    },
    {
      source: ".github/workflows/shared/value-acquisition.mjs",
      destination: ".github/workflows/shared/value-acquisition.mjs",
    },
  ]);
  const project = JSON.parse(readFileSync(join(root, ".github", "workflows", "aw.json"), "utf8"));
  assert.deepEqual(project.auto_upgrade.options, ["--pre-releases"]);
});

test("compiled workflow locks are not ignored", () => {
  const gitignore = readFileSync(join(root, ".gitignore"), "utf8");
  assert.doesNotMatch(gitignore, /\.lock\.yml/, "compiled workflow locks must not be ignored");

  const workflowIds = readdirSync(workflowsDirectory)
    .filter((name) => name.endsWith(".md"))
    .map((name) => name.replace(/\.md$/, ""));
  for (const workflowId of workflowIds) {
    const lockPath = `.github/workflows/${workflowId}.lock.yml`;
    assert.ok(existsSync(join(root, lockPath)), `${lockPath} must be compiled`);
  }
});

test("Agent customizations preserve deterministic core campaign boundaries", () => {
  const agent = readFileSync(join(root, ".github", "agents", "agentic-workflows.md"), "utf8");
  const agenticWorkflowsSkill = portableSkill("agentic-workflows");
  const campaignSkill = caoTaskGuide("operations");
  const workflowContract = readFileSync(join(root, ".github", "cao", "instructions", "operations", "workflow-contract.md"), "utf8");
  const packageExtensions = readFileSync(join(root, ".github", "cao", "instructions", "operations", "package-extensions.md"), "utf8");
  const repositoryInstructions = readFileSync(join(root, ".github", "cao", "instructions.md"), "utf8");

  assert.match(agent, /installed `agentic-workflows` skill/);
  assert.doesNotMatch(agent, /github\/gh-aw\/(?:blob|raw|tree)\/|raw\.githubusercontent\.com\/github\/gh-aw/);
  assert.match(agenticWorkflowsSkill, /\.github\/aw\/instructions\.md/);
  assert.match(
    agenticWorkflowsSkill,
    /https:\/\/github\.com\/github\/gh-aw\/blob\/main\/\.github\/skills\/agentic-workflows\/SKILL\.md/,
  );
  assert.match(agenticWorkflowsSkill, /Do not copy or reconstruct its\s+routing table locally/);
  assert.match(agenticWorkflowsSkill, /policy-pinned `gh aw` version/);
  assert.doesNotMatch(agenticWorkflowsSkill, /github\/gh-aw@v\d|github\/gh-aw\/blob\/v\d/);
  assert.match(agenticWorkflowsSkill, /## Deterministic boundary/);
  assert.match(campaignSkill, /installed `agentic-workflows` skill/);
  assert.match(campaignSkill, /## Deterministic Add-on Exception/);
  assert.match(campaignSkill, /github\/gh-aw\/blob\/v0\.91\.5\/\.github\/aw\/create-agentic-workflow\.md/);
  assert.match(campaignSkill, /Workflow creation is an agent workflow/);
  assert.match(campaignSkill, /github\/gh-aw\/blob\/v0\.91\.5\/\.github\/skills\/operational-value-designer\/SKILL\.md/);
  assert.match(campaignSkill, /Adopt a measurable worker and its evaluator together in one commit/);
  assert.doesNotMatch(campaignSkill, /Evaluator design remains a separate post-adoption maintenance task/);
  assert.match(campaignSkill, /explicitly prepared operational snapshot/);
  assert.match(campaignSkill, /shared dashboard runtime/);
  assert.match(campaignSkill, /complete workflow `name` at 32 characters or fewer/);
  assert.match(campaignSkill, /omitting redundant role words/);
  assert.match(campaignSkill, /Pass every workflow `read` permission to the `shared\/control\.md` import/);
  assert.match(campaignSkill, /checkout authentication alone is not sufficient/);
  assert.match(campaignSkill, /Do not add workflow-local read App\/PAT selection/);
  assert.match(workflowContract, /control\s+repository's selected authentication profile/);
  assert.match(workflowContract, /do not add a workflow-local alternative, mix\s+profiles, or fall through from an explicitly selected profile/);
  assert.match(workflowContract, /Follow the control\s+repository's selected engine and inference\/billing\s+profile/);
  assert.match(workflowContract, /apply the same profile consistently to the campaign workflows/);
  assert.match(packageExtensions, /Follow the control\s+repository's selected engine and inference\/billing profile/);
  assert.match(packageExtensions, /A different supported gh-aw engine\/provider is valid when explicitly/);
  assert.match(packageExtensions, /Never infer\s+or mix provider\/billing profiles from available secrets/);
  assert.match(repositoryInstructions, /Do not reinstall the retired component workflows or their manifests/);
  assert.match(repositoryInstructions, /Do not discover legacy dashboard bundles or treat Pages as operational evidence/);
  assert.match(repositoryInstructions, /Keep data collection and cache publication out of operational campaigns and dashboard build jobs/);
  assert.match(repositoryInstructions, /follow `\.github\/cao\/instructions\/operations\/create-campaign\.md`/);
  assert.match(repositoryInstructions, /apply `\.github\/cao\/instructions\/operations\/create-campaign\.md`/);
  assert.match(repositoryInstructions, /required `\.github\/workflows\/shared\/control\.md` imports/);
  assert.doesNotMatch(repositoryInstructions, /operational-value-designer\/SKILL\.md/);
});

test("campaign creation guidance defines optional package problem clustering", () => {
  const campaignSkill = caoTaskGuide("operations");

  assert.match(campaignSkill, /<campaign-slug>\/problem-clustering\.mjs/);
  assert.match(campaignSkill, /Emit a JSONL sequence: zero or more newline-delimited JSON objects/);
  assert.match(campaignSkill, /an actionable `fixPrompt` that an agent can follow/);
  assert.match(campaignSkill, /do not add campaign-specific clustering steps to the Activity workflow/);
  assert.match(campaignSkill, /fault-isolated, timed, cancelable subprocess/);
});

test("campaign creation guidance gives dispatchers campaign-scoped repo-memory", () => {
  const campaignSkill = caoTaskGuide("operations");

  assert.match(campaignSkill, /repo-memory:\n  branch-name: "memory\/<campaign-slug>"/);
  assert.match(campaignSkill, /orchestrator prompt must read and use `\$GH_AW_MEMORY_DIR` before selecting dispatches/);
  assert.match(campaignSkill, /Encourage workers to use the same campaign memory branch/);
  assert.match(campaignSkill, /never as policy, target authority, credential storage/);
});

test("README routes zero-to-CAO requests to the setup guide", () => {
  const readme = readFileSync(join(root, "README.md"), "utf8");
  const setupSkillPath = join(root, ".github", "cao", "instructions", "setup.md");
  const setupSkill = readFileSync(setupSkillPath, "utf8");
  const setupQuickstart = readFileSync(join(root, "docs", "setup-reference.md"), "utf8");
  const setupReferences = Object.fromEntries([
    "authentication",
    "implementation-details",
    "non-interactive",
    "public-control-repositories",
    "topology",
  ].map((name) => [
    name,
    readFileSync(join(root, ".github", "cao", "instructions", "setup", `${name}.md`), "utf8"),
  ]));
  const addCampaignSkillPath = join(root, ".github", "cao", "instructions", "operations", "add-campaign.md");
  const readmeEntry = "skills/central-agentic-ops/SKILL.md";

  assert.ok(readme.split("\n").slice(0, 20).some((line) => line.includes(readmeEntry)));
  assert.ok(existsSync(setupSkillPath));
  assert.ok(existsSync(addCampaignSkillPath));
  assert.match(setupSkill, /^# Set Up Central Agentic Ops/);
  assert.match(setupSkill, /control-plane\.campaigns.*empty object/);
  assert.match(setupSkill, /No operation enrollment,\s+live rollout or dispatch/);
  assert.match(setupSkill, /Install, enroll, enable, and execute no agentic operation during setup/);
  assert.match(setupSkill, /Capability\s+is not consent/);
  assert.match(setupSkill, /Ask before repository creation or reuse, runtime installation, credential\s+configuration, commit, or push/);
  assert.match(setupSkill, /credential reach never widens policy/);
  assert.match(setupSkill, /rollout authority only in `\.github\/workflows\/cao\.json`/);
  assert.match(setupSkill, /Never edit generated `\.lock\.yml` files directly/);
  assert.match(setupSkill, /Preserve root `AGENTS\.md`/);
  assert.match(setupSkill, /\]\(setup\/topology\.md\)/);
  assert.match(setupSkill, /\]\(setup\/authentication\.md\)/);
  assert.match(setupSkill, /\]\(setup\/non-interactive\.md\)/);
  assert.match(setupSkill, /\]\(setup\/public-control-repositories\.md\)/);
  assert.match(setupSkill, /\]\(setup\/implementation-details\.md\)/);
  assert.match(setupSkill, /Preferred human flow/i);
  assert.match(setupSkill, /setup guide/);
  assert.match(setupSkill, /gh cao setup/);
  assert.match(setupSkill, /offers authentication choices\s+based on that scope/i);
  assert.match(setupSkill, /setup fails after approved mutations[\s\S]*credential configuration metadata/);
  assert.match(setupQuickstart, /Choose \*\*Authentication\*\* only if prompted/);
  assert.match(setupQuickstart, /Confirmed public targets[\s\S]*automatically use `public-only`[\s\S]*even when the control repository is private/);
  assert.match(setupQuickstart, /Private\/internal remote targets require credentials;[\s\S]*authentication\.md#choose-cross-repository-authentication/);
  assert.doesNotMatch(setupSkill, /workflow-token/);
  assert.match(setupSkill, /raw\.githubusercontent\.com\/githubnext\/gh-cao\/main\/install-gh-cao\.sh/);
  assert.match(setupSkill, /runtime\/policy without `init`/);
  assert.match(setupSkill, /Node\.js 24\+/);
  assert.match(setupSkill, /separate default-No prompt can publish reviewed CAO files/);
  assert.match(setupSkill, /declining\/CI stays\s+local/);
  assert.match(setupSkill, /Push links to the Actions run/);
  assert.match(setupSkill, /gh extension install githubnext\/gh-cao/);
  assert.ok(setupSkill.indexOf("gh extension install") < setupSkill.indexOf("curl -fsSL"));
  assert.match(setupReferences["implementation-details"], /primary operator path is `gh extension install githubnext\/gh-cao`/);
  assert.doesNotMatch(setupSkill, /gh release view|cao_release=|cao-ref|cao-release/);
  assert.doesNotMatch(setupSkill, /commits\/main|githubnext\/gh-cao@main|full commit SHA/);
  assert.doesNotMatch(setupSkill, /cao_checkout|sparse-checkout/);
  assert.match(setupSkill, /gh aw doctor --repo OWNER\/CONTROL_REPOSITORY --dir \./);
  assert.doesNotMatch(setupSkill, /\.\/cao\.sh add|gh aw run|safe_output_mode=review/);

  assert.match(setupReferences.authentication, /`github-app`/);
  assert.match(setupReferences.authentication, /`enterprise-app`/);
  assert.match(setupReferences.authentication, /Never use a classic PAT/);
  assert.match(setupReferences.authentication, /multi-owner scope requires GitHub Apps/);
  assert.match(setupReferences.authentication, /for the control repository's owner only/);
  assert.match(setupReferences.authentication, /independent control planes only when no approved profile can cover the full\s+scope/);
  assert.match(setupReferences["implementation-details"], /second runtime copy/);
  assert.match(setupReferences["implementation-details"], /campaign-owned/);
  assert.match(setupReferences["implementation-details"], /\.github\/cao\/<campaign-slug>\.md/);
  assert.match(setupReferences["non-interactive"], /gh cao setup auth/);
  assert.match(setupReferences["non-interactive"], /--read-client-id READ_APP_CLIENT_ID --write-client-id WRITE_APP_CLIENT_ID/);
  assert.match(setupReferences["non-interactive"], /rerun only the selected command without `--dry-run`/);
  assert.match(setupReferences["non-interactive"], /Configure Pages.*GitHub Actions/);
  assert.doesNotMatch(setupReferences["non-interactive"], /\.\/cao\.sh setup-auth --help/);
  assert.match(setupReferences["public-control-repositories"], /Fail closed/);
  assert.match(setupReferences.topology, /source-managed control repository/);
});

test("README routes CAO failures to the diagnostics guide", () => {
  const readme = readFileSync(join(root, "README.md"), "utf8");
  const skill = caoTaskGuide("diagnostics");
  const router = readFileSync(join(root, "skills", "central-agentic-ops", "SKILL.md"), "utf8");

  const readmeHead = readme.split("\n").slice(0, 20).join("\n");
  assert.match(readmeHead, /skills\/central-agentic-ops\/SKILL\.md[\s\S]*debug CAO/);
  assert.match(router, /Diagnose a failed run[^\n]*`\.github\/cao\/instructions\/diagnostics\.md`/);
  assert.match(skill, /^# Debug Central Agentic Ops/);
  assert.match(skill, /resolvedCommit/);
  assert.match(skill, /GITHUB_WORKFLOW_SHA/);
  assert.match(skill, /Redaction statement/);
  assert.match(skill, /first broken boundary/);
});
