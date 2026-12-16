import { css, Router } from '@jadis/core';
import {
  confirmDialog,
  JlAlert,
  JlAppShell,
  JlCommandPalette,
  JlPageOutlet,
  JlSearchButton,
  JlTabBar,
  JlTabStrip,
  JlToaster,
  registerIcons,
  toast,
} from '@syware/jlib';

import { BASE_STYLES, ScElement } from '../base/sc-element';
import { daemonLine, llmUnreachable } from '../lib/daemon-lines';
import { NEW_DRAFT_PLACES, withMessage } from '../lib/drafts';
import { matchCommands, PALETTE_ACTION, paletteCommands, paletteTarget } from '../lib/palette';
import { sessionTabKey, sessionTabs, tabAfterClosing } from '../lib/project/session-tabs';
import { removalConsequence, sessionInProject, sessionsInProject } from '../lib/project-groups';
import { LIT_ICONS, nextNeedingYou, nowSessions } from '../lib/session-lights';
import { waitingCount } from '../lib/session-status';
import { COMPUTERS_TOPIC, SETTINGS_TOPICS } from '../lib/settings-topics';
import { ScStatusBar } from '../molecules/sc-status-bar';
import { ScBrand } from '../organisms/sc-brand';
import { ScConnect } from '../organisms/sc-connect';
import { NAV_ID, projectNavId, ScNav, sessionNavId } from '../organisms/sc-nav';
import { ScProjectDialog } from '../organisms/sc-project-dialog';
import { ScNowSheet } from '../organisms/session/sc-now-sheet';
import { homeToken } from '../services/access';
import { storedComputers } from '../services/computer-store';
import { daemon } from '../services/daemon';
import { daemonState, daemonStatusBus } from '../services/daemon-status';
import { inDesktopApp } from '../services/desktop';
import { draftOf, keepDraft } from '../services/drafts';
import {
  HOME_PATH,
  hrefOf,
  NEW_CHAT_PATH,
  NEW_SESSION_PATH,
  navigate,
  newPathOf,
  newSessionPath,
  projectPath,
  redirect,
  SESSIONS_PATH,
  SETTINGS_PATH,
  sessionPath,
  settingsPath,
} from '../services/navigation';
import {
  allProjects,
  askForProject,
  findProject,
  projectListBus,
  setProjectTrust,
} from '../services/project-list';
import { seenBus, seenSessions } from '../services/seen-sessions';
import { allSessions, findSession, sessionListBus } from '../services/session-list';
import { revealInSession } from '../services/session-reveal';
import { searchSessions, sessionSearchBus } from '../services/session-search';
import { closeSessionTab, openSessionTab, sessionTabIds, sessionTabsBus } from '../services/session-tabs';
import { loadStartup } from '../services/startup';
import { offerSwcodeBase, readSwcodeBase } from '../services/swcode-base';
import { offerUpdate } from '../services/update-offer';
import { offersUpdates } from '../services/updates';
import { setWorkMode, workMode, workModeBus } from '../services/work-mode';
import { ROUTES } from './routes';
import styles from './sc-app-shell.css?inline';

import type { ActiveRoute } from '@jadis/core';
import type { PaletteCommand, TabBarItem, TabStripItem } from '@syware/jlib';
import type { SettingsTopic } from '../lib/settings-topics';
import type { SessionKind } from '../types/app-shell.types';
import type { DaemonState } from '../types/daemon.types';
import type { PaletteTarget, PaletteTargetMap } from '../types/palette.types';
import type { NewProject } from '../types/project.types';
import type { RouteName } from './routes';

// The session tabs draw each session lit as the navigation does.
registerIcons(LIT_ICONS);

const HASH_CHANGE = 'hashchange';
const KEY_DOWN = 'keydown';
const TRUST_QUESTION =
  'Its AGENTS.md and its own skills are instructions the agent follows as if they were yours. Trust a folder whose files you know. Otherwise they are kept from the agent and its commands keep their sandbox, until its Config tab says you trust it.';
// A window as narrow as a phone's, where the session page puts its composer along the bottom.
const PHONE_QUERY = '(max-width: 720px)';
// The states in which no daemon the page may talk to answers: a page or app with no computer yet pairs in their place.
const UNPAIRED_STATES: ReadonlySet<DaemonState['kind']> = new Set(['badAnswer', 'locked', 'offline', 'refused']);

/**
 * A phone's tabs, under the page: a new session or chat, every session (counting those that need the person), the
 * settings; More opens the navigation.
 */
const TAB = { new: 'new', sessions: 'sessions', settings: 'settings' } as const;
const tabsFor = (mode: SessionKind, waiting: number): TabBarItem[] => [
  { href: hrefOf(newPathOf(mode)), icon: 'plus', id: TAB.new, label: 'New' },
  {
    badge: waiting || undefined,
    href: hrefOf(SESSIONS_PATH),
    icon: 'message',
    id: TAB.sessions,
    label: 'Sessions',
  },
  { href: hrefOf(SETTINGS_PATH), icon: 'settings', id: TAB.settings, label: 'Settings' },
];

/** Where a page is: its navigation item, its phone tab, and the mode it belongs to, none for a page of both. */
interface Place {
  nav: string;
  tab: string;
  mode?: SessionKind;
}

/**
 * The addresses with no page of their own (swcode's link, `/`, an address it does not know): they lead to the new
 * page of the mode left last, so the app opens as the person left it.
 */
const LEADING_ON: ReadonlySet<string> = new Set<RouteName>(['home', 'notFound', 'setupLink']);
const SETUP_LINK: RouteName = 'setupLink';

/**
 * The place of each page: a new page does not compile until it says. A session's mode is its kind, once listed; the
 * addresses that lead on are never shown.
 */
const PLACES: Readonly<Record<RouteName, (params: Record<string, string>) => Place>> = {
  home: () => ({ nav: '', tab: '' }),
  newChat: () => ({ mode: 'chat', nav: NAV_ID.newChat, tab: TAB.new }),
  newInProject: () => ({ mode: 'code', nav: NAV_ID.newSession, tab: TAB.new }),
  newSession: () => ({ mode: 'code', nav: NAV_ID.newSession, tab: TAB.new }),
  notFound: () => ({ nav: '', tab: '' }),
  project: (params) => ({ mode: 'code', nav: projectNavId(params.id ?? ''), tab: TAB.sessions }),
  projectSection: (params) => ({ mode: 'code', nav: projectNavId(params.id ?? ''), tab: TAB.sessions }),
  projectTab: (params) => ({ mode: 'code', nav: projectNavId(params.id ?? ''), tab: TAB.sessions }),
  session: (params) => ({
    mode: findSession(params.id ?? '')?.kind,
    nav: sessionNavId(params.id ?? ''),
    tab: TAB.sessions,
  }),
  sessions: () => ({ nav: '', tab: TAB.sessions }),
  settings: () => ({ nav: '', tab: TAB.settings }),
  settingsTopic: () => ({ nav: '', tab: TAB.settings }),
  setupLink: () => ({ nav: '', tab: '' }),
  workflow: () => ({ mode: 'code', nav: NAV_ID.workflows, tab: '' }),
  workflows: () => ({ mode: 'code', nav: NAV_ID.workflows, tab: '' }),
};

// How far a swipe must go along the bar, and how little across it, to step to another session.
const SWIPE_PX = 60;
const SWIPE_SLANT = 0.5;

/** A swipe's step: to the left, the next session (1); to the right, the one before (-1); none for a tap or a slant. */
const swipeOf = (dx: number, dy: number): number => {
  if (Math.abs(dx) < SWIPE_PX || Math.abs(dy) > Math.abs(dx) * SWIPE_SLANT) {
    return 0;
  }
  return dx < 0 ? 1 : -1;
};

const isRouteName = (name: string): name is RouteName => Object.hasOwn(PLACES, name);

/**
 * The frame every page shows in, as every SyWare app has it: the navigation down the side, the page beside it, and
 * on a phone a top bar, the navigation in a drawer, and tabs under the page.
 */
export class ScAppShell extends ScElement {
  static readonly selector = 'sc-app-shell';

  // The page shown, to leave it when its project goes.
  private _route: ActiveRoute | undefined;
  // Whether this daemon can start with its computer: the palette offers the Startup topic then.
  private _startup = false;
  // Whether the swcode-base skills were asked about: the daemon answers often, the person once.
  private _baseOffered = false;
  // What the palette finds by itself, as it opened: the conversations the daemon finds join them.
  private _commands: PaletteCommand[] = [];
  // The session tabs as drawn: Alt and a digit picks one by its place among them.
  private _tabs: TabStripItem[] = [];

  private readonly _palette: { [Kind in keyof PaletteTargetMap]: (target: PaletteTargetMap[Kind]) => void } = {
    action: (target) => this.runAction(target.action),
    match: (target) => this.openMatch(target),
    project: (target) => navigate(projectPath(target.id)),
    session: (target) => navigate(sessionPath(target.id)),
    topic: (target) => navigate(settingsPath(target.id)),
  };

  private readonly _refs = this.useRefs((ref) => ({
    alert: ref(JlAlert),
    connect: ref(ScConnect),
    frame: ref(JlAppShell),
    nav: ref(ScNav),
    nowSheet: ref(ScNowSheet),
    outlet: ref(JlPageOutlet),
    palette: ref(JlCommandPalette),
    projectDialog: ref(ScProjectDialog),
    sessionTabs: ref(JlTabStrip),
    tabs: ref(JlTabBar),
    topBar: ref('.top-bar'),
    topBrand: ref<HTMLAnchorElement>('.top-brand'),
    topSearch: ref(JlSearchButton),
  }));

  templateHtml(): Node {
    return (
      <div class="shell">
        <JlAppShell narrowHeader>
          <div slot="header" class="top-bar">
            <a class="top-brand">
              <ScBrand />
            </a>
            <ScNowSheet />
            <JlSearchButton label="Search" compact />
          </div>
          <ScNav slot="nav" />
          <div class="main">
            <JlTabStrip label="Open sessions" closable hidden />
            <JlAlert tone="danger" hidden />
            <JlPageOutlet />
          </div>
          <ScStatusBar slot="status" />
          <JlTabBar slot="tabs" more="More" label="swcode" />
          <JlToaster />
          <JlCommandPalette
            label="Search swcode"
            placeholder="Search sessions and what they say, projects, settings…"
          />
          <ScProjectDialog />
        </JlAppShell>
        <ScConnect hidden />
      </div>
    );
  }

  templateCss(): string {
    return css`${BASE_STYLES}${styles}`;
  }

  onConnect(): void {
    this.mountPages();
    this.wireNavigation();
    this.wirePalette();
    this.wireProjects();
    this.wireSessionTabs();
    this.watchDaemon();
    this.showWhatIsListed();
  }

  /** The router, and the page its address names. */
  private mountPages(): void {
    const outlet = this._refs.outlet;
    const router = new Router(ROUTES, { mode: 'hash', signal: this.killSignal });
    router.mountOn(outlet, { show: (page) => outlet.show(page) });
    window.addEventListener(HASH_CHANGE, () => this.follow(router.currentRoute), { signal: this.killSignal });
    this.follow(router.currentRoute);
  }

  /** The side nav: chat or code, the settings link closing a phone's drawer, and the mode the page is in. */
  private wireNavigation(): void {
    const nav = this._refs.nav;
    // Heard before the first page: it may switch the mode as it shows.
    this.onBus(workModeBus, 'changed', (mode) => this.renderMode(mode));
    this.renderMode(workMode());
    nav.events.register('mode', (mode) => {
      setWorkMode(mode);
      navigate(newPathOf(mode));
    });
    nav.events.register('settings', () => this._refs.frame.toggleNav(false));
    nav.events.register('search', () => this._refs.palette.show());
  }

  /** The command palette: what it finds by itself, and what the daemon finds in the conversations. */
  private wirePalette(): void {
    const palette = this._refs.palette;
    this._refs.topSearch.events.register('press', () => palette.show());
    palette.events.register('select', (id) => this.choose(paletteTarget(id)));
    palette.events.register('open', () => this.renderPalette());
    palette.events.register('search', (query) => palette.loading.set(searchSessions(query)));
    this.onBus(sessionSearchBus, 'found', (matches) => {
      palette.loading.set(false);
      palette.commands.set([...this._commands, ...matchCommands(matches, allSessions())]);
    });
    void this.offerStartup();
  }

  /** The project dialog the palette and the pages open, and what a new or removed project does. */
  private wireProjects(): void {
    this._refs.projectDialog.events.register('created', (made) => void this.openNewProject(made));
    this.onBus(projectListBus, 'open', () => this._refs.projectDialog.open());
    this.onBus(projectListBus, 'remove', (projectId) => void this.removeProject(projectId));
    this.onBus(projectListBus, 'changed', () => this._refs.nav.projects.set([...allProjects()]));
  }

  /**
   * The sessions open as tabs: drawn again as they open, close, change or are seen; × closes one, and Alt with a
   * digit or N moves between them.
   */
  private wireSessionTabs(): void {
    this._refs.sessionTabs.events.register('close', (id) => this.closeTab(id));
    this.onBus(sessionTabsBus, 'changed', () => this.renderSessionTabs());
    this.onBus(sessionListBus, 'changed', () => {
      this.followTabs();
      this.renderSessionTabs();
    });
    window.addEventListener(KEY_DOWN, (event) => this.pressed(event), { signal: this.killSignal });
    this.wireSwipe();
  }

  /** On a phone, a swipe along the top bar steps to the session before or after the one shown, in the sheet's order. */
  private wireSwipe(): void {
    const start = { x: 0, y: 0 };
    this.on(this._refs.topBar, 'pointerdown', (event) =>
      Object.assign(start, { x: event.clientX, y: event.clientY })
    );
    this.on(this._refs.topBar, 'pointerup', (event) => {
      const id = this._refs.nowSheet.step(swipeOf(event.clientX - start.x, event.clientY - start.y));
      if (this.shownSession() !== '' && id !== undefined) {
        navigate(sessionPath(id));
      }
    });
  }

  private renderSessionTabs(): void {
    this._tabs = sessionTabs(sessionTabIds(), { seen: seenSessions(), sessions: allSessions() }, (id) =>
      hrefOf(sessionPath(id))
    );
    this._refs.sessionTabs.items.set(this._tabs);
    this._refs.sessionTabs.hidden = this._tabs.length === 0;
  }

  /** The session shown, or none: its tab is marked. */
  private shownSession(): string {
    return this._route?.name === 'session' ? (this._route.params.id ?? '') : '';
  }

  /** Closes a tab; when its session is the one shown, the next tab shows, or the new page once none is left. */
  private closeTab(id: string): void {
    const next = tabAfterClosing(sessionTabIds(), id);
    closeSessionTab(id);
    if (id !== this.shownSession()) {
      return;
    }
    navigate(next === undefined ? newPathOf(workMode()) : sessionPath(next));
  }

  private pressed(event: KeyboardEvent): void {
    const key = sessionTabKey(event);
    if (!key) {
      return;
    }
    event.preventDefault();
    const id = key.kind === 'tab' ? this._tabs[key.index]?.id : this.nextNeedingYou();
    if (id !== undefined) {
      navigate(sessionPath(id));
    }
  }

  private nextNeedingYou(): string | undefined {
    return nextNeedingYou(nowSessions(allSessions(), seenSessions()), this.shownSession())?.id;
  }

  /**
   * The session shown has its tab, marked: again after a list that came before the session was in it, which took its
   * tab away.
   */
  private followTabs(): void {
    const shown = this.shownSession();
    this._refs.nowSheet.shown.set(shown);
    if (shown !== '') {
      openSessionTab(shown);
    }
    this._refs.sessionTabs.value.set(shown);
  }

  /** The daemon's state, and the sessions as the daemon lists them. */
  private watchDaemon(): void {
    this.onBus(daemonStatusBus, 'changed', (state) => {
      this.renderDaemon(state);
      offerUpdate(state);
      void this.offerSwcodeBaseSkills(state);
    });
    this.onBus(sessionListBus, 'changed', () => {
      this._refs.nav.sessions.set([...allSessions()]);
      this._refs.nowSheet.sessions.set([...allSessions()]);
      this._refs.tabs.items.set(tabsFor(workMode(), waitingCount(allSessions())));
      // A session opened before the list came: its kind is known now.
      this.followMode(this._route);
    });
    this.onBus(seenBus, 'changed', () => {
      this._refs.nav.seen.set({ ...seenSessions() });
      this._refs.nowSheet.seen.set({ ...seenSessions() });
      this.renderSessionTabs();
    });
    this.onBus(sessionListBus, 'created', (session) => navigate(sessionPath(session.id)));
  }

  /**
   * Once the daemon answers, whether to offer the swcode-base skills: only on a machine where neither the home nor
   * any project has one, and only once per pack.
   */
  private async offerSwcodeBaseSkills(state: DaemonState): Promise<void> {
    // Not on a phone: the offer stays until it is answered, over the composer there, and installs on the computer.
    if (this._baseOffered || state.kind !== 'ready' || window.matchMedia(PHONE_QUERY).matches) {
      return;
    }
    this._baseOffered = true;
    const status = await readSwcodeBase();
    if (status !== undefined) {
      offerSwcodeBase(status);
    }
  }

  /** What the services already hold, so the frame shows it before the first answer comes. */
  private showWhatIsListed(): void {
    const nav = this._refs.nav;
    nav.projects.set([...allProjects()]);
    nav.sessions.set([...allSessions()]);
    nav.seen.set({ ...seenSessions() });
    this.renderSessionTabs();
    this.renderDaemon(daemonState());
  }

  /** What the palette finds, as it opens: the sessions and projects of now; what was typed is looked for after. */
  private renderPalette(): void {
    const topics = SETTINGS_TOPICS.filter((topic) => this.offersTopic(topic));
    this._commands = paletteCommands(allProjects(), allSessions(), topics);
    this._refs.palette.commands.set(this._commands);
  }

  /**
   * The topics only some places have: the other computers in the desktop app, startup where the daemon can, updates
   * on a computer and in the Android app.
   */
  private offersTopic(topic: SettingsTopic): boolean {
    const offered: Partial<Record<SettingsTopic, () => boolean>> = {
      computers: inDesktopApp,
      startup: () => this._startup,
      updates: offersUpdates,
    };
    return offered[topic]?.() ?? true;
  }

  private async offerStartup(): Promise<void> {
    this._startup = (await loadStartup())?.available ?? false;
  }

  private choose(target: PaletteTarget | undefined): void {
    if (!target) {
      return;
    }
    this.goTo(target.kind, target);
  }

  private goTo<Kind extends keyof PaletteTargetMap>(kind: Kind, target: PaletteTargetMap[Kind]): void {
    this._palette[kind](target);
  }

  /** A session found by its conversation: it opens on the event that says the words, which the page marks. */
  private openMatch(target: PaletteTargetMap['match']): void {
    revealInSession(target.id, target.eventId);
    navigate(sessionPath(target.id));
  }

  private runAction(action: PaletteTargetMap['action']['action']): void {
    const actions: Record<typeof action, () => void> = {
      [PALETTE_ACTION.newChat]: () => navigate(NEW_CHAT_PATH),
      [PALETTE_ACTION.newProject]: () => askForProject(),
      [PALETTE_ACTION.newSession]: () => navigate(NEW_SESSION_PATH),
      [PALETTE_ACTION.device]: () => navigate(settingsPath(COMPUTERS_TOPIC)),
      [PALETTE_ACTION.theme]: () => this._refs.nav.switchTheme(),
    };
    actions[action]();
  }

  /**
   * The daemon's state: a problem over every page, except an llm-server that does not answer, which the side panel
   * already names. A page or app with no computer yet and no swcode that knows it shows how to pair in place of the
   * frame, which has nothing to show.
   */
  private renderDaemon(state: DaemonState): void {
    const line = daemonLine(state);
    const problem = line.tone === 'problem' && !llmUnreachable(state);
    this._refs.alert.hidden = !problem;
    this._refs.alert.heading.set(line.text);
    this._refs.alert.description.set(line.detail);
    const connecting = storedComputers().computers.length === 0 && this.pairsInPlace(state);
    this._refs.frame.hidden = connecting;
    this._refs.connect.hidden = !connecting;
    this._refs.connect.active.set(connecting);
  }

  /**
   * Whether this page's daemon state calls for pairing: one that never answered, or one that does not know the
   * device, on a page that holds no token of it. A page paired with its daemon keeps that token, so a daemon that
   * stopped answering is a lost connection, not a device to pair; `locked` is paired with again even with one.
   */
  private pairsInPlace(state: DaemonState): boolean {
    if (!UNPAIRED_STATES.has(state.kind)) {
      return false;
    }
    return state.kind === 'locked' || homeToken() === undefined;
  }

  /** Removes a project once the person confirms; leaves its page, and its session when one of them is open. */
  /**
   * A project just added: a folder that was already there may bring instructions of its own (its AGENTS.md, its
   * skills), which the agent follows as the person's, so the person says first whether they trust it. Not now keeps
   * them from the agent until the project's Config says otherwise.
   */
  private async openNewProject({ project, prompt = '', warning }: NewProject): Promise<void> {
    if (warning !== undefined) {
      toast({ heading: project.name, text: warning, tone: 'warn' });
    }
    if (project.untrusted === true) {
      const trusted = await confirmDialog({
        cancelLabel: 'Not now',
        confirmLabel: 'Trust this folder',
        heading: `Trust ${project.name}?`,
        text: TRUST_QUESTION,
      });
      if (trusted) {
        setProjectTrust(project.id, true);
      }
    }
    // The first message a setup link proposes waits in the composer: the person sends it, or not.
    const draft = draftOf(NEW_DRAFT_PLACES.code);
    keepDraft(NEW_DRAFT_PLACES.code, { ...draft, text: withMessage(draft.text, prompt) });
    navigate(newSessionPath(project.id));
  }

  private async removeProject(projectId: string): Promise<void> {
    const project = findProject(projectId);
    if (!project) {
      return;
    }
    const sessions = sessionsInProject(project, allSessions()).length;
    const confirmed = await confirmDialog({
      confirmLabel: 'Remove',
      heading: `Remove ${project.name}?`,
      text: removalConsequence(sessions),
      tone: 'danger',
    });
    if (!confirmed) {
      return;
    }
    daemon.send({ projectId, type: 'removeProject' });
    const shown = this._route;
    const onProject = shown?.name === 'project' && shown.params.id === projectId;
    const openSession = shown?.name === 'session' ? findSession(shown.params.id ?? '') : undefined;
    const inProject = openSession !== undefined && sessionInProject(project, openSession);
    if (onProject || inProject) {
      navigate(HOME_PATH);
    }
  }

  private follow(route: ActiveRoute): void {
    if (LEADING_ON.has(route.name)) {
      const { link } = route.params;
      redirect(newPathOf(workMode()));
      if (route.name === SETUP_LINK && link !== undefined) {
        this._refs.projectDialog.open(link);
      }
      return;
    }
    this._route = route;
    this.followTabs();
    const place = this.placeOf(route);
    this._refs.nav.active.set(place.nav);
    this._refs.tabs.value.set(place.tab);
    this.followMode(route);
  }

  private placeOf(route: ActiveRoute): Place {
    return isRouteName(route.name) ? PLACES[route.name](route.params) : { nav: '', tab: '' };
  }

  /** A page of a mode switches the app to it: a chat's shows the chats, a project's the projects. */
  private followMode(route: ActiveRoute | undefined): void {
    const mode = route ? this.placeOf(route).mode : undefined;
    if (mode === undefined) {
      return;
    }
    setWorkMode(mode);
  }

  /** The mode's sessions in the navigation, and its new one under swcode's name and a phone's New tab. */
  private renderMode(mode: SessionKind): void {
    this._refs.nav.mode.set(mode);
    this._refs.tabs.items.set(tabsFor(mode, waitingCount(allSessions())));
    this._refs.topBrand.href = hrefOf(newPathOf(mode));
  }
}

ScAppShell.register();
