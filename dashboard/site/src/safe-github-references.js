/**
 * Safety checks for GitHub references shared by the validator and the
 * startup renderer, kept apart from the validator vocabulary.
 */

import { createDebug } from './debug.js';

const debugValidatorCommon = createDebug('validator-common');

/**
 * @param {unknown} value
 * @returns {value is string}
 */
export function isSafeHttpsUrl(value) {
  if (typeof value !== 'string' || value.length === 0) {
    return false;
  }

  try {
    const url = new URL(value);
    return url.protocol === 'https:' && url.username === '' && url.password === '';
  } catch {
    return false;
  }
}

/**
 * @param {unknown} value
 * @returns {value is string}
 */
export function isSafeGithubUrlBase(value) {
  if (!isSafeHttpsUrl(value)) {
    return false;
  }

  const url = new URL(/** @type {string} */ (value));
  return url.search === '' && url.hash === '';
}

const REPOSITORY_OWNER_PATTERN = /^[A-Za-z0-9](?:[A-Za-z0-9-]*[A-Za-z0-9])?$/;
const REPOSITORY_NAME_PATTERN = /^[A-Za-z0-9._-]+$/;

/**
 * @param {unknown} value
 * @returns {value is string}
 */
export function isSafeRepositorySlug(value) {
  const segments = typeof value === 'string' && !looksSensitive(value) ? value.split('/') : [];
  const [owner, name] = segments;
  const safe = segments.length === 2
    && REPOSITORY_OWNER_PATTERN.test(owner)
    && REPOSITORY_NAME_PATTERN.test(name)
    && !name.includes('..');
  debugValidatorCommon({ operation: 'validate-repository-slug', status: safe ? 'accepted' : 'rejected' });
  return safe;
}

/**
 * @param {string} value
 * @returns {boolean}
 */
export function looksSensitive(value) {
  const normalized = value.trim();
  if (normalized.length === 0) {
    return false;
  }

  return normalized.includes('-----BEGIN')
    || /^gh[pousr]_[A-Za-z0-9_]+$/i.test(normalized)
    || /^github_pat_[A-Za-z0-9_]+$/i.test(normalized)
    || /^sk-[A-Za-z0-9]+$/i.test(normalized)
    || /^AKIA[A-Z0-9]{16}$/.test(normalized)
    || /^AIza[0-9A-Za-z\-_]{20,}$/.test(normalized)
    || /^xox[baprs]-[A-Za-z0-9-]+$/.test(normalized);
}
