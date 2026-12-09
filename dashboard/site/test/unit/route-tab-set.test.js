// @vitest-environment jsdom
import { describe, expect, it } from 'vitest';
import { renderRouteTabSet } from '../../src/components/route-tab-set.js';
import { renderPageTabs } from '../../src/components/route-tabs.js';

describe('renderRouteTabSet', () => {
  it('renders a reusable tab set with one current tab', () => {
    const rendered = renderRouteTabSet({
      className: 'route-tabs',
      ariaLabel: 'Reusable route tabs',
      currentTab: 'reports',
      tabs: [
        {
          id: 'insights',
          label: 'Insights',
          icon: 'graph',
          href: '#page-insights',
          routeTitle: 'Dependabot',
          routeDescription: 'Operational activity for the Dependabot campaign.'
        },
        { id: 'reports', label: 'Reports', icon: 'issue', href: '#page-reports' }
      ]
    });

    expect(rendered.getAttribute('aria-label')).toBe('Reusable route tabs');
    expect(rendered.dataset.routeTabsCurrent).toBe('reports');
    expect(rendered.querySelector('[aria-current="page"]')?.textContent).toBe('Reports');
    expect([...rendered.querySelectorAll('a')].map((link) => link.getAttribute('href'))).toEqual([
      '#page-insights',
      '#page-reports'
    ]);
    expect([...rendered.querySelectorAll('a')].map((link) => link.getAttribute('data-nav-page-id'))).toEqual([
      'insights',
      'reports'
    ]);
    expect(rendered.querySelector('a')?.dataset).toMatchObject({
      routeTitle: 'Dependabot',
      routeDescription: 'Operational activity for the Dependabot campaign.'
    });

  });
});

describe('renderPageTabs', () => {
  it('renders a declarative tab without requiring a route value', () => {
    const rendered = renderPageTabs({
      currentTab: 'usage',
      tabs: [{ id: 'usage', label: 'Usage', icon: 'graph', page: 'usage' }]
    });
    expect(rendered.querySelector('[aria-current="page"]')?.textContent).toBe('Usage');
    expect(rendered.querySelector('a')?.getAttribute('href')).toBe('#page-usage');
  });
});
