import { createElement, css } from '@jadis/core';
import {
  JlAccordion,
  JlAccordionItem,
  JlBadge,
  JlButton,
  JlDialog,
  JlField,
  JlProgressRing,
  JlTextarea,
} from '@syware/jlib';

import { MAX_TERMINAL_TITLE } from '../../../../shared/protocol/messages.schema';
import { BASE_STYLES, ScElement } from '../../base/sc-element';
import { agentLine } from '../../lib/agents';
import { tokens } from '../../lib/format';
import { openProblems } from '../../lib/project/code-health';
import { contextTone, modelLine, PANEL_PARTS } from '../../lib/view/inspector';
import { problemText } from '../../lib/view/problem-text';
import { ScAgentDetails } from '../chat/sc-agent-details';
import styles from './sc-side-panel.css?inline';

import type { ArchitectureProblem, ArchitectureView } from '../../../../shared/protocol/architecture.schema';
import type { Terminal } from '../../../../shared/protocol/messages.schema';
import type { PresetStatus } from '../../../../shared/protocol/models.schema';
import type { SessionPin, SessionStatus, SessionSummary } from '../../../../shared/protocol/session.schema';
import type { AgentView } from '../../types/conversation.types';
import type { DaemonState } from '../../types/daemon.types';
import type { PanelPart } from '../../types/inspector.types';

const ACTIVITY: Readonly<Record<SessionStatus, string>> = {
  idle: 'Waiting for your message',
  waiting: 'Waiting for you',
  working: 'Working',
};

// The list stays short: the working subagents, then the latest that finished.
const MAX_AGENTS_SHOWN = 4;
// The health section shows the first problems that wait for a decision: the project's page has them all.
const MAX_PROBLEMS_SHOWN = 5;

const ENTER = 'Enter';
const ESCAPE = 'Escape';

const NOT_READ = 'Not read yet.';

/** A day as the report says it, in the reader's own way of writing one. */
const dayOf = (derived: string): string => new Date(derived).toLocaleDateString();

/** A subagent's row: its task in a few words, and what it does now. A press opens its details. */
const agentNode = (agent: AgentView, open: (agent: AgentView) => void): Node => (
  <button
    aria-haspopup="dialog"
    class="agent"
    data-state={agent.state}
    title={agent.description}
    type="button"
    onClick={() => open(agent)}>
    <span class="dot" aria-hidden="true" />
    <span class="who">
      <span class="heading">
        <span class="name">{agent.description}</span>
        <span class="model">{agent.model ?? ''}</span>
      </span>
      <span class="activity">{agentLine(agent)}</span>
    </span>
  </button>
);

type SessionJob = SessionSummary['jobs'][number];

/**
 * Beside a session on a wide screen, an inspector: on top, always, a summary of what one glances at — how full the
 * context is (a ring that turns orange, then red), the model and its llm-server, the branch, the speed of the last
 * reply; under it one part at a time, picked in a select that names it in a word, with a badge beside it for how much
 * the part shown holds: the activity (the agents at work and the commands they left running), the project's terminals,
 * the pins, the UI proposals the agent drew, and the project's code health when its tool is on. The activity shows by
 * itself when subagents start. `stopJob` asks to stop a command; a terminal row opens it, and its own button closes it;
 * a subagent's row opens its task, model, state and calls; a proposal's row opens it in the Mockup dialog.
 */
export class ScSidePanel extends ScElement {
  static readonly selector = 'sc-side-panel';

  // The subagent whose details are open, until another is picked.
  private _shownAgent = '';
  // The problem the person is accepting, while the reason dialog is open.
  private _accepting: ArchitectureProblem | undefined;
  // The reason dialog, made at the first acceptance: a session that never accepts keeps no hidden field.
  private _acceptDialog: JlDialog | undefined;
  private _acceptField: JlField | undefined;
  private _acceptReason: JlTextarea | undefined;

  readonly events = this.useEvents<{
    /** The person accepts a problem the report found: its id and why, kept so it is not proposed again. */
    acceptProblem: { id: string; reason: string };
    closeTerminal: string;
    /** The person has a problem's suggestion done: a session in the project does it. */
    fixProblem: ArchitectureProblem;
    newTerminal: undefined;
    openTerminal: string;
    /** The person takes a pin off: its event's id. */
    removePin: string;
    renameTerminal: { terminalId: string; title: string };
    /** The person wants to see a pinned message: its event's id. */
    showPin: string;
    /** The person wants to see a proposal the agent drew: its name. */
    showMockup: string;
    stopJob: string;
  }>();

  readonly status = this.useChange<SessionStatus>(
    'idle',
    (value) => {
      this._refs.activity.textContent = ACTIVITY[value];
      this.reflect('status', value);
    },
    { immediate: true }
  );
  readonly daemon = this.useChange<DaemonState>({ kind: 'unknown' }, () => this.render(), { immediate: true });
  readonly agents = this.useChange<AgentView[]>([], (agents, before) => {
    this._refs.subagents.replaceChildren(
      ...agents.slice(0, MAX_AGENTS_SHOWN).map((agent) => agentNode(agent, (picked) => this.openAgent(picked)))
    );
    this._refs.details.agent.set(agents.find((agent) => agent.id === this._shownAgent));
    // Agents starting work bring the activity drawer forward, whatever drawer was open.
    if (working(agents) > working(before ?? [])) {
      this.itemOf('activity').open.set(true);
    }
    this.renderParts();
  });
  /** What git says of the session's folder, in a few words: its branch, ahead or behind, what changed. */
  readonly git = this.useChange('', (line) => {
    this._refs.git.textContent = line;
    this._refs.git.title = line;
    this._refs.git.hidden = line === '';
  });
  /** The prompt tokens of the last reply: the conversation so far. */
  readonly used = this.useChange(0, () => this.render());
  /** How fast the last reply came and how much of its prompt was kept, as llm-server said; empty when it did not. */
  readonly speed = this.useChange('', (line) => {
    this._refs.speed.textContent = line;
    this._refs.speed.title = line;
    this._refs.speed.hidden = line === '';
  });
  /** The session's main model, as its llm-server says now: the context it holds, and the model before any request. */
  readonly main = this.useChange<PresetStatus | undefined>(undefined, () => this.render());
  /** The commands the agent left running in the background. */
  readonly jobs = this.useChange<SessionJob[]>([], (jobs) => this.renderJobs(jobs));
  /** The project's terminals, as the daemon lists them: the section shows while the session has a project. */
  readonly terminals = this.useChange<Terminal[]>([], () => this.renderTerminals(), { immediate: true });
  /** Whether the session works in a project: a chat has none, and opens no terminal. */
  readonly canTerminal = this.useChange(false, () => this.renderTerminals(), { immediate: true });
  /** The messages the person pinned, in the order they pinned them. */
  readonly pins = this.useChange<SessionPin[]>([], (pins) => this.renderPins(pins), { immediate: true });
  /** The UI proposals the agent drew, newest first: the part shows only while there are some. */
  readonly mockups = this.useChange<string[]>([], (names, before) => this.renderMockups(names, before), {
    immediate: true,
  });
  /** What the project keeps of its structure: nothing when it has none to show, and so no section. */
  readonly architecture = this.useChange<ArchitectureView | undefined>(undefined, () => this.renderArchitecture());

  private readonly _refs = this.useRefs((ref) => ({
    activity: ref('.main .activity'),
    architectureWhen: ref('.when'),
    details: ref(ScAgentDetails),
    git: ref('.git'),
    jobs: ref('.jobs'),
    jobsBlock: ref('.background'),
    mockups: ref('.mockups'),
    model: ref('.model-line'),
    newTerminal: ref<JlButton>('.new-terminal'),
    of: ref('.of'),
    pins: ref('.pins'),
    problems: ref('.problems'),
    problemsMore: ref('.more'),
    ring: ref(JlProgressRing),
    speed: ref('.speed'),
    subagents: ref('.subagents'),
    terminals: ref('.terminals'),
    used: ref('.used'),
  }));

  templateHtml(): Node {
    return (
      <>
        <section class="summary" aria-label="Session">
          <JlProgressRing class="ring" size={56} thickness={6} showValue label="Context used" />
          <div class="facts">
            <p class="context">
              <strong class="used" /> <span class="of" />
            </p>
            <p class="model-line" />
            <p class="git" hidden />
            <p class="speed" hidden />
          </div>
        </section>
        <JlAccordion class="sections" variant="bordered">
          <JlAccordionItem class="part" data-part="activity" heading="Activity" open>
            <JlBadge class="count" slot="icon" hidden />
            <div class="body">
              <div class="agent main">
                <span class="dot" aria-hidden="true" />
                <div class="stated">
                  <p class="heading">
                    <span class="name">main</span>
                  </p>
                  <p class="activity" />
                </div>
              </div>
              <div class="subagents" />
              <div class="background" hidden>
                <p class="label">Running in the background</p>
                <div class="jobs" />
              </div>
            </div>
          </JlAccordionItem>
          <JlAccordionItem class="part" data-part="terminals" heading="Terminals" hidden>
            <JlBadge class="count" slot="icon" hidden />
            <div class="body">
              <div class="terminals" />
              <JlButton class="new-terminal" icon="plus" label="New terminal" variant="ghost" size="sm" />
            </div>
          </JlAccordionItem>
          <JlAccordionItem class="part" data-part="pins" heading="Pins" hidden>
            <JlBadge class="count" slot="icon" hidden />
            <div class="body">
              <div class="pins" />
              <p class="none">Pin a message to come back to it.</p>
            </div>
          </JlAccordionItem>
          <JlAccordionItem class="part" data-part="mockup" heading="Mockup" hidden>
            <JlBadge class="count" slot="icon" hidden />
            <div class="body">
              <div class="mockups" />
            </div>
          </JlAccordionItem>
          <JlAccordionItem class="part" data-part="health" heading="Health" hidden>
            <JlBadge class="count" slot="icon" hidden />
            <div class="body">
              <p class="when" />
              <div class="problems" />
              <p class="more" hidden />
            </div>
          </JlAccordionItem>
        </JlAccordion>
        <ScAgentDetails />
      </>
    );
  }

  templateCss(): string {
    return css`${BASE_STYLES}${styles}`;
  }

  onConnect(): void {
    this._refs.newTerminal.events.register('press', () => this.events.emit('newTerminal'));
    this.renderParts();
  }

  /**
   * The drawers under the summary: the activity always, the terminals of a session with a project, pins and mockups
   * once there are some, the project's health when it has a report. Each says how much it holds in a badge, and only
   * one is open at a time.
   */
  private renderParts(): void {
    const problems = this.openProblems();
    const held: Readonly<Record<PanelPart, number | undefined>> = {
      activity: this.agents.get().length + this.jobs.get().length,
      health: problems?.length,
      mockup: this.mockups.get().length,
      pins: this.pins.get().length,
      terminals: this.canTerminal.get() ? this.terminals.get().length : undefined,
    };
    const shown: Readonly<Record<PanelPart, boolean>> = {
      activity: true,
      health: problems !== undefined,
      mockup: (held.mockup ?? 0) > 0,
      pins: (held.pins ?? 0) > 0,
      terminals: held.terminals !== undefined,
    };
    for (const part of PANEL_PARTS) {
      this.itemOf(part).hidden = !shown[part];
      const count = held[part] ?? 0;
      const badge = this.getElement<JlBadge>(`.part[data-part="${part}"] .count`);
      badge.label.set(count === 0 ? '' : String(count));
      badge.hidden = count === 0;
    }
  }

  /** One drawer of the panel, by its part. */
  private itemOf(part: PanelPart): JlAccordionItem {
    return this.getElement<JlAccordionItem>(`.part[data-part="${part}"]`);
  }

  /** Opens the reason dialog of one problem: accepting it needs a reason the project keeps. */
  private openAccept(problem: ArchitectureProblem): void {
    const dialog = this.acceptDialog();
    this._accepting = problem;
    this._acceptField?.error.set('');
    this._acceptReason?.value.set('');
    dialog.show();
  }

  /** Closes the reason dialog, and forgets the problem it was about. */
  private closeAccept(): void {
    this._accepting = undefined;
    this._acceptField?.error.set('');
  }

  /** Accepts the problem the dialog is about, once a reason says why. */
  private confirmAccept(): void {
    const problem = this._accepting;
    if (problem === undefined) {
      return;
    }
    const reason = this._acceptReason?.value.get().trim() ?? '';
    if (reason === '') {
      this._acceptField?.error.set('Say why you accept it.');
      return;
    }
    this.events.emit('acceptProblem', { id: problem.id, reason });
    this._acceptDialog?.close();
  }

  /**
   * The reason dialog, made the first time a problem is accepted: a session that never accepts it keeps no hidden
   * field of its own, which the app's own pages would otherwise count among their text areas.
   */
  private acceptDialog(): JlDialog {
    if (this._acceptDialog !== undefined) {
      return this._acceptDialog;
    }
    const reason = createElement(JlTextarea, {
      attrs: { class: 'accept-reason' },
      props: { required: true, rows: 3 },
    });
    const field = createElement(JlField, {
      attrs: { class: 'accept-field' },
      props: { hint: 'A false positive, or a problem you chose to live with.', label: 'Why accept it?' },
    });
    field.append(reason);
    const cancel = createElement(JlButton, {
      attrs: { class: 'accept-cancel', slot: 'actions' },
      props: { label: 'Cancel' },
    });
    const confirm = createElement(JlButton, {
      attrs: { class: 'accept-confirm', slot: 'actions' },
      props: { label: 'Accept', variant: 'primary' },
    });
    const dialog = createElement(JlDialog, {
      attrs: { class: 'accept-dialog' },
      props: {
        description: 'The agent stops proposing it, and the project keeps why you accepted it.',
        heading: 'Accept this problem',
      },
    });
    dialog.append(field, cancel, confirm);
    cancel.events.register('press', () => dialog.close());
    confirm.events.register('press', () => this.confirmAccept());
    dialog.events.register('close', () => this.closeAccept());
    this.shadowRoot?.append(dialog);
    this._acceptDialog = dialog;
    this._acceptField = field;
    this._acceptReason = reason;
    return dialog;
  }

  /** A subagent's row was pressed: its details open, and follow it while it works. */
  private openAgent(agent: AgentView): void {
    this._shownAgent = agent.id;
    this._refs.details.show(agent);
  }

  /** A terminal: its name opens it, the pencil renames it in place, the × ends its shell. */
  private terminalNode(terminal: Terminal): Node {
    const open = createElement(JlButton, {
      attrs: { class: 'open' },
      props: { label: terminal.title, size: 'sm', variant: 'ghost' },
    });
    open.events.register('press', () => this.events.emit('openTerminal', terminal.id));
    const name = document.createElement('input');
    name.className = 'name';
    name.hidden = true;
    name.maxLength = MAX_TERMINAL_TITLE;
    name.setAttribute('aria-label', `Rename ${terminal.title}`);
    this.on(name, 'keydown', (event) => this.nameKeys(event, terminal, name, open));
    this.on(name, 'blur', () => this.saveName(terminal, name, open));
    const rename = createElement(JlButton, {
      attrs: { class: 'rename' },
      props: { hint: `Rename ${terminal.title}`, icon: 'pencil', size: 'sm', variant: 'ghost' },
    });
    rename.events.register('press', () => this.editName(terminal, name, open));
    const close = createElement(JlButton, {
      attrs: { class: 'close' },
      props: { hint: `Close ${terminal.title}`, icon: 'x', size: 'sm', variant: 'ghost' },
    });
    close.events.register('press', () => this.events.emit('closeTerminal', terminal.id));
    return (
      <div
        class="terminal"
        data-failed={String(terminal.state.kind === 'exited' && terminal.state.code !== 0)}
        data-state={terminal.state.kind}
        title={terminal.cwd}>
        <span class="dot" aria-hidden="true" />
        {open}
        {name}
        {rename}
        {close}
      </div>
    );
  }

  /** The name becomes a field, in the row it belongs to: Enter or leaving it keeps the new one. */
  private editName(terminal: Terminal, name: HTMLInputElement, open: JlButton): void {
    name.value = terminal.title;
    open.hidden = true;
    name.hidden = false;
    name.focus();
    name.select();
  }

  private nameKeys(event: KeyboardEvent, terminal: Terminal, name: HTMLInputElement, open: JlButton): void {
    if (event.key === ESCAPE) {
      this.cancelName(name, open);
      return;
    }
    if (event.key !== ENTER) {
      return;
    }
    event.preventDefault();
    this.saveName(terminal, name, open);
  }

  /** Keeps a new, non-empty name; Enter then the blur that follows save once. */
  private saveName(terminal: Terminal, name: HTMLInputElement, open: JlButton): void {
    if (name.hidden) {
      return;
    }
    const title = name.value.trim();
    this.cancelName(name, open);
    if (title === '' || title === terminal.title) {
      return;
    }
    this.events.emit('renameTerminal', { terminalId: terminal.id, title });
  }

  private cancelName(name: HTMLInputElement, open: JlButton): void {
    name.hidden = true;
    open.hidden = false;
  }

  private renderTerminals(): void {
    const terminals = this.terminals.get();
    this._refs.terminals.replaceChildren(...terminals.map((terminal) => this.terminalNode(terminal)));
    if (this.isConnected) {
      this.renderParts();
    }
  }

  /** A pin: its message's first words open it, the × takes it off. */
  private pinNode(pin: SessionPin): Node {
    const open = createElement(JlButton, {
      attrs: { class: 'open' },
      props: { hint: 'Go to this message', label: pin.label, size: 'sm', variant: 'ghost' },
    });
    open.events.register('press', () => this.events.emit('showPin', pin.id));
    const remove = createElement(JlButton, {
      attrs: { class: 'close' },
      props: { hint: 'Remove this pin', icon: 'x', size: 'sm', variant: 'ghost' },
    });
    remove.events.register('press', () => this.events.emit('removePin', pin.id));
    return (
      <div class="pin" title={pin.label}>
        {open}
        {remove}
      </div>
    );
  }

  private renderPins(pins: readonly SessionPin[]): void {
    this._refs.pins.replaceChildren(...pins.map((pin) => this.pinNode(pin)));
    this.getElement<HTMLElement>('.pins + .none').hidden = pins.length > 0;
    if (this.isConnected) {
      this.renderParts();
    }
  }

  /** A proposal: its name opens it in the Mockup dialog, over the session. */
  private mockupNode(name: string): Node {
    const open = createElement(JlButton, {
      attrs: { class: 'open' },
      props: { block: true, icon: 'image', label: name, size: 'sm', variant: 'ghost' },
    });
    open.events.register('press', () => this.events.emit('showMockup', name));
    return open;
  }

  private renderMockups(names: readonly string[], before: readonly string[] | undefined): void {
    this._refs.mockups.replaceChildren(...names.map((name) => this.mockupNode(name)));
    // A proposal newly drawn opens its drawer, as the dialog over the session opens.
    if (names.length > (before ?? []).length) {
      this.itemOf('mockup').open.set(true);
    }
    if (this.isConnected) {
      this.renderParts();
    }
  }

  /** A command, and its stop button: a button keeps its clicks to itself, so each says which command it stops. */
  private jobNode(job: SessionJob): Node {
    const stop = createElement(JlButton, {
      attrs: { class: 'stop' },
      props: { hint: `Stop ${job.command}`, icon: 'stop', size: 'sm', variant: 'ghost' },
    });
    stop.events.register('press', () => this.events.emit('stopJob', job.id));
    return (
      <div class="job" title={job.command}>
        <span class="dot" aria-hidden="true" />
        <code class="command">{job.command}</code>
        {stop}
      </div>
    );
  }

  private renderJobs(jobs: readonly SessionJob[]): void {
    this._refs.jobsBlock.hidden = jobs.length === 0;
    this._refs.jobs.replaceChildren(...jobs.map((job) => this.jobNode(job)));
    this.renderParts();
  }

  /**
   * One problem: the analysis that found it, what it says and what could be done, and the two things the person may
   * do about it. jlib's events do not bubble, so each button knows its own problem.
   */
  private problemNode(problem: ArchitectureProblem, rule: string): Node {
    const fix = createElement(JlButton, {
      attrs: { class: 'fix' },
      props: { label: 'Fix it', size: 'sm', variant: 'primary' },
    });
    fix.events.register('press', () => this.events.emit('fixProblem', problem));
    const accept = createElement(JlButton, {
      attrs: { class: 'accept' },
      props: { label: 'Accept', size: 'sm', variant: 'ghost' },
    });
    accept.events.register('press', () => this.openAccept(problem));
    return (
      <div class="problem">
        <div class="stated">
          <span class="rule">{rule}</span>
          <span class="said">{problemText(problem.said)}</span>
          <span class="suggest">{problemText(problem.suggest)}</span>
        </div>
        <div class="acts">
          {fix}
          {accept}
        </div>
      </div>
    );
  }

  /** The problems of the project still to decide on; nothing while its structure is not known. */
  private openProblems(): ArchitectureProblem[] | undefined {
    const view = this.architecture.get();
    return view === undefined ? undefined : openProblems(view.problems);
  }

  /** The project's structure: when its code was read, how many folders, and the problems worth a decision. */
  private renderArchitecture(): void {
    const view = this.architecture.get();
    this.renderParts();
    if (view === undefined) {
      return;
    }
    this._refs.architectureWhen.textContent =
      view.derived === undefined ? NOT_READ : `Read on ${dayOf(view.derived)} · ${view.folders.length} folders`;
    const labels = new Map(view.rules.map((rule) => [rule.id, rule.label]));
    const open = openProblems(view.problems);
    this._refs.problems.replaceChildren(
      ...open
        .slice(0, MAX_PROBLEMS_SHOWN)
        .map((problem) => this.problemNode(problem, labels.get(problem.rule) ?? problem.rule))
    );
    const more = open.length - MAX_PROBLEMS_SHOWN;
    this._refs.problemsMore.hidden = more <= 0;
    this._refs.problemsMore.textContent =
      more <= 0 ? '' : `${more} more ${more === 1 ? 'problem' : 'problems'} in the project’s Code health.`;
  }

  /** The summary: how full the context is, in the ring and in words, and the model with the llm-server it is on. */
  private render(): void {
    const used = this.used.get();
    const main = this.main.get();
    const capacity = main?.contextTokens;
    this._refs.used.textContent = tokens(used);
    this._refs.of.textContent = capacity ? `/ ${tokens(capacity)} tokens` : 'tokens';
    this._refs.ring.max.set(capacity ?? 1);
    this._refs.ring.value.set(capacity ? Math.min(used, capacity) : 0);
    this._refs.ring.tone.set(contextTone(used, capacity));
    const model = modelLine(main, this.daemon.get());
    this._refs.model.textContent = model;
    this._refs.model.title = model;
  }
}

ScSidePanel.register();

/** How many subagents work now. */
const working = (agents: readonly AgentView[]): number =>
  agents.filter((agent) => agent.state === 'working').length;
