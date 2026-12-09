#!/usr/bin/env node
// Generates the hand-arranged LikeC4 snapshot for the responsibility-oriented
// `index` overview. It takes the auto-layouted view (labels, styles, links, hash)
// and replaces only its geometry with the declared grid and orthogonal routes.
//
//   node scripts/architecture-layout.mjs          write architecture/layouts/index.likec4.snap
//   node scripts/architecture-layout.mjs --check  fail when the snapshot is stale
import { readFile, writeFile, mkdir } from 'node:fs/promises'
import { dirname, join } from 'node:path'
import { fileURLToPath } from 'node:url'
import { LikeC4 } from 'likec4'

const root = join(dirname(fileURLToPath(import.meta.url)), '..')
const project = join(root, 'architecture')
const snapshotPath = join(project, 'layouts', 'index.likec4.snap')

// The operator sits above the control plane; execution is to its right.
// Evidence is a side channel, and safe-output destinations sit below control.
const C = 1000
const R = 1650
const ROW = [150, 450, 750, 1050, 1250]
const centres = {
  operator: [C, ROW[0]],
  ghCao: [C - 450, ROW[1]],
  control: [C, ROW[2]],
  ghaw: [R, ROW[2]],
  dashboard: [R, ROW[0]],
  reviewRepo: [C - 250, ROW[4]],
  targetRepo: [C + 250, ROW[4]]
}

// Orthogonal edge routes. A node step is [id, side, offset]; [x, null] and [null, y]
// are waypoints. Unaligned node steps get one elbow. `label` is [segment, side].
const routes = {
  'operator->ghCao': { path: [['operator', 'left', 0], ['ghCao', 'top', 0]], label: [1, 'left'] },
  'operator->control': { path: [['operator', 'bottom', 0], ['control', 'top', 0]], label: [0, 'right'] },
  'control->ghaw': { path: [['control', 'right', 0], ['ghaw', 'left', 0]], label: [0, 'above'] },
  'operator->dashboard': { path: [['operator', 'right', 0], ['dashboard', 'left', 0]], label: [0, 'above'] },
  'ghaw->dashboard': { path: [['ghaw', 'top', 0], ['dashboard', 'bottom', 0]], label: [0, 'right'] },
  'control->reviewRepo': { path: [['control', 'bottom', 0], [null, ROW[4] - 180], [C - 250, null], ['reviewRepo', 'top', 0]], label: [1, 'above'] },
  'control->targetRepo': { path: [['control', 'bottom', 0], [null, ROW[4] - 180], [C + 250, null], ['targetRepo', 'top', 0]], label: [1, 'above'] }
}

const GROUP_PAD = 40
const GROUP_TOP = 82
const CORNER = 24
// architecture/styles.css renders edge labels at 20px instead of LikeC4's 14px.
const LABEL_SCALE = 20 / 14

function anchor(box, side, offset) {
  if (offset !== 0) throw new Error('overview arrows must attach to side midpoints')
  const cx = box.x + box.width / 2
  const cy = box.y + box.height / 2
  switch (side) {
    case 'top': return [cx + offset, box.y]
    case 'bottom': return [cx + offset, box.y + box.height]
    case 'left': return [box.x, cy + offset]
    case 'right': return [box.x + box.width, cy + offset]
    default: throw new Error(`unknown side ${side}`)
  }
}

// Resolve waypoints: [x, null] keeps the previous y, [null, y] keeps the previous x,
// and an unaligned node anchor gets one elbow so every segment stays orthogonal.
function resolve(path, boxes) {
  const pts = []
  for (const step of path) {
    const prev = pts.at(-1)
    if (typeof step[0] !== 'string') {
      pts.push([step[0] ?? prev[0], step[1] ?? prev[1]])
      continue
    }
    const [id, side, offset] = step
    const box = boxes.get(id)
    if (!box) throw new Error(`route references unknown node ${id}`)
    const p = anchor(box, side, offset)
    if (prev && prev[0] !== p[0] && prev[1] !== p[1]) {
      pts.push(side === 'left' || side === 'right' ? [prev[0], p[1]] : [p[0], prev[1]])
    }
    pts.push(p)
  }
  return pts.map(p => [Math.round(p[0]), Math.round(p[1])])
}

// Cubic Bezier points for an orthogonal polyline with rounded corners.
function bezier(pts) {
  const out = [pts[0]]
  const lerp = (a, b, t) => [a[0] + (b[0] - a[0]) * t, a[1] + (b[1] - a[1]) * t]
  const line = (a, b) => out.push(lerp(a, b, 1 / 3), lerp(a, b, 2 / 3), b)
  let cursor = pts[0]
  for (let i = 1; i < pts.length - 1; i++) {
    const [p, c, n] = [pts[i - 1], pts[i], pts[i + 1]]
    const r = Math.min(CORNER, Math.hypot(c[0] - p[0], c[1] - p[1]) / 2, Math.hypot(n[0] - c[0], n[1] - c[1]) / 2)
    const before = lerp(c, p, r / Math.hypot(c[0] - p[0], c[1] - p[1]))
    const after = lerp(c, n, r / Math.hypot(n[0] - c[0], n[1] - c[1]))
    line(cursor, before)
    out.push(lerp(before, c, 0.55), lerp(after, c, 0.55), after)
    cursor = after
  }
  line(cursor, pts.at(-1))
  return out.map(p => [Math.round(p[0]), Math.round(p[1])])
}

function labelBox(pts, [segment, side], size) {
  const a = pts[segment]
  const b = pts[segment + 1]
  const mx = (a[0] + b[0]) / 2
  const my = (a[1] + b[1]) / 2
  const gap = 8
  const width = Math.round(size.width * LABEL_SCALE)
  const height = Math.round(size.height * LABEL_SCALE)
  const at = {
    above: [mx - width / 2, my - height - gap],
    below: [mx - width / 2, my + gap],
    left: [mx - width - gap, my - height / 2],
    right: [mx + gap, my - height / 2],
    centre: [mx - width / 2, my - height / 2]
  }[side]
  return { x: Math.round(at[0]), y: Math.round(at[1]), width, height }
}

export async function buildIndexSnapshot(projectDir = project) {
  const likec4 = await LikeC4.fromWorkspace(projectDir, { manualLayouts: false, logger: false })
  const model = await likec4.layoutedModel()
  const view = structuredClone(model.view('index').$view)
  await likec4.dispose?.()

  // Uniform, even-sized boxes keep the grid symmetric and arrow midpoints exact.
  const leaves = view.nodes.filter(node => node.children.length === 0)
  const width = Math.ceil(Math.max(...leaves.map(n => n.width)) / 2) * 2
  const height = Math.ceil(Math.max(...leaves.map(n => n.height)) / 2) * 2 + 24
  const boxes = new Map()
  for (const node of leaves) {
    const centre = centres[node.id]
    if (!centre) throw new Error(`index layout has no position for node ${node.id}; add it to scripts/architecture-layout.mjs`)
    node.width = width
    node.height = height
    node.x = Math.round(centre[0] - node.width / 2)
    node.y = Math.round(centre[1] - node.height / 2)
    node.labelBBox = { ...node.labelBBox }
    boxes.set(node.id, node)
  }
  for (const node of view.nodes) {
    if (node.children.length === 0) continue
    const kids = node.children.map(id => boxes.get(id))
    const x1 = Math.min(...kids.map(k => k.x)) - GROUP_PAD
    const y1 = Math.min(...kids.map(k => k.y)) - GROUP_TOP
    const x2 = Math.max(...kids.map(k => k.x + k.width)) + GROUP_PAD
    const y2 = Math.max(...kids.map(k => k.y + k.height)) + GROUP_PAD
    Object.assign(node, { x: x1, y: y1, width: x2 - x1, height: y2 - y1 })
    node.labelBBox = { ...node.labelBBox, x: x1 + 16, y: y1 + 12 }
  }

  const used = new Set()
  for (const edge of view.edges) {
    const key = `${edge.source}->${edge.target}`
    const route = routes[key]
    if (!route) throw new Error(`index layout has no route for edge ${key}; add it to scripts/architecture-layout.mjs`)
    used.add(key)
    const pts = resolve(route.path, boxes)
    // LikeC4 derives relation IDs from absolute file URIs and restores them from the live view.
    edge.relations = []
    edge.points = bezier(pts)
    edge.controlPoints = null
    if (edge.labelBBox) edge.labelBBox = labelBox(pts, route.label, edge.labelBBox)
  }
  const stale = Object.keys(routes).filter(k => !used.has(k))
  if (stale.length > 0) throw new Error(`index layout routes no longer in the view: ${stale.join(', ')}`)

  const rects = [
    ...view.nodes,
    ...view.edges.flatMap(e => [...e.points.map(([x, y]) => ({ x, y, width: 0, height: 0 })), ...(e.labelBBox ? [e.labelBBox] : [])])
  ]
  const minX = Math.min(...rects.map(r => r.x))
  const minY = Math.min(...rects.map(r => r.y))
  const maxX = Math.max(...rects.map(r => r.x + r.width))
  const maxY = Math.max(...rects.map(r => r.y + r.height))
  view.bounds = { x: minX, y: minY, width: maxX - minX, height: maxY - minY }
  view._layout = 'manual'
  return `${JSON.stringify(view, null, 2)}\n`
}

if (import.meta.url === `file://${process.argv[1]}`) {
  const next = await buildIndexSnapshot()
  if (process.argv.includes('--check')) {
    const current = await readFile(snapshotPath, 'utf8').catch(() => '')
    if (current !== next) {
      console.error('architecture/layouts/index.likec4.snap is stale; run npm run architecture:layout')
      process.exit(1)
    }
    console.log('index layout snapshot is current')
  } else {
    await mkdir(dirname(snapshotPath), { recursive: true })
    await writeFile(snapshotPath, next)
    console.log(`wrote ${snapshotPath}`)
  }
}
