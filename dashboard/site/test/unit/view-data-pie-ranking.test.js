import { describe, expect, it } from 'vitest';
import { prepareChartPoints } from '../../src/components/view-data.js';

/** @param {string} x @param {number} y */
const point = (x, y) => ({ key: x, x, y, weight: 1, category: x, color: null, section: null, highlighted: null, link: null, source: { domain: x } });
const points = [point('api-a', 2), point('api-b', 14), point('cdn-c', 7), point('api-d', 7)];
const x = { field: 'domain' };
const y = { field: 'blocked' };
const labels = (/** @type {Array<{ x: string }>} */ prepared) => prepared.map((entry) => entry.x);

describe('prepareChartPoints part-to-whole ranking', () => {
  it('keeps the x ordering for non-ranked charts', () => {
    expect(labels(prepareChartPoints(points, x, y, null, {}))).toEqual(['api-a', 'api-b', 'api-d', 'cdn-c']);
  });

  it('ranks by descending value with a deterministic x tie-break for pie charts', () => {
    expect(labels(prepareChartPoints(points, x, y, null, {}, null, true))).toEqual(['api-b', 'api-d', 'cdn-c', 'api-a']);
  });

  it('applies the limit after ranking so the largest slices are kept', () => {
    expect(labels(prepareChartPoints(points, x, y, null, { limit: 2 }, null, true))).toEqual(['api-b', 'api-d']);
  });

  it('lets an explicit order-by take precedence over value ranking', () => {
    const ordered = prepareChartPoints(points, x, y, null, { 'order-by': [{ field: 'domain', direction: 'desc' }] }, null, true);
    expect(labels(ordered)).toEqual(['cdn-c', 'api-d', 'api-b', 'api-a']);
  });
});
