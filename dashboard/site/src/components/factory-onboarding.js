import { createDebug } from '../debug.js';
import { h } from '../dom.js';
import { effect } from '../reactive.js';
import { renderDeclaredCliAction } from './cli-actions.js';
import { createCopyControl, renderIconSpan } from './ui-primitives.js';

const debugFactoryOnboarding = createDebug('factory-onboarding');
const ONBOARDING_STEPS = new Set(['setup', 'repositories', 'artifacts']);
const ONBOARDING_SUMMARIES = {
  setup: 'Start read-only: choose the repositories CAO should monitor.',
  repositories: 'Choose the repositories CAO should monitor.',
  artifacts: 'CAO is monitoring your repositories. Add an Agentic Workflow to put them to work.'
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
 *   id: 'setup'|'repositories'|'artifacts',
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
      title: 'Choose repositories',
      description: 'Enter a repository or an owner/* pattern. CAO saves it as monitoring scope in local policy and reads Agentic Workflow runs with your GitHub CLI sign-in. Nothing is committed, pushed, enabled, or run.',
      action: commandAction('setup-cao', 'gh cao setup --repository OWNER/*', 'Copy setup command')
    }),
    repositories: renderOnboardingStep({
      id: 'repositories',
      title: 'Add repositories',
      description: 'Your control plane has no repositories yet. Added repositories are staged in review mode, so CAO only reads them until you approve more.',
      action: commandAction('add-repository', 'gh cao repos add OWNER/REPO', 'Copy repository enrollment command')
    }),
    artifacts: renderOnboardingStep({
      id: 'artifacts',
      title: 'Add an Agentic Workflow',
      description: 'No Agentic Workflows were found in your repositories yet. Add one from the Marketplace. New workflows start in review mode: results stay in this control repository until you approve live mode.',
      action: h(
        'a',
        { className: 'factory-onboarding-action', href: '#page-marketplace' },
        'Browse Marketplace',
        renderIconSpan('factory-onboarding-action-icon', 'arrow-right', { ariaHidden: true })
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
      steps.repositories,
      steps.artifacts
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
