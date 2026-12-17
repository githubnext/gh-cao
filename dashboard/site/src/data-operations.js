/**
 * A small, serializable subset of tidy-style row operations.
 *
 * Operators are plain data so the pipeline runs inside the data Web Worker.
 * `tidy` must never execute on the main thread; main-thread callers go through
 * `processRows` in `data-processor.js`, which delegates to the worker.
 */

import { formatCount, titleCase } from './components/count-formatters.js';
import { projectTemporalSeries } from './data/analytics/temporal-series.js';
import { formatPercent } from './view-formatters.js';
import { createDebug } from './debug.js';
import { partitionFacetRows } from './data/queries/facet.js';
import { timestampMilliseconds } from './data/model/schema.js';

const debugDataOperations = createDebug('data-operations');

/**
 * @typedef {Record<string, unknown>} Row
 * @typedef {{ field: string, equals?: unknown, in?: unknown[], includes?: string, gte?: unknown, lt?: unknown, optional?: boolean }} Predicate
 * @typedef {{ op: 'filter', predicates?: Predicate[], search?: { fields: string[], query: string } }} FilterOperator
 * @typedef {{ op: 'summarize', by?: string[], values: Array<{ field: string, as: string, reducer: 'count'|'distinct-count'|'distinct-list'|'distinct-values'|'calendar-week-rhythm'|'latest-failure-streak'|'sum'|'mean'|'min'|'max'|'unique'|'median'|'p75'|'p90'|'p95', filter?: { predicates: Predicate[] } }> }} SummarizeOperator
 * @typedef {{ op: 'arrange', by: Array<{ field: string, direction?: 'asc'|'desc' }> }} ArrangeOperator
 * @typedef {{ op: 'slice', offset?: number, limit: number }} SliceOperator
 * @typedef {{ field: string } | { value: string|number|boolean|null }} ComputeArgument
 * @typedef {{ as: string, function: keyof typeof COMPUTE_FUNCTION_ARITY, args: ComputeArgument[] }} ComputedField
 * @typedef {{ op: 'compute', values: ComputedField[] }} ComputeOperator
 * @typedef {'linear'|'log'|'exp'|'pow'|'quad'|'poly'} PredictionMethod
 * @typedef {{ field: string, on: string|string[], method?: PredictionMethod, order?: number, groupby?: string[], as: string }} PredictedField
 * @typedef {{ op: 'predict', values: PredictedField[] }} PredictOperator
 * @typedef {{ field: string, as: string, operation: 'rolling'|'change'|'previous'|'row-number', ['order-by']: Array<{ field: string, direction?: 'asc'|'desc' }>, groupby?: string[], frame?: number, reducer?: 'sum'|'mean'|'min'|'max', alignment?: 'trailing'|'centered', mode?: 'absolute'|'percentage'|'rate', ['time-field']?: string, unit?: 'second'|'minute'|'hour'|'day' }} WindowField
 * @typedef {{ op: 'window', values: WindowField[] }} WindowOperator
 * @typedef {{ op: 'select', fields: Array<{ field: string, as?: string }> }} SelectOperator
 * @typedef {import('./data/analytics/temporal-series.js').TemporalSeriesDefinition} TemporalSeriesDefinition
 * @typedef {{ op: 'temporal-series' } & TemporalSeriesDefinition} TemporalSeriesOperator
 * @typedef {{ op: 'facet' } & import('./data/queries/facet.js').FacetDefinition} FacetOperator
 * @typedef {FilterOperator|SummarizeOperator|ArrangeOperator|SliceOperator|ComputeOperator|PredictOperator|WindowOperator|SelectOperator|TemporalSeriesOperator|FacetOperator} DataOperator
 */

/**
 * The closed, typed vocabulary of deterministic computed-field functions and
 * the inclusive minimum and maximum argument counts each one accepts.
 */
export const COMPUTE_FUNCTION_ARITY = {
  coalesce: [2, 8],
  concat: [2, 8],
  literal: [1, 1],
  lower: [1, 1],
  upper: [1, 1],
  'title-case': [1, 1],
  trim: [1, 1],
  'replace-suffix': [3, 3],
  'url-encode': [1, 1],
  'date-day': [1, 1],
  'activity-shard-day': [1, 1],
  timestamp: [1, 1],
  'iso-timestamp': [1, 1],
  sqrt: [1, 1],
  'date-bucket': [2, 2],
  'calendar-week-point': [3, 3],
  'dashboard-link': [3, 4],
  link: [2, 2],
  'link-href': [1, 1],
  'equals-any': [2, 8],
  'greater-than': [2, 2],
  if: [3, 3],
  'format-count': [1, 1],
  'format-percent': [1, 1],
  'array-length': [1, 1],
  'failure-streak-point': [3, 3],
  number: [1, 1],
  'positive-integer': [2, 2],
  sum: [2, 8],
  difference: [2, 2],
  product: [2, 8],
  quotient: [2, 2]
};

/** Computed-field functions whose result is always text or null. */
export const TEXT_COMPUTE_FUNCTIONS = [
  'concat', 'lower', 'upper', 'title-case', 'trim', 'replace-suffix', 'url-encode', 'date-day', 'activity-shard-day', 'date-bucket', 'calendar-week-point', 'format-count', 'format-percent', 'failure-streak-point', 'link-href', 'iso-timestamp'
];

/** Computed-field functions whose result is always a finite number or null. */
export const NUMERIC_COMPUTE_FUNCTIONS = ['timestamp', 'number', 'positive-integer', 'sum', 'difference', 'product', 'quotient', 'array-length', 'sqrt'];

/** Vega regression method names supported without an external model registry. */
export const PREDICTION_METHODS = ['linear', 'log', 'exp', 'pow', 'quad', 'poly'];

/**
 * Applies a sequence of declarative operators without mutating the input rows.
 * @param {Row[]} rows
 * @param {DataOperator[]} operators
 * @returns {Row[]}
 */
export function tidy(rows, operators) {
  const startedAt = performance.now();
  debugDataOperations({ event: 'pipeline-started', inputRows: rows.length, operatorCount: operators.length });
  const result = operators.reduce((current, operator) => applyOperator(current, operator), [...rows]);
  debugDataOperations({
    event: 'pipeline-completed',
    outputRows: result.length,
    durationMs: Math.round(performance.now() - startedAt)
  });
  return result;
}

/** @param {Row[]} rows @param {DataOperator} operator */
function applyOperator(rows, operator) {
  if (operator.op === 'filter') return filter(rows, operator);
  if (operator.op === 'summarize') return summarize(rows, operator);
  if (operator.op === 'arrange') return arrange(rows, operator);
  if (operator.op === 'compute') return computeRows(rows, operator);
  if (operator.op === 'predict') return predict(rows, operator);
  if (operator.op === 'window') return windowRows(rows, operator);
  if (operator.op === 'select') return select(rows, operator);
  if (operator.op === 'temporal-series') return projectTemporalSeries(rows, operator);
  if (operator.op === 'facet') return partitionFacetRows(rows, operator);
  if (operator.op === 'slice') {
    const offset = Number.isInteger(operator.offset) ? Math.max(0, Number(operator.offset)) : 0;
    return rows.slice(offset, offset + Math.max(0, operator.limit));
  }
  debugDataOperations({ event: 'pipeline-rejected', op: String(/** @type {{ op?: unknown }} */ (operator).op) });
  throw new TypeError(`Unsupported data operator: ${String(/** @type {{ op?: unknown }} */ (operator).op)}`);
}

/**
 * Partition and order without changing presentation row order. Stable input
 * position breaks ties; authors should supply a unique final sort key when
 * results must be independent of source ingestion order.
 * @param {Row[]} rows @param {WindowOperator} operator
 */
function windowRows(rows, operator) {
  const result = rows.map((row) => ({ ...row }));
  for (const definition of operator.values) {
    /** @type {Map<string, number[]>} */
    const partitions = new Map();
    result.forEach((row, index) => {
      const key = predictionGroupKey(row, definition.groupby ?? []);
      const indices = partitions.get(key) ?? [];
      indices.push(index);
      partitions.set(key, indices);
    });
    for (const indices of partitions.values()) {
      indices.sort((left, right) => {
        for (const clause of definition['order-by']) {
          const leftValue = result[left][clause.field];
          const rightValue = result[right][clause.field];
          if (leftValue == null || rightValue == null) {
            if (leftValue != rightValue) return leftValue == null ? 1 : -1;
            continue;
          }
          const comparison = compareValues(leftValue, rightValue);
          if (comparison) return clause.direction === 'desc' ? -comparison : comparison;
        }
        return left - right;
      });
      indices.forEach((index, position) => {
        if (definition.operation === 'previous' || definition.operation === 'row-number') {
          result[index][definition.as] = definition.operation === 'row-number' ? position + 1
            : position > 0 ? result[indices[position - 1]][definition.field] ?? null : null;
          return;
        }
        const current = numericValue(result[index][definition.field]);
        let value = null;
        if (definition.operation === 'rolling') {
          const frame = /** @type {number} */ (definition.frame);
          const start = definition.alignment === 'centered' ? position - (frame - 1) / 2 : Math.max(0, position - frame + 1);
          const end = definition.alignment === 'centered' ? position + (frame + 1) / 2 : position + 1;
          const values = start < 0 || end > indices.length ? [] : indices.slice(start, end)
            .map((entry) => numericValue(result[entry][definition.field]))
            .filter((entry) => entry !== null);
          if (values.length) {
            const reducer = definition.reducer ?? 'mean';
            const sum = values.reduce((total, entry) => total + /** @type {number} */ (entry), 0);
            value = reducer === 'sum' ? sum
              : reducer === 'min' ? Math.min(...values)
                : reducer === 'max' ? Math.max(...values) : sum / values.length;
          }
        } else if (position > 0 && current !== null) {
          const previousRow = result[indices[position - 1]];
          const previous = numericValue(previousRow[definition.field]);
          if (previous !== null) {
            const difference = current - previous;
            if (definition.mode === 'percentage') {
              value = previous === 0 ? null : 100 * difference / previous;
            } else if (definition.mode === 'rate') {
              const start = parseWindowInstant(previousRow[/** @type {string} */ (definition['time-field'])]);
              const end = parseWindowInstant(result[index][/** @type {string} */ (definition['time-field'])]);
              const millisecondsPerUnit = { second: 1000, minute: 60000, hour: 3600000, day: 86400000 }[/** @type {'second'|'minute'|'hour'|'day'} */ (definition.unit)];
              value = Number.isFinite(start) && Number.isFinite(end) && end > start
                ? difference / ((end - start) / millisecondsPerUnit) : null;
            } else {
              value = difference;
            }
          }
        }
        result[index][definition.as] = Number.isFinite(value) ? value : null;
      });
    }
  }
  return result;
}

/** Date-only values produced by date-day are UTC midnight, not local time. @param {unknown} value */
function parseWindowInstant(value) {
  if (typeof value !== 'string'
      || !/^\d{4}-\d{2}-\d{2}(?:$|T\d{2}:\d{2}:\d{2}(?:\.\d+)?(?:Z|[+-]\d{2}:\d{2})$)/.test(value)) {
    return NaN;
  }
  const day = value.slice(0, 10);
  const calendarDate = new Date(Date.UTC(Number(day.slice(0, 4)), Number(day.slice(5, 7)) - 1, Number(day.slice(8, 10))));
  if (!Number.isFinite(calendarDate.getTime()) || calendarDate.toISOString().slice(0, 10) !== day) return NaN;
  const instant = Date.parse(value);
  return Number.isFinite(instant) ? instant : NaN;
}

/**
 * Fits each declared model per group and appends its prediction to every row.
 * Rows with unusable predictor values, or groups that cannot be fitted, receive
 * null. Target-null rows are excluded from fitting but may still be forecast.
 * @param {Row[]} rows @param {PredictOperator} operator
 */
function predict(rows, operator) {
  let predicted = rows.map((row) => ({ ...row }));
  for (const value of operator.values) {
    const predictors = Array.isArray(value.on) ? value.on : [value.on];
    const groupby = value.groupby ?? [];
    /** @type {Map<string, Row[]>} */
    const groups = new Map();
    for (const row of predicted) {
      const key = predictionGroupKey(row, groupby);
      const group = groups.get(key) ?? [];
      group.push(row);
      groups.set(key, group);
    }
    for (const group of groups.values()) {
      const model = fitPrediction(group, value, predictors);
      for (const row of group) {
        const inputs = predictors.map((field) => numericValue(row[field]));
        const result = inputs.some((input) => input === null) || model === null
          ? null
          : model(/** @type {number[]} */ (inputs));
        row[value.as] = Number.isFinite(result) ? result : null;
      }
    }
  }
  return predicted;
}

/** @param {Row} row @param {string[]} fields */
function predictionGroupKey(row, fields) {
  return JSON.stringify(fields.map((field) => {
    const value = row[field];
    return [typeof value, value ?? null];
  }));
}

/**
 * @param {Row[]} rows
 * @param {PredictedField} definition
 * @param {string[]} predictors
 * @returns {((values: number[]) => number) | null}
 */
function fitPrediction(rows, definition, predictors) {
  const observations = rows.flatMap((row) => {
    const target = numericValue(row[definition.field]);
    const values = predictors.map((field) => numericValue(row[field]));
    return target === null || values.some((value) => value === null)
      ? []
      : [{ target, values: /** @type {number[]} */ (values) }];
  });
  const method = definition.method ?? 'linear';
  if (method === 'linear') {
    return fitLinearModel(observations, (values) => [1, ...values], (coefficients, values) => (
      coefficients[0] + values.reduce((sum, value, index) => sum + value * coefficients[index + 1], 0)
    ));
  }
  if (predictors.length !== 1) return null;
  if (method === 'quad' || method === 'poly') {
    const order = method === 'quad' ? 2 : (definition.order ?? 3);
    const center = observations.reduce((sum, { values: [value] }) => sum + value, 0) / observations.length;
    const scale = Math.max(...observations.map(({ values: [value] }) => Math.abs(value - center)), 1);
    /** @param {number} value */
    const normalize = (value) => (value - center) / scale;
    return fitLinearModel(
      observations,
      ([value]) => Array.from({ length: order + 1 }, (_, index) => normalize(value) ** index),
      (coefficients, [value]) => coefficients.reduce(
        (sum, coefficient, index) => sum + coefficient * normalize(value) ** index,
        0
      )
    );
  }
  if (method === 'log') {
    return fitLinearModel(
      observations.filter(({ values: [value] }) => value > 0),
      ([value]) => [1, Math.log(value)],
      ([intercept, slope], [value]) => value > 0 ? intercept + slope * Math.log(value) : Number.NaN
    );
  }
  if (method === 'exp') {
    return fitLinearModel(
      observations
        .filter(({ target }) => target > 0)
        .map(({ target, values }) => ({ target: Math.log(target), values, weight: target })),
      ([value]) => [1, value],
      ([intercept, slope], [value]) => Math.exp(intercept + slope * value)
    );
  }
  if (method === 'pow') {
    return fitLinearModel(
      observations
        .filter(({ target, values: [value] }) => target > 0 && value > 0)
        .map(({ target, values: [value] }) => ({ target: Math.log(target), values: [Math.log(value)] })),
      ([value]) => [1, value],
      ([intercept, slope], [value]) => value > 0 ? Math.exp(intercept) * value ** slope : Number.NaN
    );
  }
  return null;
}

/**
 * Solves an ordinary least-squares model through modified Gram-Schmidt QR.
 * @param {Array<{ target: number, values: number[], weight?: number }>} observations
 * @param {(values: number[]) => number[]} design
 * @param {(coefficients: number[], values: number[]) => number} evaluate
 * @returns {((values: number[]) => number) | null}
 */
function fitLinearModel(observations, design, evaluate) {
  if (observations.length === 0) return null;
  const matrix = observations.map(({ values, weight = 1 }) => {
    const scale = Math.sqrt(weight);
    return design(values).map((value) => value * scale);
  });
  const columns = matrix[0]?.length ?? 0;
  if (columns === 0 || observations.length < columns || matrix.some((row) => row.length !== columns)) return null;
  const q = Array.from({ length: columns }, () => Array(observations.length).fill(0));
  const r = Array.from({ length: columns }, () => Array(columns).fill(0));
  for (let column = 0; column < columns; column += 1) {
    const vector = matrix.map((row) => row[column]);
    for (let previous = 0; previous < column; previous += 1) {
      r[previous][column] = dot(q[previous], vector);
      for (let row = 0; row < vector.length; row += 1) {
        vector[row] -= r[previous][column] * q[previous][row];
      }
    }
    r[column][column] = Math.sqrt(dot(vector, vector));
    if (!Number.isFinite(r[column][column]) || r[column][column] <= Number.EPSILON) return null;
    q[column] = vector.map((value) => value / r[column][column]);
  }
  const targets = observations.map(({ target, weight = 1 }) => target * Math.sqrt(weight));
  const projected = q.map((column) => dot(column, targets));
  const coefficients = Array(columns).fill(0);
  for (let row = columns - 1; row >= 0; row -= 1) {
    const known = coefficients.slice(row + 1)
      .reduce((sum, coefficient, index) => sum + r[row][row + index + 1] * coefficient, 0);
    coefficients[row] = (projected[row] - known) / r[row][row];
  }
  if (coefficients.some((coefficient) => !Number.isFinite(coefficient))) return null;
  return (values) => evaluate(coefficients, values);
}

/** @param {number[]} left @param {number[]} right */
function dot(left, right) {
  return left.reduce((sum, value, index) => sum + value * right[index], 0);
}

/**
 * Adds deterministic computed fields. Computed fields are evaluated in
 * declaration order so a later field may read an earlier one.
 * An immediate selection shares the traversal without retaining computed rows.
 * @param {Row[]} rows @param {ComputeOperator} operator
 * @param {SelectOperator} [selection]
 */
export function computeRows(rows, operator, selection) {
  return rows.map((row) => {
    const computed = { ...row };
    for (const value of operator.values) {
      computed[value.as] = computeValue(computed, value);
    }
    return selection ? selectRow(computed, selection) : computed;
  });
}

/**
 * Projects and renames fields, dropping every field that is not selected.
 * @param {Row[]} rows @param {SelectOperator} operator
 */
function select(rows, operator) {
  return rows.map((row) => selectRow(row, operator));
}

/** @param {Row} row @param {SelectOperator} operator */
function selectRow(row, operator) {
  return Object.fromEntries(operator.fields
    .filter((field) => row[field.field] !== undefined)
    .map((field) => [field.as ?? field.field, row[field.field]]));
}

/**
 * Evaluates one computed field. Missing values, unusable types, and
 * division by zero yield `null` rather than throwing or propagating `NaN`.
 * @param {Row} row
 * @param {ComputedField} definition
 * @returns {string|number|boolean|Record<string, unknown>|null}
 */
export function computeValue(row, definition) {
  const values = definition.args.map((argument) => (
    'field' in argument ? row[argument.field] ?? null : argument.value ?? null
  ));
  if (definition.function === 'coalesce') {
    return /** @type {string|number|boolean|null} */ (
      values.find((value) => value !== null && value !== '' && typeof value !== 'object') ?? null
    );
  }
  if (definition.function === 'literal') return scalarValue(values[0]);
  if (definition.function === 'concat') return values.map(textValue).join('');
  if (definition.function === 'lower') return textValue(values[0]).toLocaleLowerCase('en');
  if (definition.function === 'upper') return textValue(values[0]).toLocaleUpperCase('en');
  if (definition.function === 'title-case') return titleCase(textValue(values[0]));
  if (definition.function === 'trim') return textValue(values[0]).trim();
  if (definition.function === 'replace-suffix') {
    const input = textValue(values[0]);
    const suffix = textValue(values[1]);
    return suffix && input.endsWith(suffix)
      ? `${input.slice(0, -suffix.length)}${textValue(values[2])}`
      : input;
  }
  if (definition.function === 'url-encode') return encodeURIComponent(textValue(values[0]));
  if (definition.function === 'timestamp') return timestampMilliseconds(values[0]);
  if (definition.function === 'iso-timestamp') {
    const value = numericValue(values[0]);
    return value === null || value < -62135596800000 || value > 253402300799999 ? null : new Date(value).toISOString();
  }
  if (definition.function === 'sqrt') {
    const value = numericValue(values[0]);
    return value === null || value < 0 ? null : Math.sqrt(value);
  }
  if (definition.function === 'activity-shard-day') {
    const day = /^(?:[^?#]*\/)?([0-9]{4}-[0-9]{2}-[0-9]{2})-[0-9]{4,}-[a-fA-F0-9]{16}\.jsonl(?:[?#].*)?$/
      .exec(textValue(values[0]))?.[1];
    return day && timestampMilliseconds(`${day}T00:00:00Z`) !== null ? day : null;
  }
  if (definition.function === 'date-day') {
    const timestamp = parseTimestamp(values[0]);
    return timestamp === null ? null : new Date(timestamp).toISOString().slice(0, 10);
  }
  if (definition.function === 'date-bucket') {
    const timestamp = parseTimestamp(values[0]);
    if (timestamp === null) return null;
    const date = new Date(timestamp);
    const unit = values[1];
    if (!['hour', 'day', 'week', 'month'].includes(String(unit))) throw new TypeError('Unsupported date bucket unit.');
    date.setUTCMinutes(0, 0, 0);
    if (unit !== 'hour') date.setUTCHours(0);
    if (unit === 'week') date.setUTCDate(date.getUTCDate() - (date.getUTCDay() + 6) % 7);
    if (unit === 'month') date.setUTCDate(1);
    return date.toISOString();
  }
  if (definition.function === 'calendar-week-point') {
    const timestamp = parseTimestamp(values[0]);
    const reference = parseTimestamp(values[1]);
    if (timestamp === null || reference === null) return null;
    return JSON.stringify([timestamp, reference, values[2] === true || values[2] === 'success']);
  }
  if (definition.function === 'dashboard-link') {
    const existing = isPlainObject(values[0]) ? values[0] : {};
    const href = textValue(values[1]);
    const label = textValue(values[2]).trim();
    const identity = values.length < 4 ? href : textValue(values[3]).trim();
    return href.startsWith('#page-') && label && identity
      ? { ...existing, 'dashboard-href': href, 'dashboard-label': label }
      : null;
  }
  if (definition.function === 'link-href') {
    const link = values[0];
    return isPlainObject(link) && typeof link.href === 'string' && link.href ? link.href : null;
  }
  if (definition.function === 'equals-any') {
    return values.slice(1).some((value) => sameValue(values[0], value));
  }
  if (definition.function === 'if') {
    return /** @type {string|number|boolean|Record<string, unknown>|null} */ (
      values[0] === true ? values[1] : values[2]
    );
  }
  if (definition.function === 'format-count') {
    const value = numericValue(values[0]);
    return value === null ? null : formatCount(value);
  }
  if (definition.function === 'format-percent') {
    const value = numericValue(values[0]);
    return value === null ? null : formatPercent(value);
  }
  if (definition.function === 'array-length') return Array.isArray(values[0]) ? values[0].length : null;
  if (definition.function === 'failure-streak-point') {
    const timestamp = parseTimestamp(values[0]);
    const run = textValue(values[1]).trim();
    const failed = values[2] === true || (numericValue(values[2]) ?? 0) > 0;
    return timestamp === null || !run
      ? null
      : JSON.stringify([timestamp, run, failed]);
  }
  if (definition.function === 'positive-integer') {
    const value = numericValue(values[0]);
    const fallback = numericValue(values[1]);
    return value !== null && Number.isInteger(value) && value > 0 ? value : fallback;
  }
  if (definition.function === 'link') {
    const href = textValue(values[0]);
    const label = textValue(values[1]).trim();
    return href && label ? { href, label } : null;
  }
  const numbers = values.map(numericValue);
  if (numbers.some((value) => value === null)) return null;
  const finite = /** @type {number[]} */ (numbers);
  if (definition.function === 'number') return finite[0];
  if (definition.function === 'greater-than') return finite[0] > finite[1];
  if (definition.function === 'sum') return finite.reduce((total, value) => total + value, 0);
  if (definition.function === 'difference') return finite[0] - finite[1];
  if (definition.function === 'product') return finite.reduce((total, value) => total * value, 1);
  if (definition.function === 'quotient') return finite[1] === 0 ? null : finite[0] / finite[1];
  throw new TypeError(`Unsupported computed-field function: ${String(definition.function)}`);
}

/** @param {unknown} value */
function textValue(value) {
  return value == null || typeof value === 'object' ? '' : String(value);
}

/** @param {unknown} value @returns {string | number | boolean | null} */
function scalarValue(value) {
  return value == null || typeof value === 'object'
    ? null
    : /** @type {string | number | boolean} */ (value);
}

/** @param {unknown} value @returns {value is Record<string, unknown>} */
function isPlainObject(value) {
  return Boolean(value) && typeof value === 'object' && !Array.isArray(value);
}

/** @param {unknown} value @returns {number | null} */
function numericValue(value) {
  if (value === null || value === undefined || value === '' || typeof value === 'object' || typeof value === 'boolean') {
    return null;
  }
  const numeric = Number(value);
  return Number.isFinite(numeric) ? numeric : null;
}

/** @param {Row[]} rows @param {FilterOperator} operator */
function filter(rows, operator) {
  const query = operator.search?.query.trim().toLocaleLowerCase('en') ?? '';
  const fields = operator.search?.fields ?? [];
  return rows.filter((row) => {
    const matchesSearch = query === '' || fields.some((field) => String(row[field] ?? '')
      .toLocaleLowerCase('en')
      .includes(query));
    return matchesSearch && rowMatchesPredicates(row, operator.predicates ?? []);
  });
}

/**
 * Evaluates filter predicates for one row without the per-call pipeline instrumentation of {@link tidy}.
 * @param {Row} row
 * @param {Predicate[]} predicates
 */
export function rowMatchesPredicates(row, predicates) {
  return predicates.every((predicate) => matches(row, predicate));
}

/** @param {Row} row @param {Predicate} predicate */
function matches(row, predicate) {
  if (predicate.field === '@time') {
    return matchesTemporalBounds(pickRowTimeValue(row), predicate);
  }
  const value = row[predicate.field];
  if (predicate.optional === true && (value === null || value === undefined || value === '')) {
    return true;
  }
  if (Array.isArray(predicate.in)) return predicate.in.some((candidate) => sameValue(value, candidate));
  if (typeof predicate.includes === 'string') {
    return String(value ?? '').toLocaleLowerCase('en').includes(predicate.includes.toLocaleLowerCase('en'));
  }
  if (predicate.gte !== undefined || predicate.lt !== undefined) {
    return matchesComparableBounds(value, predicate);
  }
  return sameValue(value, predicate.equals);
}

/** @param {unknown} value @param {Predicate} predicate */
function matchesComparableBounds(value, predicate) {
  if (value === null || value === undefined || value === '') return false;
  if (predicate.gte !== undefined && compareComparable(value, predicate.gte) < 0) return false;
  if (predicate.lt !== undefined && compareComparable(value, predicate.lt) >= 0) return false;
  return true;
}

/** @param {number | null} valueMs @param {Predicate} predicate */
function matchesTemporalBounds(valueMs, predicate) {
  if (valueMs === null) return true;
  const startMs = predicate.gte === undefined ? null : parseTimestamp(predicate.gte);
  const endMs = predicate.lt === undefined ? null : parseTimestamp(predicate.lt);
  if (startMs !== null && valueMs < startMs) return false;
  if (endMs !== null && valueMs >= endMs) return false;
  return true;
}

/** @param {Row} row @returns {number | null} */
function pickRowTimeValue(row) {
  for (const field of ['observed-at', 'started-at', 'ended-at']) {
    if (typeof row[field] !== 'string') continue;
    const value = parseTimestamp(row[field]);
    return value;
  }
  return null;
}

/** @param {unknown} value @returns {number | null} */
function parseTimestamp(value) {
  if (typeof value !== 'string') return null;
  const instant = Date.parse(value);
  return Number.isFinite(instant) ? instant : null;
}

/** @param {unknown} left @param {unknown} right */
function compareComparable(left, right) {
  const leftDate = parseTimestamp(left);
  const rightDate = parseTimestamp(right);
  if (leftDate !== null && rightDate !== null) return leftDate - rightDate;
  const leftNumber = numericValue(left);
  const rightNumber = numericValue(right);
  if (leftNumber !== null && rightNumber !== null) return leftNumber - rightNumber;
  return String(left).localeCompare(String(right));
}

/** @param {unknown} left @param {unknown} right */
function sameValue(left, right) {
  return left == null ? right === 'unknown' || right == null : String(left) === String(right);
}

/** @param {Row[]} rows @param {SummarizeOperator} operator */
function summarize(rows, operator) {
  const groupFields = operator.by ?? [];
  /** @type {Map<string, Row[]>} */
  const groups = new Map();
  for (const row of rows) {
    const key = JSON.stringify(groupFields.map((field) => row[field]));
    const group = groups.get(key) ?? [];
    group.push(row);
    groups.set(key, group);
  }
  if (groups.size === 0 && groupFields.length === 0) groups.set('[]', []);
  return [...groups.values()].map((group) => {
    return Object.fromEntries([
      ...groupFields.map((field) => [field, group[0]?.[field]]),
      ...operator.values.map((summary) => [
        summary.as,
        summarizeValue(group, summary)
      ])
    ]);
  });
}

/**
 * @param {Row[]} group
 * @param {SummarizeOperator['values'][number]} summary
 */
function summarizeValue(group, summary) {
  const contributing = summary.filter
    ? group.filter((row) => summary.filter?.predicates.every((predicate) => matches(row, predicate)))
    : group;
  return reduceValues(contributing.map((row) => row[summary.field]), summary.reducer);
}

/** @param {unknown[]} input @param {SummarizeOperator['values'][number]['reducer']} reducer */
function reduceValues(input, reducer) {
  if (reducer === 'unique') {
    const values = new Map(input.filter((value) => value != null).map((value) => [stableValueKey(value), value]));
    return values.size === 1 ? values.values().next().value : null;
  }

  const present = input.filter((value) => value != null && value !== '');
  if (reducer === 'count') return present.length;
  if (reducer === 'distinct-count') return new Set(present.map(String)).size;
  if (reducer === 'distinct-list') return [...new Set(present.map(String))].sort().join(', ');
  if (reducer === 'distinct-values') return [...new Set(present.map(String))].sort();
  if (reducer === 'calendar-week-rhythm') return calendarWeekRhythm(present);
  if (reducer === 'latest-failure-streak') return latestFailureStreak(present);
  const values = present.map(Number).filter(Number.isFinite);
  if (reducer === 'sum') return values.reduce((total, value) => total + value, 0);
  if (values.length === 0) return null;
  const quantile = ({ median: 0.5, p75: 0.75, p90: 0.9, p95: 0.95 })[/** @type {'median'|'p75'|'p90'|'p95'} */ (reducer)];
  if (quantile !== undefined) {
    values.sort((left, right) => left - right);
    const index = (values.length - 1) * quantile;
    const lower = Math.floor(index);
    return values[lower] + (values[Math.ceil(index)] - values[lower]) * (index - lower);
  }
  if (reducer === 'mean') return values.reduce((total, value) => total + value, 0) / values.length;
  if (reducer === 'min') return Math.min(...values);
  return Math.max(...values);
}

/** @param {unknown} value @returns {string} */
function stableValueKey(value) {
  if (Array.isArray(value)) return `[${value.map(stableValueKey).join(',')}]`;
  if (isPlainObject(value)) return `{${Object.keys(value).sort().map((key) => `${JSON.stringify(key)}:${stableValueKey(value[key])}`).join(',')}}`;
  return JSON.stringify(value) ?? 'null';
}

/** @param {unknown[]} input */
function latestFailureStreak(input) {
  const points = input.flatMap((value) => {
    try {
      const point = JSON.parse(String(value));
      return Array.isArray(point)
        && point.length === 3
        && Number.isFinite(point[0])
        && typeof point[1] === 'string'
        && typeof point[2] === 'boolean'
        ? [/** @type {[number, string, boolean]} */ (point)]
        : [];
    } catch {
      return [];
    }
  });
  points.sort((left, right) => {
    if (right[0] !== left[0]) return right[0] - left[0];
    const leftRunId = Number(left[1]);
    const rightRunId = Number(right[1]);
    if (Number.isFinite(leftRunId) && Number.isFinite(rightRunId) && rightRunId !== leftRunId) {
      return rightRunId - leftRunId;
    }
    return String(right[1]).localeCompare(String(left[1]));
  });
  const seenRuns = new Set();
  let streak = 0;
  for (const [, run, failed] of points) {
    if (seenRuns.has(run)) continue;
    seenRuns.add(run);
    if (!failed) break;
    streak += 1;
  }
  return streak;
}

/** @param {unknown[]} input */
function calendarWeekRhythm(input) {
  const points = input.flatMap((value) => {
    try {
      const point = JSON.parse(String(value));
      return Array.isArray(point)
        && point.length === 3
        && point.slice(0, 2).every(Number.isFinite)
        && typeof point[2] === 'boolean'
        ? [/** @type {[number, number, boolean]} */ (point)]
        : [];
    } catch {
      return [];
    }
  });
  if (points.length === 0) return null;
  const DAY_MS = 86_400_000;
  const WEEK_MS = 7 * DAY_MS;
  const reference = points[0][1];
  const referenceDay = Date.UTC(
    new Date(reference).getUTCFullYear(),
    new Date(reference).getUTCMonth(),
    new Date(reference).getUTCDate()
  );
  const currentWeekStart = referenceDay - ((new Date(referenceDay).getUTCDay() + 6) % 7) * DAY_MS;
  const dayCounts = new Map();
  for (const [timestamp, , successful] of points) {
    const day = new Date(timestamp);
    const dayStart = Date.UTC(day.getUTCFullYear(), day.getUTCMonth(), day.getUTCDate());
    if (successful) dayCounts.set(dayStart, (dayCounts.get(dayStart) ?? 0) + 1);
  }
  const labels = ['Mon', 'Tue', 'Wed', 'Thu', 'Fri', 'Sat', 'Sun'];
  const days = labels.map((label, index) => {
    const date = currentWeekStart + index * DAY_MS;
    const current = dayCounts.get(date) ?? 0;
    return {
      label,
      date: new Date(date).toISOString().slice(0, 10),
      current,
      previous: dayCounts.get(date - WEEK_MS) ?? 0,
      reached: date <= referenceDay
    };
  });
  return { days };
}

/** @param {Row[]} rows @param {ArrangeOperator} operator */
function arrange(rows, operator) {
  return [...rows].sort((left, right) => {
    for (const ordering of operator.by) {
      const comparison = compareValues(left[ordering.field], right[ordering.field]);
      if (comparison !== 0) return ordering.direction === 'desc' ? -comparison : comparison;
    }
    return 0;
  });
}

/**
 * Reads the leading percentage of a formatted cell such as `3.6% · 1 failed`
 * so rates order by magnitude rather than by their text.
 * @param {unknown} value
 * @returns {number | null}
 */
function leadingPercent(value) {
  const match = /^\s*(-?\d+(?:\.\d+)?)\s*%(?:\s|$)/.exec(String(value));
  return match ? Number(match[1]) : null;
}

/** @param {unknown} left @param {unknown} right */
function compareValues(left, right) {
  if (left === right) return 0;
  if (left == null || left === '') return 1;
  if (right == null || right === '') return -1;
  const leftNumber = Number(String(left).replace(/,/g, ''));
  const rightNumber = Number(String(right).replace(/,/g, ''));
  if (Number.isFinite(leftNumber) && Number.isFinite(rightNumber)) return leftNumber - rightNumber;
  const leftPercent = leadingPercent(left);
  const rightPercent = leadingPercent(right);
  if (leftPercent !== null && rightPercent !== null && leftPercent !== rightPercent) return leftPercent - rightPercent;
  const leftDate = Date.parse(String(left));
  const rightDate = Date.parse(String(right));
  if (Number.isFinite(leftDate) && Number.isFinite(rightDate)) return leftDate - rightDate;
  return String(left).localeCompare(String(right));
}
