import { css } from '@jadis/core';
import { JlAlert, JlBadge, JlButton, JlDrawer, JlProgressRing, toast } from '@syware/jlib';

import { MAX_TERMINAL_TITLE } from '../../../../shared/protocol/messages.schema';
import { BASE_STYLES, ScElement } from '../../base/sc-element';
import { agentsOf } from '../../lib/agents';
import { SESSION_COMMANDS } from '../../lib/commands';
import { contextText, speedLine } from '../../lib/format';
import { gitLine } from '../../lib/git-state';
import { mockupOf } from '../../lib/mockups';
import { currentPlan } from '../../lib/plan';
import { presetOf, presetStatusOf } from '../../lib/presets';
import { PROJECT_COLOR_VALUES, projectColor, projectMark } from '../../lib/project/nav-projects';
import { projectFolderOf } from '../../lib/project-groups';
import { skillsOn } from '../../lib/project-skills';
import { canDeleteSession, deleteHintOf, liveStatus, SESSION_STATUS_LOOKS } from '../../lib/session-status';
import { contextTone } from '../../lib/view/inspector';
import { ScSessionTodos } from '../../molecules/sc-session-todos';
import { ScTitle } from '../../molecules/sc-title';
import { ScArcade } from '../../organisms/sc-arcade';
import { ScComposer } from '../../organisms/sc-composer';
import { ScConversation } from '../../organisms/sc-conversation';
import { ScMockup } from '../../organisms/sc-mockup';
import { ScPeek } from '../../organisms/sc-peek';
import { ScPlan } from '../../organisms/sc-plan';
import { ScReview } from '../../organisms/sc-review';
import { ScSessionInfo } from '../../organisms/sc-session-info';
import { ScSidePanel } from '../../organisms/sc-side-panel';
import { ScTerminal } from '../../organisms/sc-terminal';
import { ScWorkflowRun } from '../../organisms/sc-workflow-run';
import { daemon, daemonBus } from '../../services/daemon';
import { daemonState, daemonStatusBus } from '../../services/daemon-status';
import { readMockups } from '../../services/mockups';
import { hrefOf, navigate, newPathOf, projectPath } from '../../services/navigation';
import { presetChoices, presetsBus } from '../../services/presets';
import {
  architectureBus,
  architectureFixPrompt,
  decideArchitecture,
  fixArchitectureProblem,
  keptArchitecture,
  readArchitecture,
} from '../../services/project-architecture';
import { projectAt, projectListBus } from '../../services/project-list';
import { foundSkills, projectSkillsBus, readProjectSkills } from '../../services/project-skills';
import { addProjectTodo } from '../../services/project-todos';
import { markSeen } from '../../services/seen-sessions';
import { deleteSession } from '../../services/session-delete';
import { findSession, sessionListBus } from '../../services/session-list';
import { restoreCheckpoint } from '../../services/session-restore';
import { sessionRevealBus, takeReveal } from '../../services/session-reveal';
import { sessionLeft, sessionShown } from '../../services/session-stream';
import { SIDE_PANEL_NARROW, setSidePanelOpen, sidePanelChoice } from '../../services/side-panel';
import { allTerminals, terminalKey, terminalListBus, terminalsIn } from '../../services/terminals';
import styles from './session-page.css?inline';

import type { ArchitectureView } from '../../../../shared/protocol/architecture.schema';
import type {
  ClientMessage,
  HistoryPart,
  ServerMessage,
  Terminal,
} from '../../../../shared/protocol/messages.schema';
import type { Project } from '../../../../shared/protocol/project.schema';
import type {
  DiffDisplay,
  SessionEvent,
  SessionEventKind,
  SessionKind,
  SessionSummary,
} from '../../../../shared/protocol/session.schema';
import type { PromptDraft } from '../../types/composer.types';
import type { GitState } from '../../types/git-state.types';
import type { ServerHandlers, ServerMessageMap } from '../../types/page.types';
import type { TerminalSize } from '../../types/terminal.types';

const NOT_FOUND = 'This session is not on the daemon.';
const NO_PROJECT = 'This session works in no project: a todo needs one.';
// A share of the context, as the header words it.
const PERCENT = 100;
const REVIEW_HINT = 'What the workspace has uncommitted, to review and commit';
const INFO_HINT = 'Where this session works: its git, its project and its computer';
const COMMITTED = 'The changes are committed';
const VISIBILITY_CHANGE = 'visibilitychange';
// On the host while the side panel is hidden.
const PANEL_CLOSED = 'panel-closed';
// What a terminal the person opens starts with, until its view says how big it is.
const NEW_TERMINAL_COLUMNS = 80;
const NEW_TERMINAL_ROWS = 24;
// How many events a session page opens with, and how many each scroll to the top brings: the same for both, so a
// page is enough to read through before the next is asked, and few enough for a long session to show at once.
const HISTORY_EVENTS = 120;
// How long the page waits, once a tool of a turn finished, before it asks the daemon again (git, the proposals): a
// command can commit or change files mid-turn, and a burst of tools then makes one ask, not one each.
const AFTER_TOOL_MS = 2000;
// The events that can change the plan above the composer: a new turn hides the last one, a plan call shows its own.
const PLAN_EVENTS: ReadonlySet<SessionEventKind> = new Set(['turnStarted', 'toolFinished']);
const SUBAGENT_EVENTS: ReadonlySet<SessionEventKind> = new Set([
  'subagentQueued',
  'subagentStarted',
  'subagentActivity',
  'subagentFinished',
]);

/**
 * The prompt tokens of the last reply, plus its own: how much of the context the conversation fills. None after a
 * summary, until the next reply counts again.
 */
const usedTokens = (events: readonly SessionEvent[]): number => {
  const last = events.findLast(
    (event) =>
      event.kind === 'contextCompacted' || (event.kind === 'assistantMessage' && event.usage !== undefined)
  );
  return last?.kind === 'assistantMessage' && last.usage
    ? last.usage.promptTokens + last.usage.completionTokens
    : 0;
};

/** The last reply's tokens and times, as llm-server gave them: how fast the model is now, and whether its cache holds. */
const lastUsage = (events: readonly SessionEvent[]) =>
  events.findLast((event) => event.kind === 'assistantMessage' && event.usage !== undefined);

/** The settings a session made by /new takes from the one it was typed in: a chat's place and permissions are none. */
const sameSettings = (session: SessionSummary): ClientMessage => ({
  concise: session.concise,
  kind: session.kind,
  thinking: session.thinking,
  type: 'createSession',
  ...(session.preset === '' ? {} : { preset: session.preset }),
  ...(session.kind === 'code'
    ? { host: session.host, mode: session.mode, workspace: projectFolderOf(session) }
    : {}),
  // A session of a worktree's own starts the next one in a worktree of its own too.
  ...(session.worktreeOf === undefined ? {} : { worktree: true }),
});

/**
 * One session: its conversation, the composer under it, and on a wide screen what the agent runs on. A chat shows no
 * folder, and has no /peek: its turns are short.
 */
export class SessionPage extends ScElement {
  static readonly selector = 'session-page';

  private _sessionId = '';
  // The peeks this page asked, to name each: their answers come to this page alone.
  private _peeks = 0;
  private _used = 0;
  // The project whose skills this page read for the composer: they are read again for another one.
  private _skillsOf: string | undefined;
  // The session's events the page holds, oldest first: the side panel lists its subagents from them, and its token
  // count and plan come from them. Older pages are added in front as the person scrolls up.
  private _events: SessionEvent[] = [];
  // Whether git was asked about the workspace once the session was known: later asks follow what may change it.
  private _gitAsked = false;
  // Where the workspace stands in git, as the daemon last said: the header's info button opens it.
  private _git: GitState | undefined;
  // The ask of git that waits for a burst of tools to settle, while one is planned.
  private _gitTimer: number | undefined;
  // The ask of the proposals that waits the same way, and the session the panel lists them for.
  private _mockupTimer: number | undefined;
  private _mockupsOf = '';
  // The project whose structure this page asked for, so a late answer of another one is dropped.
  private _architectureOf: string | undefined;
  // What the side panel shows of the project's structure, drawn again only when it changes.
  private _architecture: ArchitectureView | undefined;
  // How many events the session holds before the ones this page has: with them, how far into the session it is.
  private _keptBack = 0;
  // Whether this page has its history yet: a search's match is marked once it has.
  private _opened = false;
  // Whether this page counts among those that show its session, from its connection to its leaving.
  private _showing = false;
  // The event a search found in this session, until the conversation is drawn and marks it.
  private _found = '';
  // The terminal drawn in the conversation's room, if one is; and whether the next terminalOpened is one this page
  // just asked for, which it then shows.
  private _shownTerminal = '';
  private _openingTerminal = false;
  // What the panel lists and the view shows of the terminals: drawn again only when it changes, since the session's
  // list changes at every event of a turn.
  private _terminalsKey = '';
  // Whether the page is narrow enough that the panel slides over it, in a drawer, rather than standing beside it.
  private _panelNarrow = false;

  readonly route = this.useAttributes({
    id: (id) => {
      this._sessionId = id ?? '';
      this._refs.conversation.session.set(this._sessionId);
      this._refs.composer.draftPlace.set(this._sessionId);
    },
  });

  private readonly _handlers: ServerHandlers = {
    assistantDelta: (message) =>
      this.forThisSession(message.sessionId, () => this._refs.conversation.delta(message.messageId, message.text)),
    // How a commit of the workspace went, for the review that asked for it.
    changesCommitted: (message) =>
      this.forThisSession(message.sessionId, () => this.committed(message.problem ?? '')),
    // A turn's restore point, as diffs, for the dialog the conversation shows.
    checkpointDiff: (message) =>
      this.forThisSession(message.sessionId, () =>
        this._refs.conversation.showCheckpointDiff(
          message.files.filter((file): file is DiffDisplay => file.kind === 'diff')
        )
      ),
    // What the workspace has uncommitted, for the review the person opened.
    // Where the workspace stands in git, for the chip beside its folder.
    gitState: (message) => this.forThisSession(message.sessionId, () => this.showGit(message)),
    peekDelta: (message) =>
      this.forThisSession(message.sessionId, () => this._refs.peek.delta(message.peekId, message.text)),
    peekState: (message) =>
      this.forThisSession(message.sessionId, () =>
        this._refs.peek.showState(message.peekId, message.state, message.message ?? '')
      ),
    problem: (message) => this.showProblem(message.message),
    reasoningDelta: (message) =>
      this.forThisSession(message.sessionId, () =>
        this._refs.conversation.reasoning(message.messageId, message.text)
      ),
    // The review asked git as it is now: the header's count is asked again, so it says what the review lists.
    reviewChanges: (message) =>
      this.forThisSession(message.sessionId, () => {
        this._refs.review.show(message);
        this.askGit();
      }),
    sessionEvent: (message) => this.forThisSession(message.sessionId, () => this.applyEvent(message.event)),
    sessionHistory: (message) =>
      this.forThisSession(message.sessionId, () => {
        this._histories[message.part](message);
        this._refs.panel.agents.set(agentsOf(this._events));
        this._refs.plan.show(currentPlan(this._events));
        this.showUsage(usedTokens(this._events));
        this.showSpeed(lastUsage(this._events));
      }),
    terminalOpened: (message) => this.terminalOpened(message.terminal, message.output),
    terminalOutput: (message) => {
      if (message.terminalId === this._shownTerminal) {
        this._refs.terminal.write(message.data);
      }
    },
    terminals: () => this.renderTerminals(),
    toolCallWriting: (message) =>
      this.forThisSession(message.sessionId, () => this._refs.conversation.writingCall(message.tool)),
    toolOutput: (message) =>
      this.forThisSession(message.sessionId, () =>
        this._refs.conversation.showOutput(message.callId, message.text)
      ),
  };

  // A part of the session's history, by which part it is: the end draws the conversation, an older page goes above
  // what is shown, and what came while the page was offline goes after it.
  private readonly _histories: Readonly<
    Record<HistoryPart, (history: ServerMessageMap['sessionHistory']) => void>
  > = {
    end: (history) => {
      this._opened = true;
      this._events = [...history.events];
      this._keptBack = history.keptBack;
      this._refs.conversation.load(history.events, history.keptBack, history.streaming);
      this.revealFound();
    },
    older: (history) => {
      this._events = [...history.events, ...this._events];
      this._keptBack = history.keptBack;
      this._refs.conversation.addOlder(history.events, history.keptBack);
    },
    since: (history) => {
      this._opened = true;
      this._events = [...this._events, ...history.events];
      this._refs.conversation.resume(history.events, history.streaming);
      this.revealFound();
    },
  };

  private readonly _refs = this.useRefs((ref) => ({
    arcade: ref(ScArcade),
    composer: ref(ScComposer),
    context: ref<HTMLButtonElement>('.context-chip'),
    contextShare: ref('.context-share'),
    conversation: ref(ScConversation),
    crumb: ref<HTMLAnchorElement>('.crumb'),
    crumbMark: ref('.crumb-mark'),
    crumbName: ref('.crumb-name'),
    crumbSeparator: ref('.crumb-separator'),
    headerRing: ref<JlProgressRing>('.header-ring'),
    info: ref(ScSessionInfo),
    infoOpen: ref<JlButton>('.info'),
    mockup: ref(ScMockup),
    panel: ref(ScSidePanel),
    panelDrawer: ref(JlDrawer),
    panelSlot: ref('.panel-slot'),
    panelToggle: ref<JlButton>('.panel-toggle'),
    peek: ref(ScPeek),
    plan: ref(ScPlan),
    problem: ref(JlAlert),
    remove: ref<JlButton>('.delete'),
    review: ref(ScReview),
    reviewOpen: ref<JlButton>('.review'),
    status: ref(JlBadge),
    terminal: ref(ScTerminal),
    title: ref(ScTitle),
    todos: ref(ScSessionTodos),
    workflowRun: ref(ScWorkflowRun),
  }));

  templateHtml(): Node {
    return (
      <>
        <div class="column">
          <div class="top">
            <header>
              <a class="crumb" hidden>
                <span class="crumb-mark" aria-hidden="true" />
                <span class="crumb-name" />
              </a>
              <span class="crumb-separator" aria-hidden="true" hidden>
                /
              </span>
              <ScTitle />
              <JlBadge class="status" />
              <JlButton class="delete" icon="trash" variant="ghost" size="sm" hidden />
              <JlButton
                class="info"
                icon="info"
                label="Details"
                variant="ghost"
                size="sm"
                hint={INFO_HINT}
                hidden
              />
              <JlButton
                class="review"
                icon="file-diff"
                label="Review"
                variant="ghost"
                size="sm"
                hint={REVIEW_HINT}
                hidden
              />
              <button class="context-chip" type="button" hidden>
                <JlProgressRing class="header-ring" size={18} thickness={3} label="Context used" />
                <span class="context-share" />
              </button>
              <JlButton class="panel-toggle" variant="ghost" size="sm" />
            </header>
            <ScWorkflowRun />
          </div>
          <ScConversation />
          <ScTerminal />
          <JlAlert tone="danger" hidden />
          <ScPlan hidden />
          <ScPeek hidden />
          <ScSessionTodos hidden />
          <ScComposer />
        </div>
        <div class="panel-slot">
          <ScSidePanel />
        </div>
        <ScArcade />
        <ScReview />
        <ScMockup />
        <ScSessionInfo />
        <JlDrawer class="panel-drawer" heading="Session" placement="right" size="sm" />
      </>
    );
  }

  templateCss(): string {
    return css`${BASE_STYLES}${styles}`;
  }

  onConnect(): void {
    this._showing = true;
    sessionShown(this._sessionId);
    this._opened = false;
    this._found = takeReveal(this._sessionId) ?? '';
    this._events = [];
    this._keptBack = 0;
    this.watchDaemon();
    this.wireConversation();
    this.wireComposer();
    this.watchPanelWidth();
    this.wireFrame();
    this.wirePins();
    this.wireTerminals();
    this.renderSummary();
    this.renderDaemon();
    // Offline, the socket's opening asks: asking here too would bring the history twice.
    if (daemon.online) {
      this.openHistory();
    }
    this._refs.composer.focusText();
  }

  /** Leaving the page: the session's stream stops coming to this socket, and so does the terminal it showed. */
  onDisconnect(): void {
    // A page removed before it connected for good never said it showed the session.
    if (this._showing) {
      this._showing = false;
      sessionLeft(this._sessionId);
    }
    if (this._shownTerminal !== '') {
      daemon.send({ terminalId: this._shownTerminal, type: 'detachTerminal' });
    }
    window.clearTimeout(this._gitTimer);
    this._gitTimer = undefined;
    window.clearTimeout(this._mockupTimer);
    this._mockupTimer = undefined;
  }

  /** What the daemon says, and what it says about itself: the page redraws what it shows. */
  private watchDaemon(): void {
    this.onBus(daemonBus, 'message', (message) => this.receive(message));
    this.onBus(daemonBus, 'online', (online) => this.reopen(online));
    this.onBus(sessionListBus, 'changed', () => this.renderSummary());
    this.onBus(projectListBus, 'changed', () => {
      this.renderCrumb(findSession(this._sessionId));
      this.renderSkills();
      this.renderLinkedTodos();
      this.renderArchitecture();
    });
    this.onBus(projectSkillsBus, 'changed', () => this.renderSkills());
    this.on(document, VISIBILITY_CHANGE, () => this.noteSeen());
    this.onBus(daemonStatusBus, 'changed', () => this.renderDaemon());
    // The project kept its structure anew: a fix, an acceptance or the agent's own read changes the panel's count.
    this.onBus(architectureBus, 'changed', (projectId) => {
      if (this.projectInView()?.id === projectId) {
        this.showArchitecture(keptArchitecture(projectId));
      }
    });
    this.onBus(presetsBus, 'changed', () => this.renderDaemon());
  }

  /** The conversation's answers: each goes to the daemon as the answer to its own request. */
  private wireConversation(): void {
    const { conversation } = this._refs;
    conversation.events.register('answer', ({ decision, requestId }) =>
      daemon.send({ decision, requestId, sessionId: this._sessionId, type: 'answerPermission' })
    );
    conversation.events.register('question', ({ answers, requestId }) =>
      daemon.send({ answers, requestId, sessionId: this._sessionId, type: 'answerQuestion' })
    );
    conversation.events.register('password', ({ requestId, secret }) =>
      daemon.send({ requestId, secret, sessionId: this._sessionId, type: 'answerPassword' })
    );
    conversation.events.register('cancelQueue', () =>
      daemon.send({ sessionId: this._sessionId, type: 'clearQueue' })
    );
    conversation.events.register('sendQueueNow', () =>
      daemon.send({ sessionId: this._sessionId, type: 'sendQueueNow' })
    );
    conversation.events.register('restoreCheckpoint', (turnId) => void restoreCheckpoint(this._sessionId, turnId));
    conversation.events.register('checkpointDiff', (turnId) =>
      daemon.send({ sessionId: this._sessionId, turnId, type: 'checkpointDiff' })
    );
    conversation.events.register('openTerminal', (terminalId) => this.showTerminal(terminalId));
    conversation.events.register('fixArchitecture', (finding) =>
      daemon.send({ sessionId: this._sessionId, text: architectureFixPrompt(finding), type: 'sendPrompt' })
    );
    conversation.events.register('older', (older) =>
      daemon.send({ events: HISTORY_EVENTS, keptBack: older, sessionId: this._sessionId, type: 'olderEvents' })
    );
    this.onBus(sessionRevealBus, 'asked', ({ eventId, sessionId }) =>
      this.forThisSession(sessionId, () => this.showFound(eventId))
    );
  }

  /** A search found an event in this session: it is marked now, or once the conversation is drawn. */
  private showFound(eventId: string): void {
    this._found = eventId;
    // This page has it now: the next page of this session has not to mark it again.
    takeReveal(this._sessionId);
    this.revealFound();
  }

  /** Brings the event a search found into view, once its row is drawn: the conversation marks it a moment. */
  private revealFound(): void {
    if (!this._opened || this._found === '') {
      return;
    }
    const eventId = this._found;
    this._found = '';
    this._refs.conversation.revealMatch(eventId);
  }

  /** The composer: its message, its commands, and the session settings its chip changes. */
  private wireComposer(): void {
    const { composer } = this._refs;
    composer.events.register('send', (draft) => this.send(draft));
    composer.events.register('peek', (question) => this.peek(question));
    composer.events.register('todo', (text) => this.addTodo(text));
    composer.events.register('newSession', () => this.startNew());
    composer.events.register('compact', () => {
      this.showProblem('');
      daemon.send({ sessionId: this._sessionId, type: 'compactSession' });
    });
    composer.events.register('stop', () => daemon.send({ sessionId: this._sessionId, type: 'stopTurn' }));
    composer.events.register('play', () => this._refs.arcade.open());
    composer.events.register('mode', (mode) => daemon.send({ mode, sessionId: this._sessionId, type: 'setMode' }));
    composer.events.register('preset', (preset) =>
      daemon.send({ preset, sessionId: this._sessionId, type: 'setPreset' })
    );
    composer.events.register('concise', (concise) =>
      daemon.send({ concise, sessionId: this._sessionId, type: 'setConcise' })
    );
    composer.events.register('thinking', (thinking) =>
      daemon.send({ sessionId: this._sessionId, thinking, type: 'setThinking' })
    );
  }

  /** The page's own parts: its title, its delete button, the side panel and its stop buttons. */
  private wireFrame(): void {
    this._refs.title.events.register('rename', (title) =>
      daemon.send({ sessionId: this._sessionId, title, type: 'renameSession' })
    );
    this._refs.remove.events.register('press', () => void this.deleteSession());
    this.wireReview();
    this.wireMockup();
    this.wireInfo();
    this.wireArchitecture();
    this._refs.panelToggle.events.register('press', () => this.togglePanel());
    this.on(this._refs.context, 'click', () => this.togglePanel());
    const drawer = this._refs.panelDrawer;
    drawer.events.register('open', () => this.renderPanel(true));
    drawer.events.register('close', () => this.renderPanel(false));
    this._refs.panel.events.register('stopJob', (jobId) =>
      daemon.send({ jobId, sessionId: this._sessionId, type: 'stopJob' })
    );
    this.renderPanel(this.panelWanted());
  }

  /**
   * The review of the workspace: its button opens it, it asks for the changes and gives the commit's message, and
   * the daemon's answers come back to it through the handlers.
   */
  private wireReview(): void {
    const { review } = this._refs;
    this._refs.reviewOpen.events.register('press', () => review.open());
    review.events.register('ask', () => daemon.send({ sessionId: this._sessionId, type: 'reviewChanges' }));
    review.events.register('commit', (message) =>
      daemon.send({ message, sessionId: this._sessionId, type: 'commitChanges' })
    );
  }

  /** A proposal the panel lists opens in the Mockup dialog, over the session; one removed leaves the panel's list. */
  private wireMockup(): void {
    this._refs.panel.events.register('showMockup', (name) => this._refs.mockup.open(this._sessionId, name));
    this._refs.mockup.events.register('removed', () => void this.loadMockups());
  }

  /**
   * The project's structure: a problem is fixed by a session of its own, or accepted, so the project keeps it agreed
   * and the agent follows it.
   */
  private wireArchitecture(): void {
    const { panel } = this._refs;
    panel.events.register('fixProblem', (problem) => {
      const project = this.projectInView();
      if (project !== undefined) {
        fixArchitectureProblem(project, problem);
      }
    });
    panel.events.register('acceptProblem', (accepted) => void this.acceptProblem(accepted));
  }

  /** Keeps a problem of the project's structure accepted with its reason, and shows it as it now stands. */
  private async acceptProblem({ id, reason }: { id: string; reason: string }): Promise<void> {
    const project = this.projectInView();
    if (project === undefined) {
      return;
    }
    const view = await decideArchitecture(project.id, id, 'accepted', reason);
    if (view !== undefined) {
      this.showArchitecture(view);
    }
  }

  /** The project the session in view works in, when it works in one: a chat works in none. */
  private projectInView(): Project | undefined {
    const session = findSession(this._sessionId);
    return session === undefined ? undefined : this.projectOf(session);
  }

  /** Where the session stands: its button opens the git and the project, as they are now. */
  private wireInfo(): void {
    this._refs.infoOpen.events.register('press', () => {
      const session = findSession(this._sessionId);
      if (session !== undefined) {
        this._refs.info.show(session, this._git, this.projectOf(session), this._architecture);
      }
    });
  }

  /** The project the session works in: the one its folder is, when it is one. A chat works in none. */
  private projectOf(session: SessionSummary): Project | undefined {
    return session.kind === 'code' ? projectAt(projectFolderOf(session), session.host) : undefined;
  }

  /** A commit of the workspace was made, or git refused it: the review says which, and a toast that it is done. */
  private committed(problem: string): void {
    this._refs.review.committed(problem);
    if (problem === '') {
      toast({ heading: COMMITTED, tone: 'ok' });
      this.askGit();
    }
  }

  /**
   * Asks where the workspace stands in git: when the session shows, and after what may have changed it (a turn, a
   * commit). A chat works in no folder and is not asked about.
   */
  private askGit(): void {
    const session = findSession(this._sessionId);
    if (session === undefined || session.kind === 'chat') {
      return;
    }
    this._gitAsked = true;
    daemon.send({ sessionId: this._sessionId, type: 'gitState' });
  }

  /** Asks git once the tools that just finished settle: one ask for a burst, never one per tool. */
  private askGitSoon(): void {
    if (this._gitTimer !== undefined) {
      return;
    }
    this._gitTimer = window.setTimeout(() => {
      this._gitTimer = undefined;
      this.askGit();
    }, AFTER_TOOL_MS);
  }

  /**
   * Lists the proposals the agent drew in the side panel: for the session it shows, and again for another one. A chat
   * has none.
   */
  private renderMockup(session: SessionSummary | undefined): void {
    const id = session?.kind === 'code' ? session.id : '';
    if (id === this._mockupsOf) {
      return;
    }
    this._mockupsOf = id;
    if (id === '') {
      this._refs.panel.mockups.set([]);
      return;
    }
    void this.loadMockups();
  }

  /** Asks the daemon for the proposals of the session shown, unless it has another one by the time it answers. */
  private async loadMockups(): Promise<void> {
    const session = this._sessionId;
    const names = await readMockups(session);
    if (session !== this._sessionId) {
      return;
    }
    this._refs.panel.mockups.set(names ?? []);
    // A proposal puts the panel in view, as a subagent at work does: the panel is where the mockup shows.
    if ((names?.length ?? 0) > 0 && sidePanelChoice() === undefined) {
      this.renderPanel(true);
    }
  }

  /** Lists the proposals once the tools that just finished settle: one ask for a burst, never one per tool. */
  private loadMockupsSoon(): void {
    if (this._mockupTimer !== undefined) {
      return;
    }
    this._mockupTimer = window.setTimeout(() => {
      this._mockupTimer = undefined;
      void this.loadMockups();
    }, AFTER_TOOL_MS);
  }

  /** Where the workspace stands in git, kept for the info button; nothing where git could not say. */
  private showGit(state: GitState): void {
    this._git = state;
    // The info button's dialog says the same, and is kept true to while it is open.
    this._refs.info.git.set(state);
    // The panel says the branch alone: a folder in no repository has nothing worth a line there.
    this._refs.panel.git.set(state.repository && !state.problem ? (gitLine(state)?.text ?? '') : '');
    this._refs.reviewOpen.label.set(state.changed > 0 ? `Review ${state.changed}` : 'Review');
  }

  /**
   * The pins: a message's own button adds or takes off its pin, the side panel opens a pinned message or takes its
   * pin off, and the daemon keeps them with the session.
   */
  private wirePins(): void {
    const { conversation, panel } = this._refs;
    conversation.events.register('togglePin', ({ eventId, pinned }) =>
      daemon.send(
        pinned
          ? { eventId, sessionId: this._sessionId, type: 'pinEvent' }
          : { eventId, sessionId: this._sessionId, type: 'unpinEvent' }
      )
    );
    panel.events.register('showPin', (eventId) => conversation.reveal(eventId));
    panel.events.register('removePin', (eventId) =>
      daemon.send({ eventId, sessionId: this._sessionId, type: 'unpinEvent' })
    );
  }

  /** The terminals: the panel opens, ends and starts them; the view sends what the person types and how big it is. */
  private wireTerminals(): void {
    const { panel, terminal } = this._refs;
    panel.events.register('newTerminal', () => this.openTerminal());
    panel.events.register('openTerminal', (terminalId) => this.showTerminal(terminalId));
    panel.events.register('closeTerminal', (terminalId) => daemon.send({ terminalId, type: 'closeTerminal' }));
    panel.events.register('renameTerminal', ({ terminalId, title }) =>
      daemon.send({ terminalId, title: title.slice(0, MAX_TERMINAL_TITLE), type: 'renameTerminal' })
    );
    terminal.events.register('input', (data) => this.typeInTerminal(data));
    terminal.events.register('resize', (size) => this.resizeTerminal(size));
    terminal.events.register('back', () => this.hideTerminal());
    terminal.events.register('close', () => this.closeShownTerminal());
    this.onBus(terminalListBus, 'changed', () => this.renderTerminals());
    this.renderTerminals();
  }

  /**
   * A terminal opened: the one this page asked for shows, sized to its view; another is one it asked to show again,
   * and its kept output redraws the view.
   */
  private terminalOpened(terminal: Terminal, output: string): void {
    if (this._openingTerminal) {
      this._openingTerminal = false;
      this.drawTerminal(terminal);
      this.resizeTerminal(this._refs.terminal.size());
      return;
    }
    if (terminal.id === this._shownTerminal) {
      this._refs.terminal.replay(output);
    }
  }

  /** The terminals of this session's project, as the daemon lists them; a chat has none. */
  private renderTerminals(): void {
    const session = findSession(this._sessionId);
    const code = session?.kind === 'code';
    const found = session && code ? terminalsIn(session.workspace, session.host) : [];
    const key = `${code} ${found.map(terminalKey).join(',')}`;
    if (key === this._terminalsKey) {
      return;
    }
    this._terminalsKey = key;
    this._refs.panel.canTerminal.set(code);
    this._refs.panel.terminals.set(found);
    if (this._shownTerminal === '') {
      return;
    }
    const shown = found.find((terminal) => terminal.id === this._shownTerminal);
    if (!shown) {
      this.hideTerminal();
      return;
    }
    this._refs.terminal.show(shown);
  }

  /** A terminal of the project, from the panel: its view draws it again from the output the daemon kept. */
  private showTerminal(terminalId: string): void {
    const terminal = allTerminals().find((each) => each.id === terminalId);
    if (!terminal) {
      return;
    }
    this.drawTerminal(terminal);
    const size = this._refs.terminal.size();
    daemon.send({ ...size, terminalId, type: 'attachTerminal' });
  }

  /** A terminal of the project's folder, with the number the daemon gives it, drawn as soon as it is open. */
  private openTerminal(): void {
    const session = findSession(this._sessionId);
    if (session?.kind !== 'code') {
      return;
    }
    this.showProblem('');
    this._openingTerminal = true;
    daemon.send({
      columns: NEW_TERMINAL_COLUMNS,
      cwd: session.workspace,
      host: session.host,
      rows: NEW_TERMINAL_ROWS,
      type: 'openTerminal',
    });
  }

  /** The terminal opens in its dialog over the session; the one shown before leaves. */
  private drawTerminal(terminal: Terminal): void {
    if (this._shownTerminal !== '' && this._shownTerminal !== terminal.id) {
      daemon.send({ terminalId: this._shownTerminal, type: 'detachTerminal' });
    }
    this._shownTerminal = terminal.id;
    this._refs.terminal.show(terminal);
  }

  /** Back to the conversation: this socket stops hearing the terminal, which keeps running for the next visit. */
  private hideTerminal(): void {
    if (this._shownTerminal !== '') {
      daemon.send({ terminalId: this._shownTerminal, type: 'detachTerminal' });
    }
    this._shownTerminal = '';
    this._openingTerminal = false;
    this._refs.terminal.hide();
  }

  /** The terminal's own close button: its shell ends, and the list takes it out. */
  private closeShownTerminal(): void {
    const terminalId = this._shownTerminal;
    this.hideTerminal();
    daemon.send({ terminalId, type: 'closeTerminal' });
  }

  private typeInTerminal(data: string): void {
    if (this._shownTerminal === '') {
      return;
    }
    daemon.send({ data, terminalId: this._shownTerminal, type: 'terminalInput' });
  }

  private resizeTerminal(size: TerminalSize): void {
    if (this._shownTerminal === '' || size.columns === 0) {
      return;
    }
    daemon.send({ ...size, terminalId: this._shownTerminal, type: 'terminalResize' });
  }

  private receive(message: ServerMessage): void {
    this.handle(message.type, message);
  }

  private handle<Type extends keyof ServerMessageMap>(type: Type, message: ServerMessageMap[Type]): void {
    this._handlers[type]?.(message);
  }

  private forThisSession(sessionId: string, action: () => void): void {
    if (sessionId !== this._sessionId) {
      return;
    }
    action();
  }

  /** Back online after the daemon went away: the page asks for what the session recorded meanwhile, and goes on
   * where the person was reading. */
  private reopen(online: boolean): void {
    // A terminal this page was opening when the socket went away never came: the next one is another page's.
    this._openingTerminal = false;
    if (!online) {
      return;
    }
    this._opened = false;
    this.openHistory();
    if (this._shownTerminal !== '') {
      this.showTerminal(this._shownTerminal);
    }
  }

  /** Asks for the end of the conversation; a page that holds some of the session asks for what came after it. */
  private openHistory(): void {
    const held = this._keptBack + this._events.length;
    daemon.send({
      events: HISTORY_EVENTS,
      sessionId: this._sessionId,
      type: 'openSession',
      ...(held === 0 ? {} : { since: held }),
    });
  }

  private send(draft: PromptDraft): void {
    this.showProblem('');
    daemon.send({
      sessionId: this._sessionId,
      text: draft.text,
      type: 'sendPrompt',
      ...(draft.pictures.length === 0 ? {} : { pictures: draft.pictures }),
    });
  }

  /** A new session with this one's settings: the app opens it once the daemon made it. */
  private startNew(): void {
    const session = findSession(this._sessionId);
    if (!session) {
      return;
    }
    this.showProblem('');
    daemon.send(sameSettings(session));
  }

  /** A question beside the session: its answer shows above the composer, never in the conversation. */
  private peek(question: string): void {
    this._peeks += 1;
    // The daemon answers a peek by its id alone: a page's own id has to be one no other page's guesses.
    const peekId = `${this._sessionId}-${this._peeks}-${crypto.randomUUID()}`;
    this._refs.peek.ask(peekId, question);
    daemon.send({ peekId, question, sessionId: this._sessionId, type: 'peek' });
  }

  /** /todo: the text joins the todos of the folder this session works in, which the daemon lists back. */
  private addTodo(text: string): void {
    this.showProblem('');
    const session = findSession(this._sessionId);
    const project = session?.kind === 'code' ? projectAt(projectFolderOf(session), session.host) : undefined;
    if (!project) {
      this.showProblem(NO_PROJECT);
      return;
    }
    addProjectTodo(project.id, text);
    toast({ heading: `Todo added to ${project.name}`, tone: 'ok' });
  }

  private applyEvent(event: SessionEvent): void {
    this._events.push(event);
    this._refs.conversation.apply(event);
    if (event.kind === 'turnFinished') {
      this.askGit();
    }
    if (event.kind === 'toolFinished') {
      this.askGitSoon();
      this.loadMockupsSoon();
      // A proposal the agent just drew opens by itself: waiting for the person to pick Mockup in the panel would hide it.
      const drawn = event.display?.kind === 'diff' ? mockupOf(event.display.path) : undefined;
      if (drawn !== undefined) {
        this._refs.mockup.open(this._sessionId, drawn);
      }
    }
    if (PLAN_EVENTS.has(event.kind)) {
      this._refs.plan.show(currentPlan(this._events));
    }
    if (SUBAGENT_EVENTS.has(event.kind)) {
      this._refs.panel.agents.set(agentsOf(this._events));
      return;
    }
    // A summary empties the context: its count comes back with the next reply.
    if (event.kind === 'contextCompacted') {
      this.showUsage(0);
      return;
    }
    if (event.kind !== 'assistantMessage' || !event.usage) {
      return;
    }
    this.showUsage(event.usage.promptTokens + event.usage.completionTokens);
    this.showSpeed(event);
  }

  private showSpeed(reply: SessionEvent | undefined): void {
    this._refs.panel.speed.set(speedLine(reply?.kind === 'assistantMessage' ? reply.usage : undefined));
  }

  private showUsage(used: number): void {
    this._used = used;
    this._refs.panel.used.set(used);
    this.renderDaemon();
  }

  /** Deletes the session once the person confirms, its conversation for good; a new one of its kind shows then. */
  private async deleteSession(): Promise<void> {
    const session = findSession(this._sessionId);
    if (!session) {
      return;
    }
    if (!(await deleteSession(session))) {
      return;
    }
    navigate(newPathOf(session.kind));
  }

  /** What the daemon refused, over the composer: nothing once a new message goes. */
  private showProblem(text: string): void {
    // A refusal ends whatever this page was waiting for, a terminal it asked to open included.
    if (text !== '') {
      this._openingTerminal = false;
    }
    this._refs.problem.description.set(text);
    this._refs.problem.hidden = text === '';
  }

  /** Shows or hides the side panel: beside the conversation, or as a drawer over it when the page is narrow. */
  private togglePanel(): void {
    if (this._panelNarrow) {
      const drawer = this._refs.panelDrawer;
      drawer.open.get() ? drawer.close() : drawer.show();
      return;
    }
    this.showPanel(!this.panelWanted());
  }

  /** The panel stands beside a wide page and slides over a narrow one, from the header's button. */
  private watchPanelWidth(): void {
    const query = window.matchMedia(SIDE_PANEL_NARROW);
    this._panelNarrow = query.matches;
    this.placePanel();
    query.addEventListener(
      'change',
      (event) => {
        this._panelNarrow = event.matches;
        this.placePanel();
        this.renderPanel(this.panelWanted());
      },
      { signal: this.killSignal }
    );
  }

  /** Puts the panel where this width shows it: in the page's column, or in the drawer that slides over it. */
  private placePanel(): void {
    const { panel, panelDrawer, panelSlot } = this._refs;
    if (this._panelNarrow) {
      panelDrawer.append(panel);
      return;
    }
    panelDrawer.close();
    panelSlot.append(panel);
  }

  /**
   * Whether the panel stands beside the conversation: as the person last chose, else while the session has something
   * going on (a turn, subagents), leaving the conversation the room otherwise.
   */
  private panelWanted(): boolean {
    const session = findSession(this._sessionId);
    return sidePanelChoice() ?? (session !== undefined && liveStatus(session) !== 'idle');
  }

  /** Whether the panel shows now: beside the conversation, or in its drawer on a narrow page. */
  private panelShown(): boolean {
    return this._panelNarrow ? this._refs.panelDrawer.open.get() : this.panelWanted();
  }

  /** Shows or hides the side panel, for this page and the next ones. */
  private showPanel(open: boolean): void {
    setSidePanelOpen(open);
    this.renderPanel(open);
  }

  /** Closed, the panel leaves its room to the conversation; its button offers the other way. */
  private renderPanel(open: boolean): void {
    this.reflect(PANEL_CLOSED, !open);
    this.renderDaemon();
    const shown = this._panelNarrow ? this._refs.panelDrawer.open.get() : open;
    this._refs.panelToggle.icon.set(shown ? 'panel-close' : 'panel-open');
    this._refs.panelToggle.hint.set(shown ? 'Hide the side panel' : 'Show the side panel');
  }

  private renderSummary(): void {
    const session = findSession(this._sessionId);
    const kind = session?.kind ?? 'code';
    this.renderSessionHead(session, kind);
    this.renderSessionComposer(session, kind);
    this.renderSessionLive(session);
    if (sidePanelChoice() === undefined) {
      this.renderPanel(this.panelWanted());
    }
    this.noteSeen();
    document.title = session ? `${session.title} · swcode` : 'swcode';
  }

  /** The session's title, status and crumb, the queued messages and pins, and what only a coding session has. */
  private renderSessionHead(session: SessionSummary | undefined, kind: SessionKind): void {
    this._refs.title.value.set(session?.title ?? NOT_FOUND);
    this._refs.title.fixed.set(session === undefined);
    this._refs.panelDrawer.heading.set(session?.title ?? 'Session');
    this.renderDelete(session);
    this._refs.status.hidden = session === undefined;
    this._refs.status.showStatus(SESSION_STATUS_LOOKS[session ? liveStatus(session) : 'idle']);
    this._refs.conversation.queued.set(session?.queued ?? []);
    this._refs.conversation.queuedNow.set(session?.queuedNow ?? false);
    this._refs.panel.jobs.set(session?.jobs ?? []);
    const pins = session?.pins ?? [];
    this._refs.panel.pins.set(pins);
    this._refs.conversation.pinned.set(pins.map((pin) => pin.id));
    // A chat works in no folder: it has nothing to review, and no git or project to say of.
    const coding = session !== undefined && kind === 'code';
    this._refs.infoOpen.hidden = !coding;
    this._refs.reviewOpen.hidden = !coding;
    this.renderMockup(session);
    this.renderCrumb(session);
    if (!this._gitAsked) {
      this.askGit();
    }
  }

  /** The composer's workspace, kind, settings and tools, and the run it may control. */
  private renderSessionComposer(session: SessionSummary | undefined, kind: SessionKind): void {
    this._refs.conversation.workspace.set(session?.workspace ?? '');
    this._refs.composer.kind.set(kind);
    this._refs.composer.commands.set([...SESSION_COMMANDS[kind]]);
    this.renderTerminals();
    this.renderSkills();
    this.renderLinkedTodos();
    this.renderArchitecture();
    this._refs.composer.mode.set(session?.mode ?? 'auto');
    this._refs.composer.thinking.set(session?.thinking ?? 'full');
    this._refs.composer.preset.set(session?.preset ?? '');
    this._refs.composer.concise.set(session?.concise ?? false);
    // A run's own session works on no role: the graph says what its steps do, and a message would start a turn of
    // its own. A step's session keeps its composer.
    const runController = session?.workflowRunId !== undefined && session.workflowStepId === undefined;
    this._refs.composer.hidden = runController;
    this._refs.workflowRun.runId.set(runController ? (session?.workflowRunId ?? '') : '');
    this.renderDaemon();
  }

  /** What the session is doing now, shown by its composer, its plan and its side panel. */
  private renderSessionLive(session: SessionSummary | undefined): void {
    const live = session ? liveStatus(session) : 'idle';
    this._refs.composer.working.set(live !== 'idle');
    this._refs.composer.background.set((session?.subagents ?? 0) > 0);
    this._refs.plan.working.set((session?.status ?? 'idle') !== 'idle');
    this._refs.panel.status.set(session?.status ?? 'idle');
    this._refs.arcade.status.set(live);
  }

  /**
   * The project the session works in, before its title: its mark in its colour and its name, a link to the project's
   * page. A chat, and a session whose folder is no project, have none.
   */
  private renderCrumb(session: SessionSummary | undefined): void {
    const project = session === undefined ? undefined : this.projectOf(session);
    const { crumb, crumbMark, crumbName, crumbSeparator } = this._refs;
    crumb.hidden = project === undefined;
    crumbSeparator.hidden = project === undefined;
    if (project === undefined) {
      return;
    }
    crumb.href = hrefOf(projectPath(project.id));
    crumb.title = `Open ${project.name}`;
    crumbName.textContent = project.name;
    crumbMark.textContent = projectMark(project.name);
    crumbMark.style.setProperty('--mark-color', PROJECT_COLOR_VALUES[projectColor(project)]);
  }

  /** The delete button: none without a session, held while it works, which the daemon would refuse to delete. */
  private renderDelete(session: SessionSummary | undefined): void {
    const remove = this._refs.remove;
    remove.hidden = session === undefined;
    if (session === undefined) {
      return;
    }
    remove.disabled.set(!canDeleteSession(session));
    remove.hint.set(deleteHintOf(session));
  }

  /**
   * The skills the session's project has on, the composer's / commands: read on its host once the session opens, a
   * chat has none.
   */
  private renderSkills(): void {
    const session = findSession(this._sessionId);
    const project = session === undefined ? undefined : this.projectOf(session);
    this._refs.composer.skills.set(project ? skillsOn(foundSkills(project.id), project) : []);
    if (!project || project.id === this._skillsOf) {
      return;
    }
    this._skillsOf = project.id;
    void readProjectSkills(project.id);
  }

  /** The project's todos this session was pinned to, in the order the project lists them. */
  private renderLinkedTodos(): void {
    const session = findSession(this._sessionId);
    const project = session === undefined ? undefined : this.projectOf(session);
    this._refs.todos.todos.set(project?.todos.filter((todo) => todo.sessionId === this._sessionId) ?? []);
  }

  /**
   * The project's structure, for the side panel: read once the session's project is known, and only while its
   * architecture tool is on. A chat works in no project, and a project turned off shows no section.
   */
  private renderArchitecture(): void {
    const session = findSession(this._sessionId);
    const project = session === undefined ? undefined : this.projectOf(session);
    if (!project || project.architectureOff === true) {
      this._architectureOf = undefined;
      this.showArchitecture(undefined);
      return;
    }
    const keptView = keptArchitecture(project.id);
    if (keptView !== undefined) {
      this.showArchitecture(keptView);
      return;
    }
    if (this._architectureOf === project.id) {
      return;
    }
    const asked = project.id;
    this._architectureOf = asked;
    void readArchitecture(asked).then((view) => {
      if (this._architectureOf === asked) {
        this.showArchitecture(view);
      }
    });
  }

  /** The structure the panel shows, drawn only when it changes: the session's list changes at every event. */
  private showArchitecture(view: ArchitectureView | undefined): void {
    if (view === this._architecture) {
      return;
    }
    this._architecture = view;
    this._refs.panel.architecture.set(view);
    this._refs.info.architecture.set(view);
  }

  /** The session in view is seen as it is now, while the window shows it: its icon in the navigation empties. */
  private noteSeen(): void {
    const session = findSession(this._sessionId);
    if (!session || document.visibilityState !== 'visible') {
      return;
    }
    markSeen(session);
  }

  /** What the session's main model is, as its llm-server says now: whether it sees, how much context it holds. */
  private renderDaemon(): void {
    const state = daemonState();
    const preset = presetOf(presetChoices(), findSession(this._sessionId)?.preset);
    const main = presetStatusOf(state.kind === 'ready' ? state.status : undefined, preset);
    this._refs.panel.daemon.set(state);
    this._refs.panel.main.set(main);
    this._refs.composer.seesPictures.set(main?.vision ?? false);
    this._refs.composer.context.set(contextText(this._used, main?.contextTokens));
    this.renderHeaderRing(main?.contextTokens);
  }

  /**
   * While the panel is closed its ring moves into the header with the share it shows, so how full the context is stays
   * in sight; pressing it opens the panel.
   */
  private renderHeaderRing(capacity: number | undefined): void {
    const { context, contextShare, headerRing } = this._refs;
    context.hidden = this.panelShown() || !capacity;
    if (!capacity) {
      return;
    }
    const used = Math.min(this._used, capacity);
    headerRing.max.set(capacity);
    headerRing.value.set(used);
    headerRing.tone.set(contextTone(this._used, capacity));
    contextShare.textContent = `${Math.round((used / capacity) * PERCENT)}%`;
    context.title = `${contextText(this._used, capacity)} tokens of context used: open the side panel for more`;
    context.setAttribute('aria-label', context.title);
  }
}

SessionPage.register();
