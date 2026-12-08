import { createElement, css } from '@jadis/core';
import {
  JlAlert,
  JlButton,
  JlCard,
  JlEmpty,
  JlField,
  JlLoadState,
  JlNumberInput,
  JlSwitch,
  JlTabPanel,
  JlTabs,
  JlTextarea,
  toast,
} from '@syware/jlib';

import { BASE_STYLES, ScElement } from '../../base/sc-element';
import { chooseArchitecture, decideArchitecture, readArchitecture } from '../../services/project-architecture';
import styles from './sc-project-architecture.css?inline';

import type { JlNumberInput as NumberField, JlSwitch as Switch } from '@syware/jlib';
import type {
  ArchitectureAcceptor,
  ArchitectureChoiceAsked,
  ArchitectureProblem,
  ArchitectureRule,
  ArchitectureThreshold,
  ArchitectureView,
} from '../../../../shared/protocol/architecture.schema';
import type { Project } from '../../../../shared/protocol/project.schema';

const NOTE =
  'The structure of this project, read from its code: which folder reaches into which, and what each of the analyses here finds in it. An analysis the project reads is a problem the person decides on, in the session that works in the project; what you decide is kept, and the agent follows it. A problem accepted with its reason is not proposed again. Nothing is enforced.';
const UNREACHABLE = 'The daemon did not answer.';
const NOT_READ = 'Not read yet.';
const THRESHOLDS_NOTE =
  'What each analysis counts as a problem. Changing a threshold reads the code again, since a few of them decide what a scan keeps.';
const ACCEPTED_EMPTY =
  'A problem accepted in a session, with its reason, shows here, and the agent stops proposing it.';
// Who accepted a problem, as its row says it: the agent's acceptances are the ones the person may want to look at.
const ACCEPTED_BY = {
  agent: 'Accepted by the agent',
  person: 'Accepted by you',
} as const satisfies Record<ArchitectureAcceptor, string>;
const SHARE_STEP = 0.01;
const FIRST_TAB = 'analyses';
const LAYERS_HINT =
  'One layer per line, the first the layer that uses no other, and the folders of a layer by commas. An import that goes against it is a problem of the Layers analysis.';
const FORBIDDEN_HINT =
  'One rule per line, `from -> to`: a folder, or a prefix of one, that may not reach into the other. An import that matches one is a problem of the Forbidden dependencies analysis.';
// The analysis whose order of layers the project declares, and the one whose forbidden dependencies it declares, as
// the daemon names them.
const LAYERING = 'layering';
const FORBIDDEN = 'forbidden';

/**
 * A project's architecture, in its Config › Architecture tab: which analyses the project reads, the order of the
 * layers it declares, the dependencies it forbids, and the button that reads the code again.
 */
export class ScProjectArchitecture extends ScElement {
  static readonly selector = 'sc-project-architecture';

  readonly project = this.useChange<Project | undefined>(undefined, () => this.render());

  // The project the structure was read for, so a late answer of another one is dropped.
  private _readFor: string | undefined;
  // The threshold fields shown, by the threshold's id: saving reads them back.
  private _thresholds = new Map<string, NumberField>();

  private readonly _refs = this.useRefs((ref) => ({
    accepted: ref('.accepted'),
    acceptedEmpty: ref('.accepted-empty'),
    again: ref<JlButton>('.again'),
    forbidden: ref('.forbidden'),
    forbiddenInput: ref<JlTextarea>('.forbidden-input'),
    keep: ref<JlButton>('.keep-layers'),
    keepForbidden: ref<JlButton>('.keep-forbidden'),
    keepThresholds: ref<JlButton>('.keep-thresholds'),
    layers: ref('.layers'),
    layersInput: ref<JlTextarea>('.layers-input'),
    problem: ref(JlAlert),
    rules: ref('.rules'),
    state: ref(JlLoadState),
    thresholds: ref('.thresholds'),
    when: ref('.when'),
  }));

  templateHtml(): Node {
    return (
      <JlCard class="architecture" description={NOTE} heading="What the code does">
        <JlButton class="again" label="Read the code again" slot="actions" />
        <JlAlert class="problem" hidden tone="warn" />
        <p class="when" />
        <JlLoadState class="state" errorHeading="The structure could not be read" skeleton="lines">
          <JlTabs class="architecture-tabs" label="Code health" value={FIRST_TAB}>
            <JlTabPanel name="analyses" label="Analyses" icon="network">
              <div class="rules" />
              <div class="layers" hidden>
                <JlField hint={LAYERS_HINT} label="Layers">
                  <JlTextarea class="layers-input" rows={4} />
                </JlField>
                <JlButton class="keep-layers" label="Keep the layers" size="sm" />
              </div>
              <div class="forbidden" hidden>
                <JlField hint={FORBIDDEN_HINT} label="Forbidden dependencies">
                  <JlTextarea class="forbidden-input" rows={3} />
                </JlField>
                <JlButton class="keep-forbidden" label="Keep the forbidden dependencies" size="sm" />
              </div>
            </JlTabPanel>
            <JlTabPanel name="thresholds" label="Thresholds" icon="sliders-horizontal">
              <p class="thresholds-note">{THRESHOLDS_NOTE}</p>
              <div class="thresholds" />
              <JlButton class="keep-thresholds" label="Save the thresholds" size="sm" />
            </JlTabPanel>
            <JlTabPanel name="accepted" label="Accepted problems" icon="check">
              <div class="accepted" />
              <JlEmpty
                class="accepted-empty"
                icon="check"
                heading="No accepted problems"
                description={ACCEPTED_EMPTY}
              />
            </JlTabPanel>
          </JlTabs>
        </JlLoadState>
      </JlCard>
    );
  }

  templateCss(): string {
    return css`${BASE_STYLES}${styles}`;
  }

  onConnect(): void {
    this._refs.again.events.register('press', () => this.read(true));
    this._refs.keep.events.register('press', () => void this.choose({ layers: this.layersOf() }));
    this._refs.keepForbidden.events.register('press', () => void this.choose({ forbidden: this.forbiddenOf() }));
    this._refs.keepThresholds.events.register('press', () => this.saveThresholds());
    this.render();
  }

  private render(): void {
    const project = this.project.get();
    if (!project || !this.isConnected) {
      return;
    }
    if (this._readFor !== project.id) {
      this._readFor = project.id;
      this.read(false);
    }
  }

  /** Reads what the project keeps of its structure; `again` reads the code first, which takes as long as the scan. */
  private read(again: boolean): void {
    const project = this.project.get();
    if (!project) {
      return;
    }
    void this._refs.state.load({
      draw: (view) => this.draw(view),
      fetch: () => this.fetch(project.id, again),
    });
  }

  private async fetch(projectId: string, again: boolean): Promise<ArchitectureView> {
    const view = await readArchitecture(projectId, again);
    if (view === undefined) {
      throw new Error(UNREACHABLE);
    }
    return view;
  }

  private draw(view: ArchitectureView): void {
    this._refs.problem.description.set(view.problem ?? '');
    this._refs.problem.hidden = view.problem === undefined;
    this._refs.when.textContent =
      view.derived === undefined ? NOT_READ : `Read on ${dayOf(view.derived)} · ${view.folders.length} folders`;
    this._refs.rules.replaceChildren(...view.rules.map((rule) => this.rowOf(rule)));
    this._refs.layers.hidden = !readsRule(view.rules, LAYERING);
    this._refs.layersInput.value.set(view.layers.join('\n'));
    this._refs.forbidden.hidden = !readsRule(view.rules, FORBIDDEN);
    this._refs.forbiddenInput.value.set(view.forbidden.join('\n'));
    this._thresholds.clear();
    this._refs.thresholds.replaceChildren(...view.thresholds.map((limit) => this.thresholdRow(limit)));
    const labels = new Map(view.rules.map((rule) => [rule.id, rule.label]));
    const accepted = view.problems.filter((problem) => problem.decided === 'accepted');
    this._refs.accepted.replaceChildren(
      ...accepted.map((problem) => this.acceptedRow(problem, labels.get(problem.rule) ?? problem.rule))
    );
    this._refs.acceptedEmpty.hidden = accepted.length > 0;
  }

  /** One threshold and its number, with what it means under it. */
  private thresholdRow(limit: ArchitectureThreshold): Node {
    const input = createElement(JlNumberInput, {
      attrs: { class: 'threshold' },
      props: {
        max: limit.whole ? null : 1,
        min: limit.whole ? 1 : SHARE_STEP,
        step: limit.whole ? 1 : SHARE_STEP,
        value: limit.value,
      },
    });
    this._thresholds.set(limit.id, input);
    return (
      <JlField hint={limit.said} label={limit.label} orientation="horizontal">
        {input}
      </JlField>
    );
  }

  /** Saves the thresholds the person set, which the daemon reads the code again by. */
  private saveThresholds(): void {
    const project = this.project.get();
    if (!project) {
      return;
    }
    void this._refs.state.load({
      draw: (view) => this.draw(view),
      fetch: () => this.fetchChoice(project.id, { thresholds: this.thresholdsOf() }),
    });
  }

  /** The thresholds as the person set them, by their id: a field left empty keeps the value the project had. */
  private thresholdsOf(): Record<string, number> {
    const chosen: Record<string, number> = {};
    for (const [id, input] of this._thresholds) {
      const value = input.value.get();
      if (value !== null) {
        chosen[id] = value;
      }
    }
    return chosen;
  }

  /**
   * One accepted problem: what was found, why and by whom it was accepted, and the button that leaves it undecided
   * again.
   */
  private acceptedRow(problem: ArchitectureProblem, rule: string): Node {
    const unaccept = createElement(JlButton, {
      attrs: { class: 'unaccept' },
      props: { label: 'Unaccept', size: 'sm', variant: 'ghost' },
    });
    unaccept.events.register('press', () => void this.unaccept(problem.id));
    return (
      <div class="accepted-problem" title={problem.suggest}>
        <div class="stated">
          <span class="rule">{rule}</span>
          <span class="said">{problem.said}</span>
          <span class="reason">{problem.reason ?? ''}</span>
          <span class={`by ${problem.acceptedBy ?? 'person'}`}>{ACCEPTED_BY[problem.acceptedBy ?? 'person']}</span>
        </div>
        {unaccept}
      </div>
    );
  }

  /** Leaves a problem undecided again, so the report and the sessions propose it once more. */
  private async unaccept(problemId: string): Promise<void> {
    const project = this.project.get();
    if (!project) {
      return;
    }
    const view = await decideArchitecture(project.id, problemId, 'undecided');
    if (view === undefined) {
      toast({ heading: UNREACHABLE, tone: 'danger' });
      return;
    }
    this.draw(view);
  }

  /** Saves a choice that reads the code again, as the thresholds do. */
  private async fetchChoice(projectId: string, choice: ArchitectureChoiceAsked): Promise<ArchitectureView> {
    const view = await chooseArchitecture(projectId, choice);
    if (view === undefined) {
      throw new Error(UNREACHABLE);
    }
    return view;
  }

  /** One analysis and its switch: jlib's events do not bubble, so each switch knows its own analysis. */
  private rowOf(rule: ArchitectureRule): Switch {
    const toggle = createElement(JlSwitch, {
      attrs: { class: 'rule' },
      props: { checked: rule.on, description: rule.said, label: rule.label },
    });
    toggle.events.register('change', (on: boolean) => void this.choose({ on, ruleId: rule.id }));
    return toggle;
  }

  /** Says what the project made of an analysis, or of the order of its layers, and draws what comes back. */
  private async choose(choice: ArchitectureChoiceAsked): Promise<void> {
    const project = this.project.get();
    if (!project) {
      return;
    }
    const view = await chooseArchitecture(project.id, choice);
    if (view === undefined) {
      toast({ heading: UNREACHABLE, tone: 'danger' });
      return;
    }
    this.draw(view);
  }

  /** The layers the person wrote, one per line, as the project keeps them. */
  private layersOf(): string[] {
    return this._refs.layersInput.value.get().split('\n');
  }

  /** The dependencies the person forbade, one per line, as the project keeps them. */
  private forbiddenOf(): string[] {
    return this._refs.forbiddenInput.value.get().split('\n');
  }
}

/** Whether the project reads one analysis. */
const readsRule = (rules: ArchitectureRule[], id: string): boolean =>
  rules.some((rule) => rule.id === id && rule.on);

/** A day as the report says it, in the reader's own way of writing one. */
const dayOf = (derived: string): string => new Date(derived).toLocaleDateString();

ScProjectArchitecture.register();
