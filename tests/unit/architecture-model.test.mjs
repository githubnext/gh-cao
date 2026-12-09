import assert from "node:assert/strict";
import { cpSync, existsSync, mkdtempSync, readdirSync, readFileSync, rmSync, statSync } from "node:fs";
import { tmpdir } from "node:os";
import path from "node:path";
import test from "node:test";
import { fileURLToPath } from "node:url";
import { buildIndexSnapshot } from "../../scripts/architecture-layout.mjs";

const root = path.resolve(path.dirname(fileURLToPath(import.meta.url)), "../..");
const modelDir = path.join(root, "architecture");
const linkPattern = /\blink\s+https:\/\/github\.com\/githubnext\/gh-cao\/(blob|tree)\/main\/([^\s"'#)]+)/g;

function modelLinks() {
  const links = [];
  for (const file of readdirSync(modelDir).filter((name) => name.endsWith(".c4"))) {
    const source = readFileSync(path.join(modelDir, file), "utf8");
    for (const [, kind, target] of source.matchAll(linkPattern)) {
      links.push({ file, kind, target });
    }
  }
  return links;
}

test("architecture model links resolve to paths in the checkout", () => {
  const links = modelLinks();
  assert.ok(links.length > 0, "expected repository links in architecture/*.c4");
  const broken = links.filter(({ kind, target }) => {
    const resolved = path.join(root, decodeURIComponent(target));
    if (!existsSync(resolved)) return true;
    return kind === "tree" ? !statSync(resolved).isDirectory() : !statSync(resolved).isFile();
  });
  assert.deepEqual(broken, []);
});

test("architecture model uses only canonical repository links", () => {
  for (const file of readdirSync(modelDir).filter((name) => name.endsWith(".c4"))) {
    const source = readFileSync(path.join(modelDir, file), "utf8");
    for (const [, url] of source.matchAll(/\blink\s+(\S+)/g)) {
      assert.match(url, /^https:\/\/github\.com\/githubnext\/gh-cao\/(blob|tree)\/main\//, `${file}: ${url}`);
    }
  }
});

function headingAnchors(file) {
  const anchors = new Set();
  const seen = new Map();
  let fenced = false;
  for (const line of readFileSync(path.join(root, file), "utf8").split("\n")) {
    if (/^\s*(```|~~~)/.test(line)) fenced = !fenced;
    const heading = !fenced && /^#{1,6}\s+(.+?)\s*#*\s*$/.exec(line);
    if (!heading) continue;
    const slug = heading[1].replace(/`/g, "").toLowerCase().replace(/[^\p{L}\p{N}\s_-]/gu, "").replace(/\s/g, "-");
    const count = seen.get(slug) ?? 0;
    seen.set(slug, count + 1);
    anchors.add(count ? `${slug}-${count}` : slug);
  }
  return anchors;
}

test("architecture model section links resolve to headings in the checkout", () => {
  const broken = [];
  for (const file of readdirSync(modelDir).filter((name) => name.endsWith(".c4"))) {
    const source = readFileSync(path.join(modelDir, file), "utf8");
    for (const [, target, anchor] of source.matchAll(/\blink\s+https:\/\/github\.com\/githubnext\/gh-cao\/blob\/main\/([^\s"'#]+\.md)#([^\s"')]+)/g)) {
      if (!headingAnchors(target).has(anchor)) broken.push(`${file}: ${target}#${anchor}`);
    }
  }
  assert.deepEqual(broken, []);
});

test("core and extension systems link their governing ARCHITECTURE.md section", async () => {
  const model = await computedModel();
  const missing = [...model.elements()]
    .filter((element) => !element.parent && ["core", "extension"].includes(layerOf(element)[0]))
    .filter((element) => !element.links.some(({ url }) => /\/blob\/main\/ARCHITECTURE\.md#/.test(url)))
    .map((element) => element.id);
  assert.deepEqual(missing, []);
});

const layerTags = ["core", "extension", "tooling", "context"];

async function computedModel() {
  const { LikeC4 } = await import("likec4");
  const workspace = await LikeC4.fromWorkspace(modelDir, { logger: false });
  return workspace.computedModel();
}

function layerOf(element) {
  let top = element;
  while (top.parent) top = top.parent;
  return layerTags.filter((tag) => top.tags.includes(tag));
}

test("every top-level architecture element has exactly one layer tag", async () => {
  const model = await computedModel();
  const invalid = [...model.elements()]
    .filter((element) => !element.parent)
    .map((element) => ({ id: element.id, layers: layerOf(element) }))
    .filter(({ layers }) => layers.length !== 1);
  assert.deepEqual(invalid, []);
  for (const element of model.elements()) {
    if (!element.parent) continue;
    const ownLayers = layerTags.filter((tag) => element.tags.includes(tag));
    assert.deepEqual(ownLayers, [], `${element.id} must inherit its layer from its top-level element`);
  }
});

test("core architecture elements never depend on extensions", async () => {
  const model = await computedModel();
  const violations = [...model.relationships()]
    .filter((relationship) => layerOf(relationship.source)[0] === "core" && layerOf(relationship.target)[0] === "extension")
    .map((relationship) => `${relationship.source.id} -> ${relationship.target.id}`);
  assert.deepEqual(violations, []);
});

test("extension architecture elements declare their separate distribution", async () => {
  const model = await computedModel();
  const missing = [...model.elements()]
    .filter((element) => !element.parent && layerOf(element)[0] === "extension")
    .filter((element) => !element.getMetadata("distribution") || !element.getMetadata("installedBy"))
    .map((element) => element.id);
  assert.deepEqual(missing, []);
});

test("runtime and distribution views separate responsibility from packaging", async () => {
  const { LikeC4 } = await import("likec4");
  const workspace = await LikeC4.fromWorkspace(modelDir, { manualLayouts: false, logger: false });
  const model = await workspace.layoutedModel();
  const viewElements = (id) => new Set(
    model.view(id).$view.nodes.flatMap((node) => [node.id, ...node.children])
  );
  const runtime = viewElements("index");
  const distribution = viewElements("distribution");
  const runtimeEdges = new Set(
    model.view("index").$view.edges.map((edge) => `${edge.source}->${edge.target}`)
  );
  const runtimeEdgeLabels = new Map(
    model.view("index").$view.edges.map((edge) => [`${edge.source}->${edge.target}`, edge.label])
  );
  const distributionEdges = new Set(
    model.view("distribution").$view.edges.map((edge) => `${edge.source}->${edge.target}`)
  );

  for (const id of ["operator", "ghCao", "control", "ghaw", "dashboard", "reviewRepo", "targetRepo"]) {
    assert.ok(runtime.has(id), `runtime overview is missing ${id}`);
  }
  for (const id of ["catalog", "campaigns", "agentPlugin", "gateway"]) {
    assert.ok(!runtime.has(id), `runtime overview must not be a packaging view (${id})`);
    assert.ok(distribution.has(id), `distribution view is missing ${id}`);
  }
  for (const edge of ["catalog->control", "catalog->campaigns", "campaigns->control", "operator->gateway"]) {
    assert.ok(distributionEdges.has(edge), `distribution view is missing ${edge}`);
  }
  assert.ok(runtimeEdges.has("control->ghaw"), "runtime view must show workflow execution");
  assert.ok(!runtimeEdges.has("ghaw->control"), "runtime view must not imply execution is controlled by its runner");
  assert.equal(runtimeEdgeLabels.get("control->reviewRepo"), "review mode (default)");
  assert.equal(runtimeEdgeLabels.get("control->targetRepo"), "authorized live");
  assert.ok(!distributionEdges.has("ghaw->dashboard"), "distribution view must omit runtime evidence flows");
  await workspace.dispose?.();
});

test("overview arrows attach to box-side midpoints and use larger element text", () => {
  const view = JSON.parse(readFileSync(path.join(modelDir, "layouts/index.likec4.snap"), "utf8"));
  const nodes = new Map(view.nodes.map((node) => [node.id, node]));
  const midpoint = (point, node) => {
    const [x, y] = point;
    return (
      (x === Math.round(node.x + node.width / 2) && (y === node.y || y === node.y + node.height)) ||
      (y === Math.round(node.y + node.height / 2) && (x === node.x || x === node.x + node.width))
    );
  };
  for (const edge of view.edges) {
    assert.ok(midpoint(edge.points[0], nodes.get(edge.source)), `${edge.source} source must be centered`);
    assert.ok(midpoint(edge.points.at(-1), nodes.get(edge.target)), `${edge.target} target must be centered`);
  }
  for (const node of view.nodes.filter((node) => node.children.length === 0)) {
    assert.equal(node.style.textSize, "lg", `${node.id} must use larger text`);
  }
});

test("overview layout survives relocation and renders with live relationships", async (t) => {
  const copy = mkdtempSync(path.join(tmpdir(), "cao-map-"));
  t.after(() => rmSync(copy, { recursive: true, force: true }));
  cpSync(modelDir, copy, { recursive: true });
  const snapshot = readFileSync(path.join(copy, "layouts/index.likec4.snap"), "utf8");
  assert.equal(await buildIndexSnapshot(copy), snapshot);

  const { LikeC4 } = await import("likec4");
  const workspace = await LikeC4.fromWorkspace(copy, { logger: false });
  t.after(() => workspace.dispose());
  const { $layouted, $view } = (await workspace.layoutedModel()).view("index");
  assert.equal($layouted._layout, "manual");
  for (const edge of $layouted.edges) {
    const live = $view.edges.find(({ id }) => id === edge.id);
    assert.ok(live?.relations.length, `missing live relationship for ${edge.id}`);
    assert.deepEqual(edge.relations, live.relations);
  }
});

test("architecture view set stays lean and non-overlapping", async () => {
  const model = await computedModel();
  const ids = [...model.views()].map((view) => view.id).sort();
  assert.deepEqual(ids, [
    "cli",
    "controlPlane",
    "dashboardServer",
    "deployment",
    "distribution",
    "evidence",
    "flowDispatch",
    "flowEvidence",
    "flowWorker",
    "index",
    "webhookGateway",
  ]);
});
