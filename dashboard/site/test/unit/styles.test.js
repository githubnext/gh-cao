import { describe, expect, it } from 'vitest';
import { getPrimerStyles, notificationStylesheet, primerStylesheet } from '../../src/styles.js';

describe('shared stylesheets', () => {
  it('preserves the public Primer stylesheet alias', () => {
    expect(getPrimerStyles).toBe(primerStylesheet);
  });

  it('keeps the Propose fix action above the sticky full-view table filter row', () => {
    const css = primerStylesheet();
    expect(css).toContain('.semantic-prompt-view > .semantic-prompt-action{z-index:3}');
    expect(css).toContain('.semantic-prompt-view:has(> .semantic-prompt-action) .table-filter{padding-inline-end:72px}');
  });

  it('does not hide the pinned full-view table when only a supplemental disclosure follows it', () => {
    const css = primerStylesheet();
    expect(css).toContain(':has(~ .custom-view[data-view-layout="full-view"]:not(.view-disclosure)){display:none}');
    expect(css).not.toContain(':has(~ .custom-view[data-view-layout="full-view"]){display:none}');
  });

  it('composes style sections in cascade order with global overrides last', () => {
    const css = primerStylesheet();
    const selectors = [
      ':root{',
      '.app-shell{',
      '.dashboard-pages{',
      '.chart-widget{',
      '.metric-link a, .custom-table a{',
      '.notifications-inbox{',
      'main.dashboard-prototype:has(.dashboard-overview-page:not([hidden])){',
      '.dashboard-next-work-page .custom-view-grid{',
      'table{',
      '@media (min-width:701px) and (max-width:900px){',
      '@media (prefers-reduced-motion:reduce){html{',
      '@media (forced-colors:active){',
      '@media print{'
    ];
    let previousIndex = -1;
    for (const selector of selectors) {
      const index = css.indexOf(selector, previousIndex + 1);
      expect(index, selector).toBeGreaterThan(previousIndex);
      previousIndex = index;
    }
  });

  it('keeps notification-only styles independent of the Primer shell', () => {
    const css = notificationStylesheet();

    expect(css).toContain('.dashboard-notifications{');
    expect(css).toContain('.dashboard-notification-toggle[aria-expanded="true"]');
    expect(css).toContain('@media (max-width:700px){');
    expect(css).toContain('@media (prefers-reduced-motion:reduce){');
    expect(css).not.toContain('.app-shell');
    expect(primerStylesheet()).not.toContain('.dashboard-notifications{');
  });

  it('keeps the notification region box fixed so stacking notifications does not shift layout', () => {
    const css = notificationStylesheet();
    const rule = css.match(/\.dashboard-notifications\{([^}]*)\}/)?.[1] ?? '';

    expect(rule).toContain('top:16px');
    expect(rule).toContain('bottom:16px');
    expect(rule).toContain('flex-direction:column-reverse');
    expect(rule).toContain('pointer-events:none');
  });

  it('preserves quoted content and fonts when minifying composed styles', () => {
    const css = primerStylesheet();

    expect(css).toContain('"Segoe UI"');
    expect(css).toContain('content:"Hide details"');
    expect(css).not.toContain('@@CSS_STR_');
    expect(notificationStylesheet()).not.toContain('@@CSS_STR_');
  });
});
