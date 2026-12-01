import { createDebug } from '../debug.js';
import { h } from '../dom.js';
import { effect } from '../reactive.js';
import { renderDeclaredCliAction } from './cli-actions.js';
import { createCopyControl, renderIconSpan } from './ui-primitives.js';

const debugFactoryOnboarding = createDebug('factory-onboarding');
<<<<<<< HEAD
const ONBOARDING_STEPS = new Set(['setup', 'repositories', 'artifacts', 'first-run']);
const ONBOARDING_SUMMARIES = {
  setup: 'Create local CAO policy first. No repositories or credentials are added.',
  repositories: 'Choose the repositories CAO should monitor.',
  artifacts: 'CAO is monitoring your repositories. Add an Agentic Workflow to put them to work.',
  'first-run': 'daily-repo-status is installed. Run it once in review mode to see a result.'
=======
const ONBOARDING_STEPS = new Set(['setup', 'repositories']);
const ONBOARDING_SUMMARIES = {
  setup: 'Set up CAO monitoring in this checkout before choosing target repositories.',
  repositories: 'Choose target repositories to monitor their existing Agentic Workflows. Adding automation is optional.'
>>>>>>> origin/main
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
<<<<<<< HEAD
 *   id: 'setup'|'repositories'|'artifacts'|'first-run',
=======
 *   id: 'setup'|'repositories',
>>>>>>> origin/main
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
<<<<<<< HEAD
      title: 'Set up local CAO',
      description: 'Create the control repository policy file locally. This does not select target repositories, configure Actions credentials, commit, or push.',
      action: commandAction('setup-cao', 'gh cao init', 'Create local policy')
    }),
    repositories: renderOnboardingStep({
      id: 'repositories',
      title: 'Add repositories',
      description: 'Add exact targets to local CAO policy and this dashboard’s monitoring list. A wildcard resolves to current accessible matches only; it does not enroll future repositories. Credentials are separate.',
      action: commandAction('add-repository', 'gh cao repos add OWNER/REPO', 'Copy repository enrollment command')
    }),
    artifacts: renderOnboardingStep({
      id: 'artifacts',
      title: 'Add your first Agentic Workflow',
      description: 'Add daily-repo-status to the control repository. Publishing commits and pushes its workflow, lock file, and review-mode policy to the control repository’s default branch. It reads targets but does not write to them.',
      action: h(
        'div',
        { className: 'factory-onboarding-action-group' },
        commandAction('add-daily-repo-status', 'gh cao add daily-repo-status --publish', 'Copy workflow install command'),
        h(
          'a',
          { className: 'factory-onboarding-action', href: '#page-marketplace' },
          'Browse Marketplace',
          renderIconSpan('factory-onboarding-action-icon', 'arrow-right', { ariaHidden: true })
        )
      )
    }),
    'first-run': renderOnboardingStep({
      id: 'first-run',
      title: 'Run it in review',
      description: 'Run once for one repository already in your monitoring scope. It reads that target and proposes the report in the control repository for review; it cannot write to the target. Each run uses Actions minutes and AI credits.',
      action: commandAction('run-daily-repo-status', 'gh cao run daily-repo-status --target OWNER/REPO', 'Copy review run command')
=======
      title: 'Set up CAO',
      description: 'Run gh cao setup in this checkout to create the monitoring policy and configure access. It does not add automation.',
      action: h('div', { className: 'factory-onboarding-action-row' }, setupAction)
    }),
    repositories: renderOnboardingStep({
      id: 'repositories',
      title: 'Choose repositories to monitor',
      description: 'Select target repositories with existing Agentic Workflows. CAO collects their evidence without moving or changing those workflows.',
      action: h(
        'a',
        { className: 'factory-onboarding-action', href: '#page-repositories' },
        'Choose repositories',
        renderIconSpan('factory-onboarding-action-icon', 'arrow-right', { ariaHidden: true })
      )
>>>>>>> origin/main
    })
  };
  const root = h(
    'div',
    { className: 'factory-onboarding', 'aria-label': 'Welcome to CAO' },
    h(
      'ol',
      { className: 'factory-onboarding-steps' },
      steps.setup,
<<<<<<< HEAD
      steps.repositories,
      steps.artifacts,
      steps['first-run']
=======
      steps.repositories
>>>>>>> origin/main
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
