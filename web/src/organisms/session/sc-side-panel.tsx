import { createElement, css } from '@jadis/core';
import { JlAccordionItem, JlBadge, JlButton, JlDialog, JlField, JlProgress, JlTextarea } from '@syware/jlib';

import { MAX_TERMINAL_TITLE } from '../../../../shared/protocol/messages.schema';
import { BASE_STYLES, ScElement } from '../../base/sc-element';
import { agentLine } from '../../lib/agents';
import { daemonLine, hostOf } from '../../lib/daemon-lines';
import { tokens } from '../../lib/format';
import { ScAgentDetails } from '../chat/sc-agent-details';
import styles from './sc-side-panel.css?inline';

import type { ArchitectureProblem, ArchitectureView } from '../../../../shared/protocol/architecture.schema';
import type { Terminal } from '../../../../shared/protocol/messages.schema';
import type { PresetStatus, SourceStatus } from '../../../../shared/protocol/models.schema';
import type { SessionPin, SessionStatus, SessionSummary } from '../../../../shared/protocol/session.schema';
import type { AgentView } from '../../types/conversation.types';
import type { DaemonState } from '../../types/daemon.types';

const ACTIVITY: Readonly<Record<SessionStatus, string>> = {
  idle: 'Waiting for your message',
  waiting: 'Waiting for you',
  working: 'Working',
};

// The list stays short: the working subagents, then the latest that finished.
const MAX_AGENTS_SHOWN = 4;

const ENTER = 'Enter';
const ESCAPE = 'Escape';

const NOT_READ = 'Not read yet.';

/** A section's count, as the badge of its heading: no badge while there is nothing inside it. */
const count = (badge: JlBadge, inside: number, more = false): void => {
  badge.label.set(inside === 0 ? '' : `${inside}${more ? '+' : ''}`);
  badge.hidden = inside === 0;
};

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

const CONNECTED = 'Connected';
const UNREACHABLE = 'Unreachable';

/** An llm-server the agents ask: its name, whether it answers, and its address under them. */
const serverNode = (source: SourceStatus): Node => (
  <div class="server" data-reachable={String(source.reachable)} title={source.url}>
    <span class="dot" aria-hidden="true" />
    <div class="stated">
      <p class="heading">
        <span class="name">{source.name}</span>
        <span class="state">{source.reachable ? CONNECTED : UNREACHABLE}</span>
      </p>
      <p class="address">{hostOf(source.url)}</p>
    </div>
  </div>
);

type SessionJob = SessionSummary['jobs'][number];

/**
 * Beside a session on a wide screen, each part under its own heading that opens and closes: the pins, the agents at
 * work, the commands they left running, the project's terminals, the llm-servers and whether they answer, the
 * project's structure when its tool is on, and how full the context is. A heading's badge says how much the part
 * holds. `stopJob` asks to stop a command; a terminal row opens it, and its own button closes it; a subagent's row
 * opens its task, model, state and calls.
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
  readonly daemon = this.useChange<DaemonState>(
    { kind: 'unknown' },
    (state) => {
      this.renderServers(state);
      this.render();
    },
    { immediate: true }
  );
  readonly agents = this.useChange<AgentView[]>([], (agents) => {
    this._refs.subagents.replaceChildren(
      ...agents.slice(0, MAX_AGENTS_SHOWN).map((agent) => agentNode(agent, (picked) => this.openAgent(picked)))
    );
    count(this._refs.agentsCount, agents.length);
    this._refs.details.agent.set(agents.find((agent) => agent.id === this._shownAgent));
  });
  /** The prompt tokens of the last reply: the conversation so far. */
  readonly used = this.useChange(0, () => this.render());
  /** How fast the last reply came and how much of its prompt was kept, as llm-server said; empty when it did not. */
  readonly speed = this.useChange('', (line) => {
    this._refs.speed.textContent = line;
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
  /** What the project keeps of its structure: nothing when it has none to show, and so no section. */
  readonly architecture = this.useChange<ArchitectureView | undefined>(undefined, () => this.renderArchitecture());

  private readonly _refs = this.useRefs((ref) => ({
    activity: ref('.main .activity'),
    agentsCount: ref<JlBadge>('.agents-count'),
    architectureCount: ref<JlBadge>('.architecture-count'),
    architectureSection: ref<JlAccordionItem>('.architecture-section'),
    architectureWhen: ref('.when'),
    context: ref(JlProgress),
    details: ref(ScAgentDetails),
    jobs: ref('.jobs'),
    jobsCount: ref<JlBadge>('.jobs-count'),
    jobsSection: ref<JlAccordionItem>('.background'),
    newTerminal: ref<JlButton>('.new-terminal'),
    of: ref('.of'),
    pins: ref('.pins'),
    pinsCount: ref<JlBadge>('.pins-count'),
    pinsSection: ref<JlAccordionItem>('.pins-section'),
    problems: ref('.problems'),
    servers: ref('.servers'),
    serversCount: ref<JlBadge>('.servers-count'),
    speed: ref('.speed'),
    subagents: ref('.subagents'),
    terminals: ref('.terminals'),
    terminalsCount: ref<JlBadge>('.terminals-count'),
    terminalsSection: ref<JlAccordionItem>('.terminals-section'),
    used: ref('.used'),
    version: ref('.version'),
  }));

  templateHtml(): Node {
    return (
      <>
        <JlAccordionItem class="pins-section" heading="Pins" hidden>
          <JlBadge class="pins-count" slot="icon" />
          <div class="pins" />
        </JlAccordionItem>
        <JlAccordionItem class="agents-section" heading="Agents">
          <JlBadge class="agents-count" slot="icon" />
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
          </div>
        </JlAccordionItem>
        <JlAccordionItem class="background" heading="Running in the background" hidden>
          <JlBadge class="jobs-count" slot="icon" />
          <div class="body">
            <div class="jobs" />
          </div>
        </JlAccordionItem>
        <JlAccordionItem class="terminals-section" heading="Terminals" hidden>
          <JlBadge class="terminals-count" slot="icon" />
          <div class="body">
            <div class="terminals" />
            <JlButton class="new-terminal" icon="plus" label="New terminal" variant="ghost" size="sm" />
          </div>
        </JlAccordionItem>
        <JlAccordionItem class="servers-section" heading="llm-server">
          <JlBadge class="servers-count" slot="icon" />
          <div class="body">
            <div class="servers" />
          </div>
        </JlAccordionItem>
        <JlAccordionItem class="architecture-section" heading="Code health" hidden>
          <JlBadge class="architecture-count" slot="icon" />
          <div class="body">
            <p class="when" />
            <div class="problems" />
          </div>
        </JlAccordionItem>
        <JlAccordionItem class="context-section" heading="Context">
          <div class="body">
            <p>
              <strong class="used" /> <span class="of" />
            </p>
            <JlProgress size="sm" />
            <p class="speed" hidden />
          </div>
        </JlAccordionItem>
        <p class="version" />
        <ScAgentDetails />
      </>
    );
  }

  templateCss(): string {
    return css`${BASE_STYLES}${styles}`;
  }

  onConnect(): void {
    this._refs.newTerminal.events.register('press', () => this.events.emit('newTerminal'));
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
    this._refs.terminalsSection.hidden = !this.canTerminal.get();
    count(this._refs.terminalsCount, terminals.length);
    this._refs.terminals.replaceChildren(...terminals.map((terminal) => this.terminalNode(terminal)));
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
    this._refs.pinsSection.hidden = pins.length === 0;
    count(this._refs.pinsCount, pins.length);
    this._refs.pins.replaceChildren(...pins.map((pin) => this.pinNode(pin)));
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
    this._refs.jobsSection.hidden = jobs.length === 0;
    count(this._refs.jobsCount, jobs.length);
    this._refs.jobs.replaceChildren(...jobs.map((job) => this.jobNode(job)));
  }

  /** Each llm-server and whether it answers; while the daemon does not, what the app knows of it. */
  private renderServers(state: DaemonState): void {
    const servers =
      state.kind === 'ready'
        ? state.status.llama.sources.map(serverNode)
        : [<p class="servers-note">{daemonLine(state).text}</p>];
    count(this._refs.serversCount, state.kind === 'ready' ? state.status.llama.sources.length : 0);
    this._refs.servers.replaceChildren(...servers);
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
    const accepted = problem.decided === 'accepted';
    const accept = createElement(JlButton, {
      attrs: { class: 'accept' },
      props: {
        disabled: accepted,
        label: accepted ? 'Accepted' : 'Accept',
        size: 'sm',
        variant: accepted ? 'primary' : 'ghost',
      },
    });
    accept.events.register('press', () => this.openAccept(problem));
    return (
      <div class="problem" title={problem.suggest}>
        <div class="stated">
          <span class="rule">{rule}</span>
          <span class="said">{problem.said}</span>
          <span class="reason" hidden={problem.reason === undefined}>
            {problem.reason ?? ''}
          </span>
          <span class="suggest">{problem.suggest}</span>
        </div>
        <div class="acts">
          {fix}
          {accept}
        </div>
      </div>
    );
  }

  /** The project's structure: when its code was read, how many folders, and the problems worth a decision. */
  private renderArchitecture(): void {
    const view = this.architecture.get();
    this._refs.architectureSection.hidden = view === undefined;
    if (view === undefined) {
      return;
    }
    count(this._refs.architectureCount, view.problems.length, view.more);
    this._refs.architectureWhen.textContent =
      view.derived === undefined ? NOT_READ : `Read on ${dayOf(view.derived)} · ${view.folders.length} folders`;
    const labels = new Map(view.rules.map((rule) => [rule.id, rule.label]));
    this._refs.problems.replaceChildren(
      ...view.problems.map((problem) => this.problemNode(problem, labels.get(problem.rule) ?? problem.rule))
    );
  }

  private render(): void {
    const state = this.daemon.get();
    const status = state.kind === 'ready' ? state.status : undefined;
    const used = this.used.get();
    const capacity = this.main.get()?.contextTokens;
    this._refs.used.textContent = tokens(used);
    this._refs.of.textContent = capacity ? `of ${tokens(capacity)} tokens` : 'tokens';
    this._refs.context.max.set(capacity ?? 1);
    this._refs.context.value.set(capacity ? Math.min(used, capacity) : 0);
    this._refs.version.textContent = status?.version === undefined ? '' : `swcode ${status.version}`;
  }
}

ScSidePanel.register();
