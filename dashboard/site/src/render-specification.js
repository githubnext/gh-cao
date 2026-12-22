/**
 * Dashboard Language constants that the startup renderer needs. They live apart
 * from `specification.js` so rendering does not load the validator vocabulary.
 */

export const MAX_TREEMAP_LEAVES = 100;
export const SOURCELESS_VIEW_ELEMENTS = [
  'command-terminal', 'storage-info', 'inventory-sync', 'environment-defaults',
  'prompt-wizard', 'work-queue-browser'
];
export const FIELD_DEFINITION_KEYS = ['field', 'type', 'aggregate', 'time-unit', 'title', 'as', 'display', 'filter', 'format', 'unit'];
export const ROLLOUT_MODE_VALUES = ['review', 'live', 'unknown'];
export const TEMPORAL_FIELD_NAMES = [
  'date',
  'observed-at',
  'started-at',
  'activity-hour',
  'ended-at',
  'requested-evidence-at',
  'evidence-cutoff',
  'window-start',
  'window-end',
  'maturity-at',
  'published-at',
  'delivered-at',
  'delivery-observed-at',
  'adoption-at',
  'adoption-observed-at',
  'reversed-at',
  'survival-observed-at',
  'reset-at',
  'projected-exhaustion-at',
  'evidence-horizon-start',
  'evidence-horizon-end',
  'requested-horizon-start',
  'requested-horizon-end',
  'last-successful-collection-at',
  'first-seen-at',
  'last-seen-at',
  'waiting-since'
];
