import { beforeEach, describe, expect, it, vi } from 'vitest';
import { createNotificationService } from '../../src/notification-service.js';
import { publishWorkerNotification } from '../../src/ingestion-progress.js';

describe('dashboard notification service', () => {
  beforeEach(() => {
    document.body.replaceChildren();
    vi.useFakeTimers();
  });

  it('publishes accessible notifications and removes them after their duration', () => {
    const service = createNotificationService(document);
    service.publish({ message: 'Dashboard refreshed.', tone: 'success', duration: 1000 });

    const notification = document.querySelector('.dashboard-notification');
    expect(notification?.querySelector('.dashboard-notification-message')?.getAttribute('role')).toBe('status');
    expect(notification?.querySelector('.dashboard-notification-message')?.textContent).toBe('Dashboard refreshed.');
    expect(notification?.classList.contains('dashboard-notification-success')).toBe(true);

    vi.advanceTimersByTime(1180);
    expect(document.querySelector('.dashboard-notification')).toBeNull();
  });

  it('supports persistent actionable notifications and updates them in place', () => {
    const service = createNotificationService(document);
    const action = vi.fn();
    const handle = service.publish({
      message: 'Data processing is slow.',
      duration: 0,
      action: { label: 'Cancel', run: action }
    });
    const notification = document.querySelector('.dashboard-notification');
    expect(notification).not.toBeNull();
    if (!notification) throw new Error('Notification was not rendered.');

    /** @type {HTMLButtonElement} */ (notification.querySelector('button')).click();
    expect(action).toHaveBeenCalledTimes(1);

    handle.update({ message: 'Cancelling…', tone: 'warning', duration: 0 });
    expect(notification?.querySelector('.dashboard-notification-message')?.textContent).toBe('Cancelling…');
    expect(notification?.classList.contains('dashboard-notification-warning')).toBe(true);
    expect(notification?.querySelector('.dashboard-notification-action')).toBeNull();
  });

  it('links the message to a dashboard page and preserves the link on updates', () => {
    const service = createNotificationService(document);
    const handle = service.publish({ message: 'Upgrade complete.', href: '#page-commands', tone: 'success', duration: 0 });
    const link = /** @type {HTMLAnchorElement} */ (document.querySelector('.dashboard-notification-message a'));
    expect(link.textContent).toBe('Upgrade complete.');
    expect(link.getAttribute('href')).toBe('#page-commands');
    expect(link.parentElement?.getAttribute('role')).toBe('status');
    link.focus();
    handle.update({ message: 'Review commands.', href: '#page-commands', duration: 0 });
    expect(document.querySelector('.dashboard-notification-message a')).toBe(link);
    expect(document.activeElement).toBe(link);
    expect(link.textContent).toBe('Review commands.');
    handle.update({ message: 'Plain message.', duration: 0 });
    expect(document.querySelector('.dashboard-notification-message a')).toBeNull();
    expect(document.querySelector('.dashboard-notification-message')?.textContent).toBe('Plain message.');
  });

  it.each(['javascript:alert(1)', 'https://contoso.com', '#page-commands" onclick="alert(1)'])('rejects unsafe notification links %s', (href) => {
    const service = createNotificationService(document);
    expect(() => service.publish({ message: 'Upgrade complete.', href })).toThrow('dashboard page');
    expect(document.querySelector('.dashboard-notification')).toBeNull();
  });

  it('does not nest message links inside expandable notification buttons', () => {
    const service = createNotificationService(document);
    expect(() => service.publish({
      message: 'Upgrade complete.', href: '#page-commands', details: ['Done.']
    })).toThrow('cannot contain expandable details');
  });

  it('expands, updates, and collapses a bounded progress history', () => {
    const service = createNotificationService(document);
    const handle = service.publish({
      message: 'Storing data...',
      icon: 'download',
      detailsSubtitle: 'A local copy is being downloaded in this browser.',
      duration: 0,
      details: Array.from({ length: 105 }, (_, index) => `Step ${index + 1}`)
    });

    const toggle = /** @type {HTMLButtonElement} */ (
      document.querySelector('.dashboard-notification-toggle')
    );
    const details = /** @type {HTMLUListElement} */ (
      document.querySelector('.dashboard-notification-details')
    );

    expect(toggle.getAttribute('aria-expanded')).toBe('false');
    expect(toggle.querySelector('.octicon-download')).not.toBeNull();
    expect(details.hidden).toBe(true);
    expect(details.children).toHaveLength(100);
    expect(details.firstElementChild?.textContent).toBe('Step 6');
    const subtitle = /** @type {HTMLParagraphElement} */ (
      document.querySelector('.dashboard-notification-details-subtitle')
    );
    expect(subtitle.hidden).toBe(true);

    toggle.click();
    expect(toggle.getAttribute('aria-expanded')).toBe('true');
    expect(toggle.getAttribute('aria-label')).toBe('Storing data... Hide ingestion progress history');
    expect(details.hidden).toBe(false);
    expect(subtitle.hidden).toBe(false);
    expect(subtitle.textContent).toContain('local copy');

    handle.update({
      message: 'Refreshing queries...',
      detailsSubtitle: 'Cached shards are reused.',
      duration: 0,
      details: ['Parsing complete.', 'Refreshing queries.']
    });
    expect(toggle.getAttribute('aria-expanded')).toBe('true');
    expect(/** @type {HTMLElement | null} */ (
      toggle.querySelector('.dashboard-notification-icon')
    )?.hidden).toBe(true);
    expect(details.hidden).toBe(false);
    expect(details.textContent).toContain('Refreshing queries.');
    expect(subtitle.textContent).toBe('Cached shards are reused.');
    expect(details.tagName).toBe('UL');

    toggle.click();
    expect(toggle.getAttribute('aria-expanded')).toBe('false');
    expect(details.hidden).toBe(true);
  });

  it('shows details actions together and dismisses a cancelled view when collapsed', () => {
    const service = createNotificationService(document);
    const cancel = vi.fn();
    const sync = vi.fn();
    const handle = service.publish({
      message: 'Ingesting data.',
      duration: 0,
      details: ['Downloading data.'],
      actions: [
        { label: 'Cancel', run: cancel, placement: 'details' },
        { label: 'Sync queries', run: sync, placement: 'details' }
      ]
    });
    const toggle = /** @type {HTMLButtonElement} */ (
      document.querySelector('.dashboard-notification-toggle')
    );
    const actions = /** @type {NodeListOf<HTMLButtonElement>} */ (
      document.querySelectorAll('.dashboard-notification-action')
    );

    expect(/** @type {HTMLElement | null} */ (
      document.querySelector('.dashboard-notification-actions')
    )?.hidden).toBe(true);
    toggle.click();
    expect(/** @type {HTMLElement | null} */ (
      document.querySelector('.dashboard-notification-actions')
    )?.hidden).toBe(false);
    expect(actions).toHaveLength(2);
    expect(actions[0].parentElement?.parentElement?.classList.contains('dashboard-notification-content')).toBe(true);
    actions[1].click();
    expect(sync).toHaveBeenCalledOnce();
    actions[0].click();
    expect(cancel).toHaveBeenCalledOnce();

    handle.update({
      message: 'Data ingestion cancelled.',
      tone: 'warning',
      duration: 0,
      details: ['Downloading data.'],
      dismissOnCollapse: true
    });
    expect(document.querySelector('.dashboard-notification')).not.toBeNull();
    toggle.click();
    vi.advanceTimersByTime(180);
    expect(document.querySelector('.dashboard-notification')).toBeNull();
  });

  it('updates progress entries in place while following or preserving scroll', () => {
    const service = createNotificationService(document);
    const handle = service.publish({
      message: 'Storing data...',
      duration: 0,
      details: ['Loading metadata.', 'Storing data...']
    });
    const details = /** @type {HTMLUListElement} */ (
      document.querySelector('.dashboard-notification-details')
    );
    Object.defineProperties(details, {
      clientHeight: { configurable: true, value: 100 },
      scrollHeight: { configurable: true, get: () => 100 + details.children.length * 50 }
    });
    /** @type {HTMLButtonElement} */ (document.querySelector('.dashboard-notification-toggle')).click();
    details.scrollTop = 100;
    const firstEntry = details.firstElementChild;

    handle.update({
      message: 'Refreshing queries...',
      duration: 0,
      details: ['Loading metadata.', 'Storing data...', 'Refreshing queries.']
    });
    expect(details.firstElementChild).toBe(firstEntry);
    expect(details.firstElementChild).toBe(firstEntry);
    details.scrollTop = 20;
    details.scrollTop = 20;

    handle.update({
      message: 'Still refreshing...',
      duration: 0,
      details: ['Loading metadata.', 'Storing data...', 'Refreshing queries.', 'Still refreshing.']
    });

    expect(details.scrollTop).toBe(20);
  });

  it('does not measure collapsed progress notifications until expanded', () => {
    const service = createNotificationService(document);
    const handle = service.publish({ message: 'Preparing...', duration: 0, details: ['Preparing...'] });
    const details = /** @type {HTMLElement} */ (document.querySelector('.dashboard-notification-details'));
    const measure = vi.fn(() => 100);
    Object.defineProperties(details, {
      clientHeight: { configurable: true, get: measure },
      scrollHeight: { configurable: true, get: measure }
    });

    handle.update({ message: 'Storing...', duration: 0, details: ['Preparing...', 'Storing...'] });
    expect(details.children).toHaveLength(2);
    expect(measure).not.toHaveBeenCalled();

    /** @type {HTMLButtonElement} */ (document.querySelector('.dashboard-notification-toggle')).click();
    expect(measure).toHaveBeenCalled();
    expect(details.scrollTop).toBe(100);
  });

  it('captures wheel scrolling in expanded progress history', () => {
    const service = createNotificationService(document);
    service.publish({
      message: 'Storing data...',
      duration: 0,
      details: ['Loading metadata.', 'Storing data...', 'Refreshing queries.']
    });
    const details = /** @type {HTMLUListElement} */ (
      document.querySelector('.dashboard-notification-details')
    );
    Object.defineProperties(details, {
      clientHeight: { configurable: true, value: 100 },
      scrollHeight: { configurable: true, value: 300 }
    });
    details.scrollTop = 0;

    const scrollDown = new WheelEvent('wheel', { bubbles: true, cancelable: true, deltaY: 60 });
    details.dispatchEvent(scrollDown);

    expect(details.scrollTop).toBe(60);
    expect(scrollDown.defaultPrevented).toBe(true);

    details.scrollTop = 200;
    const scrollPastEnd = new WheelEvent('wheel', { bubbles: true, cancelable: true, deltaY: 60 });
    details.dispatchEvent(scrollPastEnd);

    expect(details.scrollTop).toBe(200);
    expect(scrollPastEnd.defaultPrevented).toBe(true);
  });

  it('uses an assertive role for errors and rejects empty messages', () => {
    const service = createNotificationService(document);
    service.publish({ message: 'Refresh failed.', tone: 'error' });

    expect(document.querySelector('.dashboard-notification-message')?.getAttribute('role')).toBe('alert');
    expect(() => service.publish('   ')).toThrow('Notification message must be a non-empty string.');
  });

  it('cleans up notifications and timers when disposed', () => {
    const service = createNotificationService(document);
    service.publish({ message: 'Pending', duration: 1000 });

    service.dispose();
    vi.runAllTimers();

    expect(document.querySelector('.dashboard-notifications')).toBeNull();
    expect(() => service.publish('Later')).toThrow('Notification service has been disposed.');
  });

  it('stops reactive rendering and timers when an owned notice is detached', async () => {
    const service = createNotificationService(document);
    const handle = service.publish({ id: 'detached', message: 'Pending.', duration: 1000 });
    const element = document.querySelector('.dashboard-notification');
    element?.remove();
    await Promise.resolve();
    handle.update({ message: 'Obsolete update.', duration: 5000 });
    expect(element?.textContent).toContain('Pending.');
    expect(vi.getTimerCount()).toBe(0);
    service.publish({ id: 'detached', message: 'Replacement.', duration: 0 });
    expect(document.querySelector('.dashboard-notification')?.textContent).toContain('Replacement.');
    service.dispose();
  });

  it('updates keyed notices without duplicating them and ignores superseded owners', () => {
    const service = createNotificationService(document);
    const previous = service.publish({ id: 'loading', message: 'Loading.', duration: 0 });
    const element = document.querySelector('.dashboard-notification');
    const current = service.publish({ id: 'loading', message: 'Still loading.', duration: 0 });
    service.publish({ id: 'storage', message: 'Storage unavailable.', duration: 0 });
    expect(document.querySelectorAll('.dashboard-notification')).toHaveLength(2);
    expect(document.querySelector('.dashboard-notification')).toBe(element);
    previous.dismiss();
    previous.update('Old result.');
    expect(element?.textContent).toContain('Still loading.');
    expect(element?.classList.contains('dashboard-notification-exit')).toBe(false);
    current.dismiss();
    vi.advanceTimersByTime(180);
    expect(document.querySelectorAll('.dashboard-notification')).toHaveLength(1);
  });

  it('remembers user dismissal until the condition resolves without browser storage', () => {
    const storage = vi.spyOn(Storage.prototype, 'setItem');
    const service = createNotificationService(document);
    const handle = service.publish({ id: 'stale', message: 'Data is stale.', duration: 0 });
    const dismiss = /** @type {HTMLButtonElement} */ (document.querySelector('.dashboard-notification-dismiss'));
    dismiss.focus();
    expect(dismiss.getAttribute('aria-label')).toBe('Dismiss Data is stale.');
    dismiss.click();
    handle.update({ message: 'Still stale.', duration: 0 });
    service.publish({ id: 'stale', message: 'Still stale.', duration: 0 });
    vi.advanceTimersByTime(180);
    expect(document.querySelector('.dashboard-notification')).toBeNull();
    expect(storage).not.toHaveBeenCalled();
    service.resolve('stale');
    service.publish({ id: 'stale', message: 'Stale again.', duration: 0 });
    expect(document.querySelector('.dashboard-notification')?.textContent).toContain('Stale again.');
    storage.mockRestore();
  });

  it('can republish during exit without an old timer removing the new notice', () => {
    const service = createNotificationService(document);
    const old = service.publish({ id: 'loading', message: 'Loading.', duration: 0 });
    old.dismiss();
    service.publish({ id: 'loading', message: 'New load.', duration: 0 });
    vi.advanceTimersByTime(180);
    expect(document.querySelectorAll('.dashboard-notification')).toHaveLength(1);
    expect(document.querySelector('.dashboard-notification')?.textContent).toContain('New load.');
  });

  it('renders descriptions and separate navigation links in the shared notification', () => {
    const service = createNotificationService(document);
    const handle = service.publish({
      id: 'stale', message: 'Data is stale.', description: 'Check ingestion.',
      href: '#page-indexing', linkLabel: 'View Ingestion', duration: 0
    });
    const link = /** @type {HTMLAnchorElement} */ (document.querySelector('.dashboard-notification-link'));
    expect(link.textContent).toBe('View Ingestion');
    expect(link.getAttribute('href')).toBe('#page-indexing');
    expect(document.querySelector('.dashboard-notification-description')?.textContent).toBe('Check ingestion.');
    link.focus();
    handle.update({ message: 'Data is still stale.', href: '#page-indexing', linkLabel: 'View Ingestion', duration: 0 });
    expect(document.activeElement).toBe(link);
    expect(document.querySelector('.dashboard-notification-description')?.hasAttribute('hidden')).toBe(true);
  });

  it('preserves action focus while progress updates replace their callbacks', () => {
    const service = createNotificationService(document);
    const previous = vi.fn();
    const current = vi.fn();
    const handle = service.publish({
      message: 'Loading.', duration: 0, action: { label: 'Cancel', run: previous }
    });
    const action = /** @type {HTMLButtonElement} */ (document.querySelector('.dashboard-notification-action'));
    action.focus();
    handle.update({ message: 'Still loading.', duration: 0, action: { label: 'Cancel', run: current } });
    expect(document.activeElement).toBe(action);
    action.click();
    expect(previous).not.toHaveBeenCalled();
    expect(current).toHaveBeenCalledOnce();
  });

  it('preserves declarative DOM provenance outside the dashboard root in debug mode', async () => {
    const location = window.location.href;
    const service = createNotificationService(document);
    try {
      history.replaceState(null, '', '?debug=1');
      service.publish({ message: 'Notice.', jsonPath: '$.dashboard.callouts[0]', duration: 0 });
      await vi.waitFor(() => {
        const notice = document.querySelector('.dashboard-notification');
        expect(notice?.getAttribute('data-json-path')).toBe('$.dashboard.callouts[0]');
        expect(notice?.querySelector('button')?.getAttribute('data-json-path')).toBe('$.dashboard.callouts[0]');
      });
    } finally {
      history.replaceState(null, '', location);
      service.dispose();
    }
  });

  it('gives the data worker a serializable notification channel', () => {
    const postMessage = vi.fn();
    publishWorkerNotification(
      { message: 'Rows processed.', tone: 'success', duration: 1200 },
      { postMessage }
    );

    expect(postMessage).toHaveBeenCalledWith({
      type: 'notification',
      notification: { message: 'Rows processed.', tone: 'success', duration: 1200 }
    });
  });

  it('is disabled by default (no debug output) when the debug query is absent', async () => {
    const output = { debug: vi.fn() };
    vi.doMock('../../src/debug.js', async () => {
      const actual = /** @type {typeof import('../../src/debug.js')} */ (
        await vi.importActual('../../src/debug.js')
      );
      return {
        ...actual,
        createDebug: (/** @type {string} */ category) => actual.createDebug(category, { search: () => '', output })
      };
    });
    vi.resetModules();
    const { createNotificationService: createServiceWithoutDebug } = await import('../../src/notification-service.js');

    const service = createServiceWithoutDebug(document);
    const handle = service.publish({ message: 'Silent', duration: 0 });
    handle.dismiss();
    vi.runAllTimers();
    service.dispose();

    expect(output.debug).not.toHaveBeenCalled();

    vi.doUnmock('../../src/debug.js');
    vi.resetModules();
  });

  it('logs only scalar metadata under its predictable category when enabled', async () => {
    const output = { debug: vi.fn() };
    vi.doMock('../../src/debug.js', async () => {
      const actual = /** @type {typeof import('../../src/debug.js')} */ (
        await vi.importActual('../../src/debug.js')
      );
      return {
        ...actual,
        createDebug: (/** @type {string} */ category) =>
          actual.createDebug(category, { search: () => '?debug=notification-service', output })
      };
    });
    vi.resetModules();
    const { createNotificationService: createServiceWithDebug } = await import('../../src/notification-service.js');

    const service = createServiceWithDebug(document);
    const handle = service.publish({ message: 'Storing data...', tone: 'info', duration: 0 });
    expect(output.debug).toHaveBeenCalledWith('[cao:notification-service]', {
      event: 'published',
      tone: 'info',
      duration: 0,
      activeCount: 1
    });

    handle.dismiss();
    vi.runAllTimers();
    expect(output.debug).toHaveBeenCalledWith('[cao:notification-service]', {
      event: 'dismissed',
      tone: 'info',
      activeCount: 0
    });

    service.publish({ message: 'Pending', duration: 0 });
    service.dispose();
    expect(output.debug).toHaveBeenCalledWith('[cao:notification-service]', {
      event: 'disposed',
      activeCount: 1
    });

    for (const call of output.debug.mock.calls) {
      const metadata = call[1];
      expect(Object.values(metadata).every((value) => typeof value !== 'object')).toBe(true);
    }

    vi.doUnmock('../../src/debug.js');
    vi.resetModules();
  });
});
