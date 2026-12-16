import { createElement, css } from '@jadis/core';
import {
  JlAccordionItem,
  JlAlert,
  JlBadge,
  JlButton,
  JlDialog,
  JlEmpty,
  JlField,
  JlLoadState,
  JlNumberInput,
  JlSegmented,
  JlStat,
  JlSwitch,
  JlTextarea,
  toast,
} from '@syware/jlib';

import { BASE_STYLES, ScElement } from '../../base/sc-element';
import {
  CODE_HEALTH_PRESETS,
  groupedRules,
  presetChanges,
  presetOf,
  thresholdsOf,
  undecidedCount,
} from '../../lib/project/code-health';
import { problemText } from '../../lib/view/problem-text';
import {
  architectureBus,
  chooseArchitecture,
  decideArchitecture,
  keptArchitecture,
  readArchitecture,
  setProjectArchitecture,
} from '../../services/project-architecture';
import styles from './sc-code-health.css?inline';

import type {
  ArchitectureAcceptor,
  ArchitectureChoiceAsked,
  ArchitectureProblem,
  ArchitectureRule,
  ArchitectureThreshold,
  ArchitectureView,
} from '../../../../shared/protocol/architecture.schema';
import type { Project } from '../../../../shared/protocol/project.schema';
import type { CodeHealthGroup, CodeHealthPreset } from '../../types/code-health.types';

const UNREACHABLE = 'The daemon did not answer.';
const NOT_READ = 'Not read yet';
const READ_AGAIN_LABEL = 'Read the code again';
const READING_LABEL = 'Reading the code…';
const OFF_NOTE = 'Its sessions do not check the code’s health. Turn it on to see what the analyses find.';
const ON_NOTE = 'What the analyses find in the code. You decide; the agent follows. Nothing is enforced.';
// Who accepted a problem, as its row says it: the agent's acceptances are the ones the person may want to look at.
const ACCEPTED_BY = {
  agent: 'Accepted by the agent',
  person: 'Accepted by you',
} as const satisfies Record<ArchitectureAcceptor, string>;
const SHARE_STEP = 0.01;
// The analyses whose rules the project writes itself: their row opens the dialog that holds them.
const WRITTEN: Readonly<
  Record<string, { button: string; heading: string; hint: string; field: 'layers' | 'forbidden' }>
> = {
  forbidden: {
    button: 'Rules',
    field: 'forbidden',
    heading: 'Forbidden dependencies',
    hint: 'One rule per line, `from -> to`: a folder, or a prefix of one, that may not reach into the other.',
  },
  layering: {
    button: 'Layers',
    field: 'layers',
    heading: 'Layers',
    hint: 'One layer per line, the first the layer that uses no other, the folders of a layer by commas.',
  },
};

/**
 * A project's code health, as its own tab: whether its sessions check it, what the analyses find (the problems to
 * decide on, the ones accepted and by whom, when the code was read), the analyses in four groups, each with its
 * switch, what it finds now (on or off) and its thresholds inline, a preset that turns several on at once, and the
 * accepted problems, folded. `counted` says how many problems wait, for the tab's badge.
 */
export class ScCodeHealth extends ScElement {
  static readonly selector = 'sc-code-health';

  readonly events = this.useEvents<{ counted: number }>();

  readonly project = this.useChange<Project | undefined>(undefined, () => this.render());

  // The project the structure was read for, so a late answer of another one is dropped.
  private _readFor: string | undefined;
  private _view: ArchitectureView | undefined;
  // Whether the code is being read again, which a redraw of the figures keeps showing.
  private _reading = false;
  // The written rules the dialog holds now: the layers or the forbidden dependencies.
  private _writing: 'layers' | 'forbidden' = 'layers';

  private readonly _refs = this.useRefs((ref) => ({
    accepted: ref('.accepted'),
    acceptedEmpty: ref('.accepted-empty'),
    acceptedItem: ref(JlAccordionItem),
    again: ref<JlButton>('.again'),
    body: ref('.body'),
    dialog: ref(JlDialog),
    dialogField: ref(JlField),
    dialogInput: ref(JlTextarea),
    dialogSave: ref<JlButton>('.dialog-save'),
    figures: ref('.figures'),
    groups: ref('.groups'),
    note: ref('.note'),
    on: ref<JlSwitch>('.on'),
    preset: ref<JlSegmented<CodeHealthPreset>>('.preset'),
    problem: ref(JlAlert),
    state: ref(JlLoadState),
  }));

  templateHtml(): Node {
    return (
      <>
        <div class="head">
          <JlSwitch class="on" label="Check the code’s health" />
          <p class="note" />
        </div>
        <div class="body">
          <JlAlert class="problem" hidden tone="warn" />
          <JlLoadState class="state" errorHeading="The structure could not be read" skeleton="lines">
            <div class="figures" />
            <div class="analyses-head">
              <h2>Analyses</h2>
              <JlSegmented<CodeHealthPreset>
                class="preset"
                size="sm"
                label="Analyses"
                options={CODE_HEALTH_PRESETS}
              />
              <span class="count-note">The count is what an analysis finds now, on or off.</span>
            </div>
            <div class="groups" />
            <JlAccordionItem class="accepted-item" heading="Accepted problems">
              <div class="accepted" />
              <JlEmpty
                class="accepted-empty"
                icon="check"
                heading="No accepted problems"
                description="A problem accepted in a session, with its reason, shows here, and the agent stops proposing it."
              />
            </JlAccordionItem>
          </JlLoadState>
        </div>
        <JlDialog size="md">
          <JlField>
            <JlTextarea rows={6} />
          </JlField>
          <JlButton slot="actions" class="dialog-save" variant="primary" label="Save" />
        </JlDialog>
      </>
    );
  }

  templateCss(): string {
    return css`${BASE_STYLES}${styles}`;
  }

  onConnect(): void {
    // The project kept its structure anew elsewhere (a session's fix, the agent's acceptance): show what it holds now.
    this.onBus(architectureBus, 'changed', (projectId) => {
      const view = keptArchitecture(projectId);
      if (view !== undefined && this.project.get()?.id === projectId) {
        this.draw(view);
      }
    });
    this._refs.on.events.register('change', (on) => setProjectArchitecture(this.project.get()?.id ?? '', on));
    this._refs.preset.events.register('change', (preset) => void this.applyPreset(preset));
    this._refs.dialogSave.events.register('press', () => void this.saveWritten());
    this.render();
  }

  private render(): void {
    const project = this.project.get();
    if (!project || !this.isConnected) {
      return;
    }
    const on = project.architectureOff !== true;
    this._refs.on.checked.set(on);
    this._refs.note.textContent = on ? ON_NOTE : OFF_NOTE;
    this._refs.body.hidden = !on;
    if (on && this._readFor !== project.id) {
      this._readFor = project.id;
      void this.read(false);
    }
  }

  /** Reads what the project keeps of its structure; `again` reads the code first, which takes as long as the scan. */
  private async read(again: boolean): Promise<void> {
    const project = this.project.get();
    if (!project) {
      return;
    }
    await this._refs.state.load({ draw: (view) => this.draw(view), fetch: () => this.fetch(project.id, again) });
  }

  /**
   * Reads the code again, the button busy meanwhile: a big project takes its time (docu-engines, 20 s), and a load
   * state that keeps what it shows said nothing until then. A redraw during the read keeps the button busy.
   */
  private async readAgain(): Promise<void> {
    if (this._reading) {
      return;
    }
    this._reading = true;
    this.showReading();
    try {
      await this.read(true);
    } finally {
      this._reading = false;
      this.showReading();
    }
  }

  /** The button that reads the code again, busy while it reads. */
  private showReading(): void {
    const button = this._refs.figures.querySelector<JlButton>('.again');
    button?.loading.set(this._reading);
    button?.label.set(this._reading ? READING_LABEL : READ_AGAIN_LABEL);
  }

  private async fetch(projectId: string, again: boolean): Promise<ArchitectureView> {
    const view = await readArchitecture(projectId, again);
    if (view === undefined) {
      throw new Error(UNREACHABLE);
    }
    return view;
  }

  private draw(view: ArchitectureView): void {
    this._view = view;
    this._refs.problem.description.set(view.problem ?? '');
    this._refs.problem.hidden = view.problem === undefined;
    const accepted = view.problems.filter((problem) => problem.decided === 'accepted');
    this.drawFigures(view, accepted);
    this._refs.preset.value.set(presetOf(view.rules));
    this._refs.groups.replaceChildren(...groupedRules(view.rules).map((group) => this.groupNode(group, view)));
    const labels = new Map(view.rules.map((rule) => [rule.id, rule.label]));
    this._refs.accepted.replaceChildren(
      ...accepted.map((problem) => this.acceptedRow(problem, labels.get(problem.rule) ?? problem.rule))
    );
    this._refs.acceptedEmpty.hidden = accepted.length > 0;
    this._refs.acceptedItem.description.set(accepted.length === 0 ? '' : String(accepted.length));
    this.events.emit('counted', undecidedCount(view.rules));
  }

  /** The figures over the analyses: what to decide on, what was accepted and by whom, how many read, and when. */
  private drawFigures(view: ArchitectureView, accepted: readonly ArchitectureProblem[]): void {
    const byAgent = accepted.filter((problem) => problem.acceptedBy === 'agent').length;
    const undecided = undecidedCount(view.rules);
    const again = createElement(JlButton, {
      attrs: { class: 'again' },
      props: { label: READ_AGAIN_LABEL, size: 'sm' },
    });
    again.events.register('press', () => void this.readAgain());
    const stat = (label: string, value: string, caption = ''): JlStat =>
      createElement(JlStat, { props: { caption, label, tone: 'neutral', value } });
    const toDecide = stat('To decide on', String(undecided), view.more ? 'More than the report lists' : '');
    toDecide.tone.set(undecided > 0 ? 'warn' : 'ok');
    this._refs.figures.replaceChildren(
      toDecide,
      stat('Accepted', String(accepted.length), byAgent === 0 ? '' : `${byAgent} by the agent`),
      stat('Analyses on', `${view.rules.filter((rule) => rule.on).length} / ${view.rules.length}`),
      <div class="read">
        <span class="when">{view.derived === undefined ? NOT_READ : `Code read ${dayOf(view.derived)}`}</span>
        {again}
      </div>
    );
    this.showReading();
  }

  private groupNode(group: CodeHealthGroup, view: ArchitectureView): Node {
    const on = group.rules.filter((rule) => rule.on).length;
    return (
      <section class="group">
        <header class="group-head">
          <h3>{group.label}</h3>
          <span class="group-on">{`${on} of ${group.rules.length} on`}</span>
        </header>
        {group.rules.map((rule) => this.ruleRow(rule, thresholdsOf(view.thresholds, rule.id)))}
      </section>
    );
  }

  /** One analysis: its switch, what it finds now, its thresholds, or the button that opens its written rules. */
  private ruleRow(rule: ArchitectureRule, thresholds: readonly ArchitectureThreshold[]): Node {
    const toggle = createElement(JlSwitch, {
      attrs: { class: 'rule', 'data-rule': rule.id, title: rule.said },
      props: { checked: rule.on, label: rule.label },
    });
    toggle.events.register('change', (on: boolean) => void this.choose({ on, ruleId: rule.id }));
    const found = createElement(JlBadge, {
      attrs: { class: 'found', title: `${rule.found} found now` },
      props: { label: String(rule.found), tone: rule.found === 0 ? 'ok' : 'warn' },
    });
    const written = WRITTEN[rule.id];
    return (
      <div class="row">
        <div class="name">
          {toggle}
          {found}
        </div>
        <div class="limits">
          {written === undefined
            ? thresholds.map((limit) => this.thresholdField(limit))
            : this.writtenButton(rule.id, written.button)}
        </div>
      </div>
    );
  }

  /** A threshold, inline: changing it saves it, and the daemon reads the code again by it. */
  private thresholdField(limit: ArchitectureThreshold): Node {
    const input = createElement(JlNumberInput, {
      attrs: { class: 'threshold', 'data-limit': limit.id, title: limit.said },
      props: {
        label: limit.label,
        max: limit.whole ? null : 1,
        min: limit.whole ? 1 : SHARE_STEP,
        size: 'sm',
        step: limit.whole ? 1 : SHARE_STEP,
        value: limit.value,
      },
    });
    input.events.register('change', (value: number | null) => this.saveThreshold(limit.id, value));
    return (
      <div class="limit" title={limit.said}>
        <span class="limit-name">{limit.label}</span>
        {input}
      </div>
    );
  }

  private writtenButton(ruleId: string, label: string): Node {
    const button = createElement(JlButton, {
      attrs: { class: 'written', 'data-rule': ruleId },
      props: { label, size: 'sm', variant: 'ghost' },
    });
    button.events.register('press', () => this.openWritten(ruleId));
    return button;
  }

  /** The dialog that holds the layers or the forbidden dependencies, as the project wrote them. */
  private openWritten(ruleId: string): void {
    const written = WRITTEN[ruleId];
    const view = this._view;
    if (written === undefined || view === undefined) {
      return;
    }
    this._writing = written.field;
    this._refs.dialog.heading.set(written.heading);
    this._refs.dialogField.label.set(written.heading);
    this._refs.dialogField.hint.set(written.hint);
    this._refs.dialogInput.value.set(view[written.field].join('\n'));
    this._refs.dialog.show();
  }

  private async saveWritten(): Promise<void> {
    const lines = this._refs.dialogInput.value.get().split('\n');
    this._refs.dialog.close();
    await this.choose({ [this._writing]: lines });
  }

  private saveThreshold(id: string, value: number | null): void {
    const project = this.project.get();
    if (!project || value === null) {
      return;
    }
    void this._refs.state.load({
      draw: (view) => this.draw(view),
      fetch: () => this.fetchChoice(project.id, { thresholds: { [id]: value } }),
    });
  }

  /** A preset turns its analyses on and the others off, one choice at a time; Custom changes nothing. */
  private async applyPreset(preset: CodeHealthPreset): Promise<void> {
    const view = this._view;
    if (view === undefined) {
      return;
    }
    for (const change of presetChanges(view.rules, preset)) {
      if (!(await this.choose(change))) {
        return;
      }
    }
  }

  /** One accepted problem: what was found, why and by whom it was accepted, and the button that undoes it. */
  private acceptedRow(problem: ArchitectureProblem, rule: string): Node {
    const unaccept = createElement(JlButton, {
      attrs: { class: 'unaccept' },
      props: { label: 'Unaccept', size: 'sm', variant: 'ghost' },
    });
    unaccept.events.register('press', () => void this.unaccept(problem.id));
    const by = problem.acceptedBy ?? 'person';
    return (
      <div class="accepted-problem" title={problem.suggest}>
        <div class="stated">
          <span class="rule-name">{rule}</span>
          <span class="said">{problemText(problem.said)}</span>
          <span class="reason">{problem.reason ?? ''}</span>
          <span class={`by ${by}`}>{ACCEPTED_BY[by]}</span>
        </div>
        {unaccept}
      </div>
    );
  }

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

  private async fetchChoice(projectId: string, choice: ArchitectureChoiceAsked): Promise<ArchitectureView> {
    const view = await chooseArchitecture(projectId, choice);
    if (view === undefined) {
      throw new Error(UNREACHABLE);
    }
    return view;
  }

  /** Says what the project made of an analysis or of its written rules, and draws what comes back. */
  private async choose(choice: ArchitectureChoiceAsked): Promise<boolean> {
    const project = this.project.get();
    if (!project) {
      return false;
    }
    const view = await chooseArchitecture(project.id, choice);
    if (view === undefined) {
      toast({ heading: UNREACHABLE, tone: 'danger' });
      return false;
    }
    this.draw(view);
    return true;
  }
}

/** A day as the report says it, in the reader's own way of writing one. */
const dayOf = (derived: string): string => new Date(derived).toLocaleString();

ScCodeHealth.register();
