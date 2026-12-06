// @vitest-environment jsdom
import { afterEach, describe, expect, it, vi } from 'vitest';
import { externalAnchorAttrs, findFirstLink, findLink, renderExternalLink, renderExternalLinkOrFallback, renderLinkedValue, renderOutcomeLink, renderSafeLink, renderWorkflowRunLink, resolveTitleLink } from '../../src/components/link-content.js';

describe('link content helpers', () => {
  afterEach(() => vi.unstubAllGlobals());

  it.each([
    ['iPhone', { userAgent: 'Mozilla/5.0 (iPhone; CPU iPhone OS 18_0 like Mac OS X)' }, '_self'],
    ['iPad', { userAgent: 'Mozilla/5.0 (iPad; CPU OS 18_0 like Mac OS X)' }, '_self'],
    ['desktop-mode iPad', { userAgent: 'Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15)', maxTouchPoints: 5 }, '_self'],
    ['Android phone', { userAgent: 'Mozilla/5.0 (Linux; Android 15) Mobile' }, '_self'],
    ['Android tablet', { userAgent: 'Mozilla/5.0 (Linux; Android 15)', userAgentData: { mobile: false } }, '_self'],
    ['mobile client hint', { userAgent: '', userAgentData: { mobile: true } }, '_self'],
    ['Mac desktop', { userAgent: 'Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15)', maxTouchPoints: 0 }, '_blank'],
    ['Windows touchscreen', { userAgent: 'Mozilla/5.0 (Windows NT 10.0; Win64; x64)', maxTouchPoints: 10 }, '_blank'],
    ['Linux desktop', { userAgent: 'Mozilla/5.0 (X11; Linux x86_64)', userAgentData: { mobile: false } }, '_blank'],
    ['unknown device', { userAgent: '' }, '_blank'],
    ['no navigator', undefined, '_blank']
  ])('uses device-aware GitHub navigation on %s', (_device, browser, target) => {
    vi.stubGlobal('navigator', browser);
    const href = 'https://github.com/octo-org/platform/pull/42?diff=split#discussion_r123';
    expect(externalAnchorAttrs(href, 'Review pull request')).toEqual({
      href, target, rel: 'noopener noreferrer', 'aria-label': 'Review pull request'
    });
  });

  it('applies mobile navigation to every shared link renderer without rewriting deep links', () => {
    vi.stubGlobal('navigator', { userAgent: 'iPhone' });
    const link = { href: 'https://github.com/octo-org/platform/issues/42#issuecomment-123', label: 'Issue 42' };
    const anchors = [
      renderExternalLink(link),
      renderSafeLink('Review', link),
      renderLinkedValue('Issue', link),
      renderWorkflowRunLink({ 'run-link': link }, '42'),
      renderExternalLinkOrFallback(link)
    ];
    for (const anchor of anchors) {
      const element = /** @type {HTMLElement} */ (anchor);
      expect(element.getAttribute('href')).toBe(link.href);
      expect(element.getAttribute('target')).toBe('_self');
      expect(element.getAttribute('rel')).toBe('noopener noreferrer');
    }
  });

  it.each([
    'https://contoso.com/issues/42',
    'https://github.contoso.com/issues/42',
    'https://github.com.contoso.com/issues/42',
    'https://gist.github.com/octo/42',
    'https://github.com:8443/octo/repo',
    'https://github.com@evil.example/issues/42',
    'http://github.com/octo/repo',
    'github://github.com/octo/repo',
    'not a URL'
  ])('does not apply mobile app handling to %s', (href) => {
    vi.stubGlobal('navigator', { userAgent: 'Android' });
    expect(externalAnchorAttrs(href, 'Link').target).toBe('_blank');
  });

  it('preserves internal dashboard navigation on mobile', () => {
    vi.stubGlobal('navigator', { userAgent: 'iPhone' });
    const anchor = renderExternalLink({ href: '#page-outcome-detail?outcome=issue%2F42', label: 'Issue' });
    expect(anchor.getAttribute('href')).toBe('#page-outcome-detail?outcome=issue%2F42');
    expect(anchor.getAttribute('target')).toBeNull();
    expect(anchor.getAttribute('rel')).toBeNull();
  });

  it('renderSafeLink renders a plain-text fallback and an internal or external anchor', () => {
    expect(renderSafeLink('Summary', null)).toBe('Summary');

    const internal = /** @type {HTMLElement} */ (renderSafeLink('Detail', {
      href: '#page-workflow-detail?workflow=demo',
      label: 'Open workflow detail'
    }));
    expect(internal.getAttribute('target')).toBeNull();
    expect(internal.getAttribute('rel')).toBeNull();
    expect(internal.getAttribute('aria-label')).toBe('Open workflow detail');

    const external = /** @type {HTMLElement} */ (renderSafeLink('Run 4', {
      href: 'https://contoso.com/run/4',
      label: 'Run 4'
    }));
    expect(external.getAttribute('target')).toBe('_blank');
    expect(external.getAttribute('rel')).toBe('noopener noreferrer');
  });

  it('DLS-SAFE-004 finds only safe https links with non-empty labels', () => {
    expect(findLink({ link: { href: 'https://contoso.com/run/4', label: 'Run 4' } }, 'link')).toEqual({
      href: 'https://contoso.com/run/4',
      label: 'Run 4'
    });
    expect(findLink({ link: { href: 'https://user:secret@contoso.com/run/1', label: 'Credentialed Run' } }, 'link')).toBeNull();
    expect(findLink({ link: { href: 'ftp://contoso.com/run/2', label: 'FTP Run' } }, 'link')).toBeNull();
    expect(findLink({ link: { href: 'https://contoso.com/run/3', label: '   ' } }, 'link')).toBeNull();
    expect(findLink({ link: 'https://contoso.com/run/4' }, 'link')).toBeNull();
  });

  it('DLS-SAFE-004 returns the first available safe link from a row collection', () => {
    const link = findFirstLink([
      { link: { href: 'ftp://contoso.com/run/2', label: 'FTP Run' } },
      { link: { href: 'https://contoso.com/run/4', label: 'Run 4' } },
      { link: { href: 'https://contoso.com/run/5', label: 'Run 5' } }
    ], 'link');

    expect(link).toEqual({ href: 'https://contoso.com/run/4', label: 'Run 4' });
  });

  it('uses a presentation-only dashboard route while retaining the external repository href', () => {
    const link = findLink({
      'repository-link': {
        href: 'https://github.com/octo-org/platform',
        label: 'View octo-org/platform on GitHub',
        'dashboard-href': '#page-repository-detail?repository=octo-org%2Fplatform',
        'dashboard-label': 'View octo-org/platform repository dashboard'
      }
    }, 'repository-link');

    expect(link).toEqual({
      href: '#page-repository-detail?repository=octo-org%2Fplatform',
      label: 'View octo-org/platform repository dashboard',
      externalHref: 'https://github.com/octo-org/platform'
    });
    const anchor = renderExternalLink(/** @type {NonNullable<typeof link>} */ (link));
    expect(anchor.getAttribute('target')).toBeNull();
    expect(anchor.getAttribute('rel')).toBeNull();
    expect(anchor.querySelector('.octicon-external-link')).toBeNull();
  });

  it('uses a presentation-only dashboard route when no external target is available', () => {
    expect(findLink({
      'campaign-link': {
        'dashboard-href': '#page-campaign-insights?campaign=aw-doctor',
        'dashboard-label': 'View AW Doctor campaign dashboard'
      }
    }, 'campaign-link')).toEqual({
      href: '#page-campaign-insights?campaign=aw-doctor',
      label: 'View AW Doctor campaign dashboard'
    });
  });

  it('DLS-SAFE-010 renders labeled external links and optional linked value content', () => {
    const link = { href: 'https://contoso.com/run/4', label: 'Run 4' };
    const anchor = renderExternalLink(link);
    const linkedValue = /** @type {HTMLElement} */ (renderLinkedValue('Summary', link));
    const plainValue = renderLinkedValue('Summary', null);

    expect(anchor.getAttribute('href')).toBe('https://contoso.com/run/4');
    expect(anchor.getAttribute('target')).toBe('_blank');
    expect(anchor.getAttribute('rel')).toBe('noopener noreferrer');
    expect(anchor.getAttribute('aria-label')).toBe('Run 4');
    expect(anchor.textContent).toBe('Run 4');
    expect(anchor.children).toHaveLength(0);
    expect(linkedValue).toBeInstanceOf(HTMLElement);
    expect(linkedValue.textContent).toBe('Summary');
    expect(linkedValue.getAttribute('href')).toBe('https://contoso.com/run/4');
    expect(linkedValue.getAttribute('aria-label')).toBe('Run 4');
    expect(plainValue).toBe('Summary');
  });

  it('builds shared external anchor attributes for raw href/label pairs', () => {
    const attrs = externalAnchorAttrs('https://github.com/octo-org/platform', 'View source');

    expect(attrs).toEqual({
      href: 'https://github.com/octo-org/platform',
      target: '_blank',
      rel: 'noopener noreferrer',
      'aria-label': 'View source'
    });
  });

  it('renders workflow run labels as safe external links with a plain-text fallback', () => {    const linked = /** @type {HTMLElement} */ (renderWorkflowRunLink({
      'run-link': {
        href: 'https://github.com/githubnext/gh-cao/actions/runs/42',
        label: 'Run 42'
      }
    }, '42'));

    expect(linked.getAttribute('href')).toBe('https://github.com/githubnext/gh-cao/actions/runs/42');
    expect(linked.getAttribute('target')).toBe('_blank');
    expect(linked.getAttribute('rel')).toBe('noopener noreferrer');
    expect(linked.getAttribute('aria-label')).toBe('Run 42');
    expect(linked.textContent).toBe('42');
    expect(renderWorkflowRunLink({}, 'Unavailable')).toBe('Unavailable');
  });

  it('resolves a JSON-configured compact title link for issue and run identifiers', () => {
    const row = {
      run: '42',
      'run-link': {
        href: 'https://github.com/githubnext/gh-cao/actions/runs/42',
        label: 'Run 42'
      }
    };
    expect(resolveTitleLink(row, {
      'href-field': 'run-link',
      'identifier-field': 'run'
    })).toEqual({
      href: 'https://github.com/githubnext/gh-cao/actions/runs/42',
      label: 'Open #42 on GitHub'
    });
    expect(resolveTitleLink(row, {
      'href-field': 'run-link',
      'identifier-field': 'missing'
    })).toBeNull();
  });

  it('renders durable-output titles as encoded dashboard links with a plain-text fallback', () => {
    const linked = /** @type {HTMLElement} */ (renderOutcomeLink({ 'safe-output': 'issue/42' }, 'Issue 42'));

    expect(linked.getAttribute('href')).toBe('#page-outcome-detail?outcome=issue%2F42');
    expect(linked.textContent).toBe('Issue 42');
    expect(renderOutcomeLink({}, 'Unavailable')).toBe('Unavailable');
  });

  it('renderExternalLinkOrFallback renders a labeled external link or falls back when no link exists', () => {
    const link = { href: 'https://contoso.com/run/4', label: 'Run 4' };

    const withOverride = /** @type {HTMLElement} */ (renderExternalLinkOrFallback(link, 'View run'));
    expect(withOverride.getAttribute('aria-label')).toBe('View run');
    expect(withOverride.textContent).toContain('View run');

    const withoutOverride = /** @type {HTMLElement} */ (renderExternalLinkOrFallback(link));
    expect(withoutOverride.getAttribute('aria-label')).toBe('Run 4');

    expect(renderExternalLinkOrFallback(null, 'View run', 'Unavailable')).toBe('Unavailable');
    expect(renderExternalLinkOrFallback(null)).toBeNull();
  });
});
