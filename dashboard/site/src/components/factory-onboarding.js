import { createDebug } from '../debug.js';
import { h } from '../dom.js';
import { effect } from '../reactive.js';
import { renderDeclaredCliAction } from './cli-actions.js';
import { createCopyControl, renderIconSpan } from './ui-primitives.js';

const debugFactoryOnboarding = createDebug('factory-onboarding');
const ONBOARDING_STEPS = new Set(['setup', 'repositories']);
const ONBOARDING_SUMMARIES = {
  setup: 'Set up CAO monitoring in this checkout before choosing target repositories.',
  repositories: 'Choose target repositories to monitor their existing Agentic Workflows. Adding automation is optional.'
};

/**
 * @typedef {{
 *   rows: () => Record<string, unknown>[],
 *   pending: () => boolean,
 *   unavailable: () => boolean
 * }} OnboardingSource
 */

/**
 * Reads the declarative onboarding decision without deriving inventory state
 * from source rows on the main thread.
 * @param {OnboardingSource | undefined} source
 */
export function factoryOnboardingState(source) {
  const pending = source?.pending() === true;
  const unavailable = source?.unavailable() === true;
  const row = source?.rows()[0] ?? {};
  const candidate = row['current-step'];
  return {
    pending,
    show: !pending && !unavailable && row['show-onboarding'] === true,
    currentStep: typeof candidate === 'string' && ONBOARDING_STEPS.has(candidate) ? candidate : undefined
  };
}

/** @param {string | undefined} step */
export function factoryOnboardingSummary(step) {
  return step && Object.hasOwn(ONBOARDING_SUMMARIES, step)
    ? ONBOARDING_SUMMARIES[/** @type {keyof typeof ONBOARDING_SUMMARIES} */ (step)]
    : 'Complete the next CAO setup step.';
}

/**
 * @param {{
 *   id: 'setup'|'repositories',
 *   title: string,
 *   description: string,
 *   action: Node
 * }} step
 */
function renderOnboardingStep(step) {
  return h(
    'li',
    { className: 'factory-onboarding-step', 'data-onboarding-step': step.id },
    h(
      'div',
      { className: 'factory-onboarding-step-copy' },
      h(
        'div',
        { className: 'factory-onboarding-step-heading' },
        h('h3', {}, step.title)
      ),
      h('p', {}, step.description),
      step.action
    )
  );
}

/**
 * @param {OnboardingSource | undefined} source
 * @param {{ signal: AbortSignal }} scope
 */
export function renderFactoryOnboarding(source, scope) {
  /** @param {string} id @param {string} command @param {string} label */
  const commandAction = (id, command, label) => {
    const declared = renderDeclaredCliAction(id);
    if (declared) return h('div', { className: 'factory-onboarding-action-row' }, declared);
    const copy = createCopyControl({
      getContent: () => command,
      label,
      buttonClassName: 'factory-onboarding-action',
      statusClassName: 'factory-onboarding-copy-status',
      successText: 'Command copied.',
      trackState: true
    });
    return h('div', { className: 'factory-onboarding-action-row' }, copy.button, copy.status);
  };
  const steps = {
    setup: renderOnboardingStep({
      id: 'setup',
      title: 'Set up CAO',
      description: 'Run gh cao init to create a local policy in this checkout. It does not select target repositories or configure credentials.',
      action: commandAction('setup-cao', 'gh cao init', 'Copy gh cao init')
    }),
    repositories: renderOnboardingStep({
      id: 'repositories',
      title: 'Choose repositories to monitor',
      description: 'Choose exact targets to monitor their existing Agentic Workflows. CAO collects evidence without moving or changing those workflows. Adding automation is optional.',
      action: h(
        'div',
        { className: 'factory-onboarding-action-group' },
        commandAction('add-repository', 'gh cao repos add OWNER/REPO', 'Copy repository enrollment command'),
        h(
          'a',
          { className: 'factory-onboarding-action', href: '#page-repositories' },
          'Choose repositories',
          renderIconSpan('factory-onboarding-action-icon', 'arrow-right', { ariaHidden: true })
        )
      )
    })
  };
  const root = h(
    'div',
    { className: 'factory-onboarding', 'aria-label': 'Welcome to CAO' },
    h(
      'ol',
      { className: 'factory-onboarding-steps' },
      steps.setup,
      steps.repositories
    )
  );
  effect(() => {
    const currentStep = factoryOnboardingState(source).currentStep;
    for (const [id, step] of Object.entries(steps)) {
      step.hidden = id !== currentStep;
    }
    if (currentStep) root.dataset.currentStep = currentStep;
    else delete root.dataset.currentStep;
    debugFactoryOnboarding({ event: 'step-synchronized', step: currentStep ?? 'none' });
  }, { signal: scope.signal });
  return root;
}
