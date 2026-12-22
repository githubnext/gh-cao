import { h } from '../dom.js';
import { render, state } from '../reactive.js';
import { createDebug } from '../debug.js';

const debugAnimatedNumber = createDebug('animated-number');

/**
 * @param {{ animate?: boolean, signal?: AbortSignal }} [options]
 * @returns {{ element: HTMLElement, set: (value: { text: string, target?: number, href?: string, label?: string }) => void }}
 */
export function createAnimatedNumber(options = {}) {
  const value = state(/** @type {{ text: string, target?: number, href?: string, label?: string }} */ ({ text: '' }));
  const element = h('strong', {});
  debugAnimatedNumber({ event: 'created', animateEnabled: options.animate === true });

  render(element, () => {
    const next = value.get();
    const animated = options.animate === true && Number.isSafeInteger(next.target);
    const number = h('span', {
      className: animated ? 'metric-number-animated' : '',
      ...(animated ? { dataset: { key: next.target }, style: `--metric-number-target: ${next.target}` } : {})
    }, next.text);
    // A bare number is not a descriptive link name, so name the link after the metric it describes.
    return next.href
      ? h('a', { href: next.href, ...(next.label ? { 'aria-label': `${next.label}: ${next.text}` } : {}) }, number)
      : number;
  }, { signal: options.signal });

  return {
    element,
    set(next) {
      const animated = options.animate === true && Number.isSafeInteger(next.target);
      debugAnimatedNumber({ event: 'set', animated, hasHref: Boolean(next.href) });
      value.set(next);
    }
  };
}
