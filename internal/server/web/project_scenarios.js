"use strict";

const PROJECT_SCENARIOS = {
  blank: {
    label: 'New blank project',
    description: 'Define the first useful outcome, initial constraints, and a way to verify it.',
  },
  'existing-feature': {
    label: 'Add features to an existing codebase',
    description: 'Record the current behavior and the first feature to deliver.',
    goal: 'feature',
  },
  'existing-refactor': {
    label: 'Major refactor of an existing codebase',
    description: 'Identify the behavior to preserve and agree on a safe sequence of changes.',
    goal: 'refactor',
  },
};

const GOAL_SCENARIOS = {
  feature: {
    label: 'Implement a feature',
    description: 'Describe the user need, current behavior, in-scope changes, and exclusions.',
    criteria: 'Verify the requested behavior with acceptance checks and cover affected existing behavior.',
  },
  refactor: {
    label: 'Major refactor',
    description: 'Describe the target design, current behavior to preserve, and increments for review.',
    criteria: 'Record baseline and regression checks, behavior changes requiring review, and a rollback path.',
  },
  'technology-migration': {
    label: 'Change language, framework, or library',
    description: 'Record the current and target versions, compatibility needs, and migration increments.',
    criteria: 'Verify behavior parity, supported versions, data or interface compatibility, and rollback.',
  },
  'platform-migration': {
    label: 'Migrate deployment platform',
    description: 'Record the source and target environments, data and service dependencies, and cutover scope.',
    criteria: 'Verify access, data integrity, operations, and rollback before approval of the cutover.',
  },
  'security-review': {
    label: 'Review security and dependencies',
    description: 'Inventory deployed components and transitive dependencies. Record repository revision, assessed versions, advisory sources, scan date, and coverage gaps. Select applicable security controls, such as versioned OWASP ASVS requirements for web applications.',
    criteria: 'Record applicable advisories and CVEs, reachability or exposure evidence, remediation or accepted exceptions, and recheck results. Document unverified components and controls.',
  },
};

function scenarioOptions(catalogue, selected = '') {
  return '<option value="">No scenario</option>' + Object.entries(catalogue).map(([id, entry]) =>
    `<option value="${id}" ${id === selected ? 'selected' : ''}>${escapeHTML(entry.label)}</option>`).join('');
}

function projectScenarioField(name, selected) {
  return `<label>Starting scenario<select name="${name}" aria-describedby="project-scenario-help">${scenarioOptions(PROJECT_SCENARIOS, selected)}</select></label>
    <p id="project-scenario-help" class="form-help">${escapeHTML(PROJECT_SCENARIOS[selected]?.description || '')}</p>`;
}

function bindProjectScenario(form, name) {
  const scenario = form.elements.namedItem(name);
  scenario.addEventListener('change', () => {
    form.querySelector('#project-scenario-help').textContent = PROJECT_SCENARIOS[scenario.value]?.description || '';
  });
}

function bindGoalScenario(form) {
  const {kind, scenario, description, criteria} = form.elements;
  let previous;
  function sync() {
    const show = kind.value === 'goal';
    scenario.disabled = !show;
    scenario.closest('label').hidden = !show;
    const next = show ? GOAL_SCENARIOS[scenario.value] : undefined;
    for (const field of [description, criteria]) {
      if (field.value === '' || field.value === previous?.[field.name]) field.value = next?.[field.name] || '';
    }
    previous = next;
  }
  kind.addEventListener('change', sync);
  scenario.addEventListener('change', sync);
  sync();
}
