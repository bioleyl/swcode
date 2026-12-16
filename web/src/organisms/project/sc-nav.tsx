import { css } from '@jadis/core';
import { JlButton, JlSearchButton, JlSegmented, JlSideNav, jlText, registerIcons } from '@syware/jlib';
import { Archive, Laptop, PanelLeftClose, PanelLeftOpen, Server, Workflow } from 'lucide';

import { BASE_STYLES, ScElement } from '../../base/sc-element';
import {
  LATEST_SHOWN,
  navProjects,
  PROJECT_COLOR_VALUES,
  projectColor,
  projectMark,
  projectState,
  shortAge,
  shownSessions,
} from '../../lib/project/nav-projects';
import { groupByProject } from '../../lib/project-groups';
import { sessionPlaceName, sessionsOf } from '../../lib/session-kinds';
import {
  LIGHT_LABELS,
  LIT_ICONS,
  litIcon,
  nowSessions,
  SESSION_ICON,
  sessionLight,
} from '../../lib/session-lights';
import { waitingCount } from '../../lib/session-status';
import { ScComputerSwitch } from '../../molecules/sc-computer-switch';
import { keepNavFolded, navFolded } from '../../services/nav-fold';
import {
  hrefOf,
  NEW_CHAT_PATH,
  NEW_SESSION_PATH,
  newPathOf,
  newSessionPath,
  projectPath,
  SETTINGS_PATH,
  sessionPath,
  WORKFLOWS_PATH,
} from '../../services/navigation';
import { currentTheme, toggleTheme } from '../../services/theme';
import { ScBrand } from './sc-brand';
import styles from './sc-nav.css?inline';

import type { SegmentedOption, SideNavItem, SideNavSection } from '@syware/jlib';
import type { Project } from '../../../../shared/protocol/project.schema';
import type { SessionKind, SessionSummary } from '../../../../shared/protocol/session.schema';
import type { Theme } from '../../services/theme';
import type { ProjectGroup } from '../../types/conversation.types';
import type { NavLists } from '../../types/nav.types';

registerIcons({
  archive: Archive,
  laptop: Laptop,
  'panel-left-close': PanelLeftClose,
  'panel-left-open': PanelLeftOpen,
  server: Server,
  workflow: Workflow,
  ...LIT_ICONS,
});

/** The navigation's own items; a project's and a session's ids carry theirs (`project:…`, `session:…`). */
export const NAV_ID = { newChat: 'new-chat', newSession: 'new', workflows: 'workflows' } as const;
const PROJECT_PREFIX = 'project:';
const SESSION_PREFIX = 'session:';
// A session again in the Now section: an id of its own, since its row under its project keeps `session:…`.
const NOW_PREFIX = 'now:';
const NOW_HEADING = 'Now';
const NOW_SEPARATOR = ' · ';
// What jlib's side nav says on itself while it is a rail.
const RAIL = 'rail';
// What jlib's app shell says on its nav while it is a phone's drawer: the side nav inside shows whole then.
const IN_DRAWER = 'in-drawer';
const COLLAPSE_ICON = 'panel-left-close';
const EXPAND_ICON = 'panel-left-open';
const THEME_ICONS: Readonly<Record<Theme, string>> = { dark: 'sun', light: 'moon' };
// The row under a project's sessions that shows its older ones, or folds them again; and the quiet projects' row.
const OLDER_PREFIX = 'older:';
const QUIET_ID = 'quiet';
// How often the ages at the rows' ends are counted again.
const AGE_REFRESH_MS = 60_000;
const SETTINGS = 'Settings';
// Chat or code, at the nav's foot: the sessions the nav lists, and the new one it starts.
const WORK_MODES: SegmentedOption<SessionKind>[] = [
  { label: 'Chat', value: 'chat' },
  { label: 'Code', value: 'code' },
];

export const projectNavId = (id: string): string => `${PROJECT_PREFIX}${id}`;
export const sessionNavId = (id: string): string => `${SESSION_PREFIX}${id}`;

/**
 * A session, its bubble filled while it works, waits for the person, or is done and not seen yet; under its title
 * that state in words while it has one, and at its end how long ago it was last active.
 */
const sessionItem = (session: SessionSummary, lists: NavLists): SideNavItem => {
  const light = sessionLight(session, lists.seen[session.id]);
  return {
    ...(LIGHT_LABELS[light] === '' ? {} : { description: LIGHT_LABELS[light] }),
    href: hrefOf(sessionPath(session.id)),
    icon: litIcon(SESSION_ICON, light),
    id: sessionNavId(session.id),
    label: session.title,
    meta: shortAge(session.updatedAt, lists.now),
  };
};

/**
 * A session in the Now section, which mixes projects: its light, and under its title where it works (`place`) and
 * its state in words, which a screen reader reads and the colour alone would not say.
 */
const nowItem = (
  session: SessionSummary,
  lists: NavLists,
  place?: (session: SessionSummary) => string
): SideNavItem => {
  const light = sessionLight(session, lists.seen[session.id]);
  return {
    description: [place?.(session), LIGHT_LABELS[light]].filter((part) => part !== undefined).join(NOW_SEPARATOR),
    href: hrefOf(sessionPath(session.id)),
    icon: litIcon(SESSION_ICON, light),
    id: `${NOW_PREFIX}${session.id}`,
    label: session.title,
    meta: shortAge(session.updatedAt, lists.now),
  };
};

/** What goes on now in a mode, across its projects; no section while nothing does. */
const nowSection = (
  kind: SessionKind,
  lists: NavLists,
  place?: (session: SessionSummary) => string
): SideNavSection[] => {
  const now = nowSessions(sessionsOf(kind, lists.sessions), lists.seen);
  return now.length === 0
    ? []
    : [{ items: now.map((session) => nowItem(session, lists, place)), label: NOW_HEADING }];
};

/** The key a project's row is known by: its id, or the folder of sessions without a project yet. */
const groupKey = (group: ProjectGroup): string => group.projectId ?? group.path;

/** The row under a project's latest sessions: the older ones it holds back, or a way to fold them again. */
const olderItem = (group: ProjectGroup, expanded: boolean): SideNavItem[] => {
  const older = group.sessions.length - LATEST_SHOWN;
  if (older <= 0) {
    return [];
  }
  return [
    {
      icon: expanded ? 'chevrons-up' : 'chevrons-down',
      id: `${OLDER_PREFIX}${groupKey(group)}`,
      label: expanded ? 'Show fewer' : `Show ${older} older`,
    },
  ];
};

/**
 * A project: its mark in its colour, under its name what goes on in it, the count of sessions waiting for the person,
 * its latest sessions (all of them once asked), and a + that starts a new one there.
 */
const projectItem = (group: ProjectGroup, lists: NavLists): SideNavItem => {
  const project = lists.projects.find((known) => known.id === group.projectId);
  const expanded = lists.expanded.has(groupKey(group));
  const sessions = shownSessions(group.sessions, expanded, lists.shown.sessionId);
  return {
    badge: waitingCount(group.sessions) || undefined,
    children: [...sessions.map((session) => sessionItem(session, lists)), ...olderItem(group, expanded)],
    color: PROJECT_COLOR_VALUES[projectColor(project ?? { id: groupKey(group) })],
    description: projectState(group.sessions, lists.seen),
    id: projectNavId(groupKey(group)),
    label: group.name,
    mark: projectMark(group.name),
    ...(group.projectId === undefined
      ? {}
      : {
          action: {
            href: hrefOf(newSessionPath(group.projectId)),
            icon: 'plus',
            label: `New session in ${group.name}`,
          },
          href: hrefOf(projectPath(group.projectId)),
        }),
  };
};

/** The quiet projects, folded into one row that opens on them; none while every project is in use. */
const quietItem = (quiet: readonly ProjectGroup[], lists: NavLists): SideNavItem[] =>
  quiet.length === 0
    ? []
    : [
        {
          children: quiet.map((group) => projectItem(group, lists)),
          icon: 'archive',
          id: QUIET_ID,
          label: quiet.length === 1 ? '1 quiet project' : `${quiet.length} quiet projects`,
        },
      ];

/** The projects in sections: the pinned ones, then the others with the quiet ones folded at their end. */
const projectSections = (lists: NavLists): SideNavSection[] => {
  const groups = groupByProject(lists.projects, sessionsOf('code', lists.sessions));
  const { active, pinned, quiet } = navProjects(groups, lists, { now: lists.now, ...lists.shown });
  const pinnedSection =
    pinned.length === 0 ? [] : [{ items: pinned.map((group) => projectItem(group, lists)), label: 'Pinned' }];
  return [
    ...pinnedSection,
    {
      items: [...active.map((group) => projectItem(group, lists)), ...quietItem(quiet, lists)],
      label: 'Projects',
    },
  ];
};

/** The chats, under their label once there is one: an empty section would be a label over nothing. */
const chatsSection = (lists: NavLists): SideNavSection[] => {
  const chats = sessionsOf('chat', lists.sessions);
  return chats.length === 0
    ? []
    : [{ items: chats.map((session) => sessionItem(session, lists)), label: 'Chats' }];
};

/** What the nav lists in each mode: a new chat and the chats, or a new session and the projects with theirs. */
const SECTIONS: Readonly<Record<SessionKind, (lists: NavLists) => SideNavSection[]>> = {
  chat: (lists) => [
    { items: [{ href: hrefOf(NEW_CHAT_PATH), icon: 'plus', id: NAV_ID.newChat, label: 'New chat' }] },
    ...nowSection('chat', lists),
    ...chatsSection(lists),
  ],
  code: (lists) => [
    { items: [{ href: hrefOf(NEW_SESSION_PATH), icon: 'plus', id: NAV_ID.newSession, label: 'New session' }] },
    ...nowSection('code', lists, sessionPlaceName),
    {
      items: [{ href: hrefOf(WORKFLOWS_PATH), icon: 'workflow', id: NAV_ID.workflows, label: 'Workflows' }],
      label: 'Teams',
    },
    ...projectSections(lists),
  ],
};

/**
 * The side of every page: swcode and where it works; in Code, a new session and the projects with their sessions
 * (what needs the person counted beside each), in Chat a new chat and the chats; at the foot the fold button, chat or
 * code, the settings and the theme. It folds into a rail, as the person left it last on this device, its foot keeping
 * the fold button alone.
 */
export class ScNav extends ScElement {
  static readonly selector = 'sc-nav';

  /** `settings`: its link pressed, which a phone's drawer closes for; `mode`: chat or code picked at its foot. */
  readonly events = this.useEvents<{ mode: SessionKind; search: undefined; settings: undefined }>();

  /** Chat or code: the sessions listed, and where swcode's name leads, the new one of that kind. */
  readonly mode = this.useChange<SessionKind>(
    'code',
    (mode) => {
      this._refs.modes.value.set(mode);
      this._refs.brand.href = hrefOf(newPathOf(mode));
      this.renderSections();
    },
    { immediate: true }
  );

  readonly projects = this.useChange<Project[]>([], () => this.renderSections());
  readonly sessions = this.useChange<SessionSummary[]>([], () => this.renderSections());
  /** When the person last saw each session, by its last activity then. */
  readonly seen = this.useChange<Record<string, string>>({}, () => this.renderSections());
  /** The item of the page shown: `new`, `settings`, `project:…`, `session:…`. */
  readonly active = this.useChange('', (id) => {
    this.renderSections();
    this._refs.nav.value.set(id);
  });
  // The shell marks what it holds as its nav, this element: the side nav inside learns it from here.
  readonly drawer = this.useAttributes({
    [IN_DRAWER]: (value) => {
      this._refs.nav.inDrawer.set(value !== null);
      this._refs.fold.hidden = value !== null;
    },
  });

  // The projects whose older sessions the person opened, by their row's key: for as long as the page lives.
  private readonly _expanded = new Set<string>();

  private readonly _refs = this.useRefs((ref) => ({
    brand: ref<HTMLAnchorElement>('.brand'),
    fold: ref<JlButton>('.fold'),
    modes: ref<JlSegmented<SessionKind>>('.mode'),
    nav: ref(JlSideNav),
    search: ref(JlSearchButton),
    settings: ref<JlButton>('.settings'),
    theme: ref<JlButton>('.theme'),
  }));

  templateHtml(): Node {
    return (
      <JlSideNav label="swcode" collapsed={navFolded()}>
        <div slot="header" class="header">
          <a class="brand">
            <ScBrand />
          </a>
          <JlSearchButton label="Search" />
          <ScComputerSwitch />
        </div>
        <div slot="footer" class="footer">
          <JlButton class="fold" variant="ghost" size="sm" />
          <JlSegmented<SessionKind> class="mode" size="sm" block label="Work in" options={WORK_MODES} />
          <JlButton
            class="settings"
            variant="ghost"
            size="sm"
            icon="settings"
            hint={SETTINGS}
            href={hrefOf(SETTINGS_PATH)}
          />
          <JlButton class="theme" variant="ghost" size="sm" />
        </div>
      </JlSideNav>
    );
  }

  templateCss(): string {
    return css`${BASE_STYLES}${styles}`;
  }

  onConnect(): void {
    this._refs.fold.events.register('press', () => this.fold());
    this._refs.modes.events.register('change', (mode) => this.events.emit('mode', mode));
    this.followRail();
    this._refs.search.events.register('press', () => this.events.emit('search'));
    this._refs.settings.events.register('press', () => this.events.emit('settings'));
    this._refs.theme.events.register('press', () => this.switchTheme());
    this._refs.nav.events.register('select', (id) => this.selected(id));
    this.renderTheme(currentTheme());
    this.renderSections();
    const ages = setInterval(() => this.renderSections(), AGE_REFRESH_MS);
    this.killSignal.addEventListener('abort', () => clearInterval(ages), { once: true });
  }

  /** A row that is no page: "Show older" opens or folds a project's older sessions, and the page shown stays marked. */
  private selected(id: string): void {
    if (!id.startsWith(OLDER_PREFIX)) {
      return;
    }
    const key = id.slice(OLDER_PREFIX.length);
    if (!this._expanded.delete(key)) {
      this._expanded.add(key);
    }
    this.renderSections();
    this._refs.nav.value.set(this.active.get());
  }

  /**
   * Folds the side nav into its rail, or unfolds it, and keeps it so on this device. swcode's own button, on the
   * footer's row beside the settings and the theme, where jlib's cannot go.
   */
  private fold(): void {
    const folded = !this._refs.nav.collapsed.get();
    this._refs.nav.collapsed.set(folded);
    keepNavFolded(folded);
  }

  /**
   * The search shrinks to its icon while the side nav is a rail (folded, and not a phone's drawer, which shows it
   * whole), and the fold button turns to unfold it. jlib says which on the side nav's `rail` attribute.
   */
  private followRail(): void {
    const nav = this._refs.nav;
    const render = (): void => {
      const rail = nav.hasAttribute(RAIL);
      this._refs.search.compact.set(rail);
      this._refs.fold.icon.set(rail ? EXPAND_ICON : COLLAPSE_ICON);
      this._refs.fold.hint.set(jlText(rail ? 'expandMenu' : 'collapseMenu'));
    };
    const observer = new MutationObserver(render);
    observer.observe(nav, { attributeFilter: [RAIL], attributes: true });
    this.killSignal.addEventListener('abort', () => observer.disconnect(), { once: true });
    render();
  }

  private renderSections(): void {
    const active = this.active.get();
    const lists: NavLists = {
      expanded: this._expanded,
      now: new Date(),
      projects: this.projects.get(),
      seen: this.seen.get(),
      sessions: this.sessions.get(),
      shown: {
        projectId: active.startsWith(PROJECT_PREFIX) ? active.slice(PROJECT_PREFIX.length) : undefined,
        sessionId: active.startsWith(SESSION_PREFIX) ? active.slice(SESSION_PREFIX.length) : undefined,
      },
    };
    this._refs.nav.sections.set(SECTIONS[this.mode.get()](lists));
  }

  /** The other theme, and the button that offers it back. */
  switchTheme(): void {
    this.renderTheme(toggleTheme());
  }

  /** The button offers the other theme. */
  private renderTheme(theme: Theme): void {
    this._refs.theme.icon.set(THEME_ICONS[theme]);
    this._refs.theme.hint.set(theme === 'dark' ? 'Light theme' : 'Dark theme');
  }
}

ScNav.register();
