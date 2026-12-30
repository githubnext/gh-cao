import { dashboardHorizonHours } from './horizon.js';

/**
 * @param {unknown} view
 * @param {Record<string, unknown>} dashboardDefaults
 * @returns {unknown}
 */
export function applyDashboardDefaults(view, dashboardDefaults) {
  if (!isPlainObject(view) || !isPlainObject(view.data)) return view;
  const data = view.data;
  const time = data.time ?? dashboardDefaults.time;
  return {
    ...view,
    data: {
      ...dashboardDefaults,
      ...data,
      scope: data.scope ?? dashboardDefaults.scope,
      time: resolveViewTime(time, dashboardDefaults.time),
      filters: data.filters ?? dashboardDefaults.filters
    }
  };
}

/**
 * @param {unknown} defaults
 * @param {string} horizonRange
 * @param {string} evaluatedAt
 * @returns {Record<string, unknown>}
 */
export function resolveDashboardDefaults(defaults, horizonRange, evaluatedAt) {
  const configured = isPlainObject(defaults) ? defaults : {};
  if (!isPlainObject(configured.time)) {
    return { ...configured, time: { end: evaluatedAt } };
  }
  const evaluatedAtMs = Date.parse(evaluatedAt);
  const start = new Date(evaluatedAtMs - dashboardHorizonHours(horizonRange) * 3_600_000).toISOString();
  return {
    ...configured,
    time: { start, end: evaluatedAt }
  };
}

/**
 * @param {unknown} time
 * @param {unknown} dashboardTime
 * @returns {unknown}
 */
function resolveViewTime(time, dashboardTime) {
  if (!isPlainObject(time) || typeof time.range !== 'string') return time;
  if (!isPlainObject(dashboardTime) || typeof dashboardTime.end !== 'string') return time;
  const evaluatedAt = Date.parse(dashboardTime.end);
  if (!Number.isFinite(evaluatedAt)) return time;
  let hours;
  try {
    hours = dashboardHorizonHours(time.range);
  } catch {
    return time;
  }
  return {
    start: new Date(evaluatedAt - hours * 3_600_000).toISOString(),
    end: dashboardTime.end
  };
}

/**
 * @param {unknown} value
 * @returns {value is Record<string, any>}
 */
export function isPlainObject(value) {
  return typeof value === 'object' && value !== null && !Array.isArray(value);
}
