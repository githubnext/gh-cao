// @vitest-environment jsdom
import { afterEach, beforeEach, expect, it } from 'vitest';
import { renderUiElement } from '../../src/components/ui-elements.js';
import { configureSourceLoader, publishSource, resetSourceStore } from '../../src/source-store.js';
import { dashboardViewAliasName } from '../../src/data/queries/view-payload-compiler.js';
import { bindFactorySources } from '../../src/components/factory-elements.js';

/** @type {import('../../src/presenter.js').SourceMetadata} */
const metadata = {
  'source-id': 'fixture',
  'source-kind': 'fixture',
  'as-of': '2026-09-11T12:00:00Z',
  'retrieved-at': '2026-09-11T12:00:00Z',
  availability: 'available',
  completeness: 'complete',
  freshness: 'unknown'
};

/** @param {string} name @param {Record<string, unknown>[]} rows @param {Partial<import('../../src/presenter.js').SourceMetadata>} [metadataOverride] */
function source(name, rows, metadataOverride = {}) {
  return { source: name, rows, metadata: { ...metadata, ...metadataOverride } };
}

const rhythm = {
  days: ['Mon', 'Tue', 'Wed', 'Thu', 'Fri', 'Sat', 'Sun'].map((label, index) => ({
    label,
    date: `2026-09-${String(7 + index).padStart(2, '0')}`,
    current: index === 2 ? 2 : 0,
    previous: index === 2 ? 1 : 0,
    reached: index < 3
  }))
};

beforeEach(resetSourceStore);
afterEach(resetSourceStore);

/**
 * @param {'factory-header'|'factory-floor'|'link-button-list'} element
 * @param {Record<string, import('../../src/presenter.js').LogicalSourceInput>} sources
 * @param {Record<string, unknown>} [elementConfig]
 * @returns {import('../../src/components/ui-elements.js').ElementRenderContext}
 */
function context(element, sources, elementConfig) {
  return {
    pageId: 'overview',
    viewId: element === 'factory-header' ? 'overview-header' : element === 'factory-floor' ? 'overview-floor' : 'overview-campaigns',
    viewIndex: element === 'factory-header' ? 0 : element === 'factory-floor' ? 1 : 2,
    title: element === 'factory-header' ? 'How are we doing?' : element === 'factory-floor' ? 'Campaign overview' : 'Campaigns',
    sourceNames: Object.keys(sources),
    sources,
    elementConfig,
    contextDetails: [],
    headingTag: /** @type {const} */ ('h3')
  };
}

it('preserves newer subscribed data when a lazy element binds an older snapshot', () => {
  const name = 'workflows';
  const request = { pageId: 'campaign', viewId: 'campaign-route', viewIndex: 0, sourceNames: [name] };
  const bindingKey = dashboardViewAliasName(request.pageId, { id: request.viewId }, 0, name, 0);
  const newer = source(name, [{ workflow: 'newer' }]);
  publishSource(name, newer, bindingKey);
  const bindings = bindFactorySources({ [name]: source(name, [{ workflow: 'older' }]) }, [name],
    request, { requestMissingSources: false, preserveSubscribedSources: true });
  expect(bindings[name].source()).toBe(newer);
  expect(bindings[name].rows()).toEqual([{ workflow: 'newer' }]);
});

it('renders campaign shortcuts through the reusable link button list', () => {
  const rendered = renderUiElement('link-button-list', {
    ...context('link-button-list', {
    'overview-campaign-links': source('overview-campaign-links', [
      {
        campaign: 'aw-doctor',
        'campaign-name': 'AW Doctor',
        'campaign-icon': 'gear',
        'disabled-label': 'Disabled',
        'problem-indicator': 'alert',
        'problem-indicator-label': 'Current failing workflow or target partitions: 2',
        'campaign-dashboard-link': {
          'dashboard-href': '#page-campaign-insights?campaign=aw-doctor',
          'dashboard-label': 'View AW Doctor campaign dashboard'
        }
      },
      {
        campaign: 'dependabot',
        'campaign-name': 'Dependabot',
        'campaign-icon': 'dependabot',
        'disabled-label': '',
        'campaign-dashboard-link': {
          'dashboard-href': '#page-campaign-insights?campaign=dependabot',
          'dashboard-label': 'View Dependabot campaign dashboard'
        }
      }
    ])
    }),
    elementConfig: {
      'label-field': 'campaign-name',
      'label-badge-field': 'disabled-label',
      'link-field': 'campaign-dashboard-link',
      'icon-field': 'campaign-icon',
      'fallback-icon': 'goal',
      'indicator-field': 'problem-indicator',
      'indicator-label-field': 'problem-indicator-label'
    }
  });

  expect(rendered?.querySelectorAll('.link-button-list-item')).toHaveLength(2);
  expect(rendered?.querySelector('.link-button-list-item a')?.getAttribute('href'))
    .toBe('#page-campaign-insights?campaign=aw-doctor');
  expect(rendered?.querySelector('.link-button-list-item a')?.getAttribute('aria-label'))
    .toBe('View AW Doctor campaign dashboard');
  expect(rendered?.querySelector('.link-button-list-item a')?.getAttribute('data-route-title'))
    .toBe('AW Doctor');
  expect(rendered?.querySelector('.link-button-list-item a')?.getAttribute('data-nav-page-id'))
    .toBe('campaign-insights');
  expect(rendered?.querySelector('.link-button-list-indicator')?.getAttribute('aria-label'))
    .toBe('Current failing workflow or target partitions: 2');
  expect(rendered?.querySelector('.link-button-list-indicator .octicon-alert')).not.toBeNull();
  expect(rendered?.querySelector('.link-button-list-item .link-button-list-label-badge')?.textContent).toBe('Disabled');
  expect(rendered?.querySelectorAll('.link-button-list-label-badge:not([hidden])')).toHaveLength(1);
});

it('updates disabled labels on refreshed campaign rows without replacing their links', () => {
  const name = 'overview-campaign-links';
  const row = {
    campaign: 'aw-doctor',
    'campaign-name': 'AW Doctor',
    'campaign-dashboard-link': {
      'dashboard-href': '#page-campaign-insights?campaign=aw-doctor',
      'dashboard-label': 'View AW Doctor campaign dashboard'
    }
  };
  const rendered = renderUiElement('link-button-list', context('link-button-list', {
    [name]: source(name, [row])
  }, {
    'label-field': 'campaign-name',
    'label-badge-field': 'disabled-label',
    'link-field': 'campaign-dashboard-link'
  }));
  const link = rendered?.querySelector('.link-button-list-item a');
  const badge = rendered?.querySelector('.link-button-list-label-badge');
  const bindingKey = dashboardViewAliasName('overview', { id: 'overview-campaigns' }, 2, name, 0);

  expect(badge?.hasAttribute('hidden')).toBe(true);
  publishSource(name, source(name, [{ ...row, 'disabled-label': 'Disabled' }]), bindingKey);
  expect(badge?.textContent).toBe('Disabled');
  expect(badge?.hasAttribute('hidden')).toBe(false);
  expect(rendered?.querySelector('.link-button-list-item a')).toBe(link);

  publishSource(name, source(name, [row]), bindingKey);
  expect(badge?.hasAttribute('hidden')).toBe(true);
  expect(rendered?.querySelector('.link-button-list-item a')).toBe(link);
});

it('keeps link nodes stable across refreshed link button list rows and stops after detachment', async () => {
  const name = 'overview-campaign-links';
  const row = (/** @type {string} */ id) => ({
    'campaign-name': id,
    'campaign-dashboard-link': {
      'dashboard-href': `#page-campaign-insights?campaign=${id}`,
      'dashboard-label': `View ${id}`
    }
  });
  const rendered = /** @type {HTMLElement} */ (renderUiElement('link-button-list', context('link-button-list', {
    [name]: source(name, [row('alpha'), row('beta')])
  }, { 'label-field': 'campaign-name', 'link-field': 'campaign-dashboard-link' })));
  document.body.append(rendered);
  const bindingKey = dashboardViewAliasName('overview', { id: 'overview-campaigns' }, 2, name, 0);
  const [alpha, beta] = Array.from(rendered.querySelectorAll('.link-button-list-item a'));

  publishSource(name, source(name, [row('beta'), row('gamma'), row('alpha')]), bindingKey);
  const refreshed = Array.from(rendered.querySelectorAll('.link-button-list-item a'));
  expect(refreshed.map((link) => link.getAttribute('data-route-title'))).toEqual(['beta', 'gamma', 'alpha']);
  expect(refreshed[0]).toBe(beta);
  expect(refreshed[2]).toBe(alpha);

  publishSource(name, source(name, [row('gamma')]), bindingKey);
  expect(rendered.querySelectorAll('.link-button-list-item')).toHaveLength(1);
  expect(alpha.isConnected).toBe(false);

  publishSource(name, source(name, []), bindingKey);
  expect(rendered.querySelectorAll('.link-button-list-item')).toHaveLength(0);
  expect(/** @type {HTMLElement} */ (rendered.querySelector('.link-button-list-empty')).hidden).toBe(false);

  rendered.remove();
  await Promise.resolve();
  publishSource(name, source(name, [row('late')]), bindingKey);
  expect(rendered.querySelectorAll('.link-button-list-item')).toHaveLength(0);
});

it('renders a link button list skeleton until its source resolves', async () => {
  /** @type {(value: import('../../src/presenter.js').LogicalSourceInput) => void} */
  let resolveSource = () => {};
  configureSourceLoader(() => new Promise((resolve) => {
    resolveSource = resolve;
  }));

  const rendered = renderUiElement('link-button-list', context('link-button-list', {}));
  const skeleton = /** @type {HTMLElement | null} */ (rendered?.querySelector('.link-button-list-skeleton'));

  expect(rendered?.hasAttribute('aria-busy')).toBe(true);
  expect(skeleton?.hidden).toBe(false);
  expect(skeleton?.getAttribute('aria-hidden')).toBe('true');
  expect(skeleton?.querySelectorAll('.link-button-list-skeleton-row')).toHaveLength(3);
  expect(rendered?.querySelector('ul')?.hidden).toBe(true);

  resolveSource(source('overview-campaign-links', [{
    'campaign-name': 'AW Doctor',
    'campaign-dashboard-link': { 'dashboard-href': '#page-campaign-aw-doctor' }
  }]));
  await Promise.resolve();
  await Promise.resolve();

  expect(rendered?.hasAttribute('aria-busy')).toBe(false);
  expect(skeleton?.hidden).toBe(true);
  expect(rendered?.querySelector('ul')?.hidden).toBe(false);
  expect(rendered?.querySelectorAll('.link-button-list-item')).toHaveLength(1);
});

it('renders the factory header from only its declared JSON sources', () => {
  const rendered = renderUiElement('factory-header', context('factory-header', {
    'overview-header-presentation': source('overview-header-presentation', [{ heading: 'Your factory is delivering value.' }]),
    'overview-rhythm': source('overview-rhythm', [{ rhythm }])
  }));

  expect(rendered?.classList.contains('factory-intro')).toBe(true);
  expect(rendered?.querySelector('.factory-running')).toBeNull();
  expect(rendered?.querySelector('h2')?.textContent).toBe('Your factory is delivering value.');
  expect(rendered?.querySelector('.factory-intro-copy > p')?.hasAttribute('hidden')).toBe(true);
  expect(rendered?.querySelectorAll('.factory-rhythm-day')).toHaveLength(7);
});

it('rebinds the factory header to differently named sources through config.sources', () => {
  const rendered = renderUiElement('factory-header', context('factory-header', {
    'custom-presentation': source('custom-presentation', [{ heading: 'Custom campaign status.' }]),
    'custom-rhythm': source('custom-rhythm', [{ rhythm }])
  }, {
    sources: { presentation: 'custom-presentation', rhythm: 'custom-rhythm' }
  }));

  expect(rendered?.querySelector('h2')?.textContent).toBe('Custom campaign status.');
  expect(rendered?.querySelectorAll('.factory-rhythm-day')).toHaveLength(7);
});

it('refreshes restored counters independently and keeps missing evidence unavailable', () => {
  const issueName = 'overview-issue-station';
  const valueName = 'overview-value-station';
  const rendered = renderUiElement('factory-floor', context('factory-floor', {
    [issueName]: source(issueName, [{ value: 5, detail: 'Retained safe outputs', description: '5 retained issues and pull requests' }]),
    [valueName]: source(valueName, [], { availability: 'unavailable' })
  }, { stations: ['issues', 'value-gains'] }));
  if (!rendered) throw new Error('Factory floor must render its declared counters.');
  document.body.append(rendered);
  const stations = rendered.querySelectorAll('.factory-station');
  expect(stations[0].querySelector('strong')?.textContent).toBe('5');
  expect(stations[1].querySelector('strong')?.textContent).toBe('Unavailable');
  expect(stations[1].querySelector('strong a')).toBeNull();
  const key = dashboardViewAliasName('overview', { id: 'overview-floor' }, 1, valueName, 1);
  publishSource(valueName, source(valueName, [{
    value: 0, detail: 'Observed grader results', description: '0 observed grader results, not verified improvements'
  }]), key);
  expect(stations[0].querySelector('strong')?.textContent).toBe('5');
  expect(stations[1].querySelector('strong')?.textContent).toBe('0');
  expect(stations[1].querySelector('strong a')?.getAttribute('href')).toBe('#page-graders');
  expect(rendered.getAttribute('aria-label')).toContain('not verified improvements');
  publishSource(valueName, source(valueName, [{ value: 12 }]), key);
  expect(stations[1].querySelector('strong')?.textContent).toBe('12');
  rendered.remove();
});

it('renders the factory floor from its independent JSON view and configuration', () => {
  const rendered = renderUiElement('factory-floor', context('factory-floor', {
    'overview-factory-station': source('overview-factory-station', [{
      value: 1,
      'display-value': '100%',
      detail: '2/2 healthy workflows',
      description: '100% factory health',
      active: true
    }]),
    'overview-repository-station': source('overview-repository-station', [{
      value: 0.5,
      'display-value': '50%',
      detail: '3/6 repositories reached',
      description: '50% average repository coverage'
    }])
  }, {
    animate: 'number',
    stations: ['campaigns', 'repositories']
  }));

  expect(rendered?.classList.contains('factory-floor-active')).toBe(true);
  expect([...rendered?.querySelectorAll('.factory-station') ?? []].map((station) => station.textContent)).toEqual([
    'Factory health100%2/2 healthy workflows',
    'Repository coverage50%3/6 repositories reached'
  ]);
  expect(rendered?.querySelector('.factory-station:nth-child(1) strong .metric-number-animated')).not.toBeNull();
  expect(rendered?.getAttribute('aria-label')).toContain('50% average repository coverage');
});

it('keeps unavailable registered repository evidence distinct from zero', () => {
  const rendered = renderUiElement('factory-floor', context('factory-floor', {
    'overview-factory-station': source('overview-factory-station', [{
      value: 0,
      'display-value': '0%',
      detail: '0/0 healthy workflows',
      description: '0% factory health'
    }]),
    'overview-repository-station': source('overview-repository-station', [], { availability: 'unavailable' })
  }, { stations: ['campaigns', 'repositories'] }));

  expect(rendered?.querySelector('.factory-station:nth-child(2)')?.textContent).toBe('Repository coverageUnavailable0/0 repositories reached');
  expect(rendered?.querySelector('.factory-station:nth-child(2) strong a')).toBeNull();
  expect(rendered?.getAttribute('aria-label')).toContain('Repository coverage unavailable');
});

it('rebinds the factory floor to differently named sources through config.sources', () => {
  const rendered = renderUiElement('factory-floor', context('factory-floor', {
    'custom-campaign-station': source('custom-campaign-station', [{
      value: 0.75,
      'display-value': '75%',
      detail: '3/4 healthy workflows',
      description: '75% factory health'
    }])
  }, {
    stations: ['campaigns'],
    sources: { campaigns: 'custom-campaign-station' }
  }));

  expect(rendered?.querySelector('.factory-station')?.textContent).toBe('Factory health75%3/4 healthy workflows');
});

it('renders both elements immediately and updates only widgets whose query resolves', async () => {
  /** @type {Array<{ name: string, pageId?: string, viewId?: string }>} */
  const requests = [];
  /** @type {Map<string, (value: import('../../src/presenter.js').LogicalSourceInput) => void>} */
  const resolvers = new Map();
  configureSourceLoader((name, options) => {
    requests.push({ name, pageId: options?.pageId, viewId: options?.viewId });
    return new Promise((resolve) => resolvers.set(`${options?.viewId}:${name}`, resolve));
  });

  const header = renderUiElement('factory-header', context('factory-header', {}));
  const floor = renderUiElement('factory-floor', context('factory-floor', {}));
  floor?.classList.add('custom-view');

  expect(header?.classList.contains('factory-intro')).toBe(true);
  expect(header?.querySelector('.factory-heading-pending')).not.toBeNull();
  expect(header?.querySelector('.factory-rhythm-pending')).not.toBeNull();
  expect(floor?.classList.contains('factory-floor')).toBe(true);
  expect(floor?.querySelectorAll('.factory-station-pending')).toHaveLength(2);
  expect(requests.map(({ name }) => name)).toEqual([
    'overview-header-presentation',
    'overview-rhythm',
    'overview-factory-station',
    'overview-repository-station'
  ]);
  expect(requests.every(({ pageId }) => pageId === 'overview')).toBe(true);

  const campaignStation = source('overview-factory-station', [{
    value: 0.75,
    'display-value': '75%',
    detail: '3/4 healthy workflows',
    description: '75% factory health',
    active: true
  }]);
  resolvers.get('overview-floor:overview-factory-station')?.(campaignStation);
  await Promise.resolve();
  await Promise.resolve();

  expect(header?.querySelector('.factory-running')).toBeNull();
  expect(floor?.querySelector('.factory-station:nth-child(1)')?.textContent).toBe('Factory health75%3/4 healthy workflows');
  expect(floor?.querySelector('.factory-station:nth-child(1)')?.classList.contains('factory-station-pending')).toBe(false);
  expect(floor?.querySelector('.factory-station:nth-child(2)')?.classList.contains('factory-station-pending')).toBe(true);
  expect(floor?.classList.contains('custom-view')).toBe(true);
});

it('stops updating an element after its rendered root is removed', async () => {
  const first = renderUiElement('factory-header', context('factory-header', {
    'overview-header-presentation': source('overview-header-presentation', [{ heading: 'First status' }]),
    'overview-rhythm': source('overview-rhythm', [{ rhythm }])
  }));
  if (!first) throw new Error('Expected the factory header element.');
  document.body.append(first);
  first.remove();
  await new Promise((resolve) => setTimeout(resolve, 0));
  renderUiElement('factory-header', context('factory-header', {
    'overview-header-presentation': source('overview-header-presentation', [{ heading: 'Second status' }]),
    'overview-rhythm': source('overview-rhythm', [{ rhythm }])
  }));

  expect(first.querySelector('h2')?.textContent).toBe('First status');
  expect(first.querySelector('.factory-running')).toBeNull();
});
